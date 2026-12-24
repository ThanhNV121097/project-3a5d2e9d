package meetups

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/ratelimit"
)

const (
	maxName      = 30
	maxFavourite = 80
	maxDietary   = 120
	maxFree      = 10
	maxPeople    = 60
	guestTimeout = 5 * time.Second
)

var (
	areas      = []string{"District 1", "District 3", "District 7", "Bình Thạnh", "Phú Nhuận", "Anywhere"}
	budgets    = []string{"under-40", "40-60", "60-90", "over-90"}
	tokenShape = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
)

// IssueToken makes a guest's edit token: 32 random bytes as 43 base64url
// characters, and the sha256 of that text, the only form that is stored. The
// orders story issues its own first-write tokens through it.
func IssueToken() (raw string, hash []byte) {
	var b [32]byte
	_, _ = rand.Read(b[:])
	raw = base64.RawURLEncoding.EncodeToString(b[:])
	return raw, hashToken(raw)
}

func hashToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

func sameHash(a, b []byte) bool {
	return len(a) > 0 && len(b) > 0 && subtle.ConstantTimeCompare(a, b) == 1
}

// requestToken is the hash of the request's X-Edit-Token, or nil when the
// header is absent or is not a token's shape (never an error: a stale token is
// the same as none).
func requestToken(r *http.Request) []byte {
	t := r.Header.Get("X-Edit-Token")
	if !tokenShape.MatchString(t) {
		return nil
	}
	return hashToken(t)
}

// caller is who a guest route is answering: the token it carries, and the
// sessions that may stand in for it.
type caller struct {
	token   []byte
	admin   bool
	account string
}

func (h *handler) who(r *http.Request) (caller, error) {
	c := caller{token: requestToken(r)}
	if h.admin != nil {
		admin, err := h.admin.IsAdmin(r)
		if err != nil {
			return c, err
		}
		c.admin = admin
	}
	if h.sessions != nil {
		id, ok, err := h.sessions.Account(r)
		if err != nil {
			return c, err
		}
		if ok {
			c.account = id
		}
	}
	return c, nil
}

// owns says whether c may write as person p of meetup m, and whether doing so
// issues p a token: the organizer's own row, while it has none, is written
// through the organizer's session. Nobody else's name is ever the organizer's.
func (c caller) owns(m *meetupRow, p *person) (ok, issue bool) {
	switch {
	case sameHash(c.token, p.hash), c.admin:
		return true, false
	case c.account != "" && c.account == m.account && p.position == 1 && p.hash == nil:
		return true, true
	}
	return false, false
}

type meetupRow struct{ status, account, code string }

type person struct {
	id, name string
	position int
	hash     []byte
	response string
}

type rower interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

const (
	meetupShared = `SELECT status, COALESCE(account_id::text, ''), code FROM meetups WHERE id = $1 FOR SHARE`
	meetupPlain  = `SELECT status, COALESCE(account_id::text, ''), code FROM meetups WHERE id = $1`
)

// readMeetup is the meetup's gate row, or nil when there is none. With lock the
// row is held shared for the transaction, so the organizer's lock waits for the
// writes in flight and every later write sees the new status.
func readMeetup(ctx context.Context, q rower, id string, lock bool) (*meetupRow, error) {
	stmt := meetupPlain
	if lock {
		stmt = meetupShared
	}
	var m meetupRow
	err := q.QueryRow(ctx, stmt, id).Scan(&m.status, &m.account, &m.code)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &m, err
}

// loadPerson is the person a name is on a meetup, with the id of their answer
// when they have one; nil when the name is free.
func loadPerson(ctx context.Context, q rower, meetup, name string) (*person, error) {
	var p person
	err := q.QueryRow(ctx, `
		SELECT p.id::text, p.name, p.position, p.edit_token_hash, COALESCE(r.id, '')
		FROM meetup_people p LEFT JOIN responses r ON r.person_id = p.id
		WHERE p.meetup_id = $1 AND p.name_key = lower(btrim($2))`, meetup, name).
		Scan(&p.id, &p.name, &p.position, &p.hash, &p.response)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

// newPerson adds a name to a meetup with a fresh token. It answers nil when the
// name was taken in the meantime: the unique key, not a check before it, decides
// who holds a name two devices claim at once.
func newPerson(ctx context.Context, tx pgx.Tx, meetup, name string, now time.Time) (*person, string, error) {
	var count int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1", meetup).Scan(&count); err != nil {
		return nil, "", err
	}
	if count >= maxPeople {
		return nil, "", apikit.Invalid(detail("name", "TOO_MANY", fmt.Sprintf("A meetup holds at most %d people.", maxPeople)))
	}
	// Two new names of one meetup would read the same last position.
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", "people:"+meetup); err != nil {
		return nil, "", err
	}
	raw, hash := IssueToken()
	p := person{name: name, hash: hash}
	err := tx.QueryRow(ctx, `
		INSERT INTO meetup_people (meetup_id, name, position, edit_token_hash, created_at)
		VALUES ($1, $2, (SELECT COALESCE(MAX(position), 0) + 1 FROM meetup_people WHERE meetup_id = $1), $3, $4)
		ON CONFLICT ON CONSTRAINT uq_meetup_people_meetup_id_name_key DO NOTHING
		RETURNING id::text, position`, meetup, name, hash, now).Scan(&p.id, &p.position)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	return &p, raw, nil
}

// giveToken stores a new token on a person who has none and answers it.
func giveToken(ctx context.Context, tx pgx.Tx, id string) (string, error) {
	raw, hash := IssueToken()
	tag, err := tx.Exec(ctx, "UPDATE meetup_people SET edit_token_hash = $2 WHERE id = $1::text::uuid AND edit_token_hash IS NULL", id, hash)
	if err != nil {
		return "", err
	}
	if tag.RowsAffected() == 0 {
		return "", denied()
	}
	return raw, nil
}

func insertResponse(ctx context.Context, tx pgx.Tx, meetup, personID string, a answer, rsvp string, now time.Time) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO responses (meetup_id, person_id, area, budget, favourite, dietary, rsvp, source, position, created_at, updated_at)
		VALUES ($1, $2::text::uuid, $3, $4, $5, $6, $7, 'app', (SELECT COALESCE(MAX(position), -1) + 1 FROM responses), $8, $8)
		RETURNING id`, meetup, personID, a.area, a.budget, a.favourite, a.dietary, rsvp, now).Scan(&id)
	return id, err
}

// setTicks makes the free times of a response exactly free.
func setTicks(ctx context.Context, tx pgx.Tx, response, meetup string, free []time.Time) error {
	if _, err := tx.Exec(ctx, "DELETE FROM response_free_slots WHERE response_id = $1", response); err != nil {
		return err
	}
	if len(free) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO response_free_slots (response_id, meetup_id, starts_at)
		SELECT $1, $2, unnest($3::timestamptz[])`, response, meetup, free)
	return err
}

// slotProblems names, as problems, the free times that are not times of the meetup.
func slotProblems(ctx context.Context, tx pgx.Tx, meetup string, free []time.Time) ([]apikit.Detail, error) {
	if len(free) == 0 {
		return nil, nil
	}
	rows, err := tx.Query(ctx, "SELECT starts_at FROM meetup_slots WHERE meetup_id = $1 AND starts_at = ANY($2::timestamptz[])", meetup, free)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var have []time.Time
	for rows.Next() {
		var t time.Time
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		have = append(have, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var bad []apikit.Detail
	for i, t := range free {
		if !containsTime(have, t) {
			bad = append(bad, detail(fmt.Sprintf("free_slots[%d]", i), "NOT_IN_MEETUP", "That is not one of the meetup's times."))
		}
	}
	return bad, nil
}

func (h *handler) inTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// spend counts one add against the caller's address, and answers the 429 when
// the hour's allowance is gone. The admin's writes are never counted.
func (h *handler) spend(w http.ResponseWriter, r *http.Request, c caller) error {
	if c.admin {
		return nil
	}
	ok, wait := h.adds.Allow(ratelimit.ClientIP(r))
	if ok {
		return nil
	}
	w.Header().Set("Retry-After", strconv.Itoa(max(1, int(wait.Seconds())+1)))
	return apikit.E(http.StatusTooManyRequests, apikit.CodeRateLimited, "Too many requests. Try again later.")
}

func conflict(code, msg string) error {
	return apikit.E(http.StatusConflict, apikit.CodeConflict, msg, apikit.Detail{Code: code, Message: msg})
}

func nameTaken() error {
	return conflict("NAME_TAKEN", "Someone with this name has already answered. Use a different name.")
}

func denied() error {
	return apikit.E(http.StatusForbidden, apikit.CodeDenied, "This device cannot change that answer.")
}

// guestErr gives the unique violations a race can end in their contract answer.
func guestErr(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" &&
		(pg.ConstraintName == "uq_responses_person_id" || pg.ConstraintName == "uq_meetup_people_meetup_id_name_key") {
		return nameTaken()
	}
	return err
}

// jsonOnly is the 400 of a body that is not declared as JSON.
func jsonOnly(r *http.Request) *apikit.Error {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "Send the body as application/json.")
	}
	return nil
}

// ---- the answer's rules ----

type answerIn struct {
	name                             string
	free                             []string
	area, budget, favourite, dietary string
}

type answer struct {
	name                             string
	free                             []time.Time
	area, budget, favourite, dietary string
}

func checkName(raw string) (string, []apikit.Detail) {
	name := strings.TrimSpace(raw)
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		return name, []apikit.Detail{detail("name", "REQUIRED", "Give your name.")}
	case n > maxName:
		return name, []apikit.Detail{detail("name", "TOO_LONG", fmt.Sprintf("At most %d characters.", maxName))}
	case strings.ContainsFunc(name, unicode.IsControl):
		return name, []apikit.Detail{detail("name", "INVALID_FORMAT", "A name holds no control characters.")}
	}
	return name, nil
}

// checkAnswer applies every rule that needs no database and returns all the
// problems of the request together.
func checkAnswer(in answerIn) (answer, []apikit.Detail) {
	var bad []apikit.Detail
	out := answer{area: strings.TrimSpace(in.area), budget: strings.TrimSpace(in.budget),
		favourite: strings.TrimSpace(in.favourite), dietary: strings.TrimSpace(in.dietary)}
	var more []apikit.Detail
	out.name, more = checkName(in.name)
	bad = append(bad, more...)
	if out.area != "" && !slices.Contains(areas, out.area) {
		bad = append(bad, detail("area", "NOT_ALLOWED", "Pick one of the areas offered."))
	}
	if out.budget != "" && !slices.Contains(budgets, out.budget) {
		bad = append(bad, detail("budget", "NOT_ALLOWED", "Pick one of the budgets offered."))
	}
	if utf8.RuneCountInString(out.favourite) > maxFavourite {
		bad = append(bad, detail("favourite", "TOO_LONG", fmt.Sprintf("At most %d characters.", maxFavourite)))
	}
	if utf8.RuneCountInString(out.dietary) > maxDietary {
		bad = append(bad, detail("dietary", "TOO_LONG", fmt.Sprintf("At most %d characters.", maxDietary)))
	}
	if len(in.free) > maxFree {
		bad = append(bad, detail("free_slots", "TOO_MANY", fmt.Sprintf("At most %d times.", maxFree)))
	}
	for i, raw := range in.free {
		field := fmt.Sprintf("free_slots[%d]", i)
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(raw))
		if err != nil {
			bad = append(bad, detail(field, "INVALID_FORMAT", "Give a moment like 2026-12-26T15:00:00+07:00."))
			continue
		}
		t = t.Truncate(time.Second)
		if containsTime(out.free, t) {
			bad = append(bad, detail(field, "NOT_UNIQUE", "Each time once."))
			continue
		}
		out.free = append(out.free, t)
	}
	sort.SliceStable(bad, func(i, j int) bool { return bad[i].Field < bad[j].Field })
	return out, bad
}
