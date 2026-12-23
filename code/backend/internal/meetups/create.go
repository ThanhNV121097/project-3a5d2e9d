package meetups

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/auth"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

const (
	maxTitle       = 80
	maxDescription = 300
	maxSlots       = 10
	maxVenues      = 3
	codeAttempts   = 5
	createTimeout  = 5 * time.Second
)

// createInput is the whole body; a field it does not name is a 400.
type createInput struct {
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	Slots           []string `json:"slots"`
	CandidateVenues []string `json:"candidate_venues"`
}

// cleaned is a body that passed the checks that need no database.
type cleaned struct {
	title, description string
	slots              []time.Time
	venues             []string
}

func detail(field, code, msg string) apikit.Detail {
	return apikit.Detail{Field: field, Code: code, Message: msg}
}

// check applies every rule of the contract that needs no database and returns
// all the problems at once.
func check(in createInput, now time.Time) (cleaned, []apikit.Detail) {
	var bad []apikit.Detail
	out := cleaned{title: strings.TrimSpace(in.Title), description: strings.TrimSpace(in.Description)}
	switch n := utf8.RuneCountInString(out.title); {
	case n == 0:
		bad = append(bad, detail("title", "REQUIRED", "Give the meetup a name."))
	case n > maxTitle:
		bad = append(bad, detail("title", "TOO_LONG", fmt.Sprintf("At most %d characters.", maxTitle)))
	}
	if utf8.RuneCountInString(out.description) > maxDescription {
		bad = append(bad, detail("description", "TOO_LONG", fmt.Sprintf("At most %d characters.", maxDescription)))
	}

	switch {
	case len(in.Slots) == 0:
		bad = append(bad, detail("slots", "REQUIRED", "Propose at least one time."))
	case len(in.Slots) > maxSlots:
		bad = append(bad, detail("slots", "TOO_MANY", fmt.Sprintf("At most %d times.", maxSlots)))
	}
	now = now.Truncate(time.Second)
	for i, raw := range in.Slots {
		field := fmt.Sprintf("slots[%d]", i)
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(raw))
		if err != nil {
			bad = append(bad, detail(field, "INVALID_FORMAT", "Give a moment like 2026-12-26T15:00:00+07:00."))
			continue
		}
		t = t.Truncate(time.Second)
		switch {
		case containsTime(out.slots, t):
			bad = append(bad, detail(field, "NOT_UNIQUE", "Each time once."))
		case !t.After(now):
			bad = append(bad, detail(field, "IN_THE_PAST", "Pick a time that has not passed."))
		}
		out.slots = append(out.slots, t)
	}

	switch {
	case in.CandidateVenues == nil:
		bad = append(bad, detail("candidate_venues", "REQUIRED", "Send the list of venues, empty if none."))
	case len(in.CandidateVenues) > maxVenues:
		bad = append(bad, detail("candidate_venues", "TOO_MANY", fmt.Sprintf("At most %d places.", maxVenues)))
	default:
		seen := map[string]bool{}
		for i, v := range in.CandidateVenues {
			v = strings.TrimSpace(v)
			if seen[v] {
				bad = append(bad, detail(fmt.Sprintf("candidate_venues[%d]", i), "NOT_UNIQUE", "Each place once."))
				continue
			}
			seen[v] = true
			out.venues = append(out.venues, v)
		}
	}
	return out, bad
}

func containsTime(list []time.Time, t time.Time) bool {
	for _, e := range list {
		if e.Equal(t) {
			return true
		}
	}
	return false
}

// unknownVenues names, as problems, the venues that do not exist. in is the
// request's list, so the index in the field is the position the client sent.
func (h *handler) unknownVenues(ctx context.Context, in []string, wanted []string) ([]apikit.Detail, error) {
	if len(wanted) == 0 {
		return nil, nil
	}
	rows, err := h.pool.Query(ctx, "SELECT id FROM venues WHERE id = ANY($1::text[])", wanted)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	found := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		found[id] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var bad []apikit.Detail
	for i, v := range in {
		if v = strings.TrimSpace(v); !found[v] && !seenBefore(in[:i], v) {
			bad = append(bad, detail(fmt.Sprintf("candidate_venues[%d]", i), "UNKNOWN_REFERENCE", "There is no such place."))
		}
	}
	return bad, nil
}

func seenBefore(list []string, v string) bool {
	for _, e := range list {
		if strings.TrimSpace(e) == v {
			return true
		}
	}
	return false
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	account, ok := h.account(w, r)
	if !ok {
		return
	}
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		apikit.Write(w, r, apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "Send the body as application/json."))
		return
	}
	var in createInput
	if e := apikit.Decode(w, r, &in); e != nil {
		apikit.Write(w, r, e)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), createTimeout)
	defer cancel()

	clean, bad := check(in, bizclock.Now())
	if len(in.CandidateVenues) <= maxVenues && in.CandidateVenues != nil {
		more, err := h.unknownVenues(ctx, in.CandidateVenues, clean.venues)
		if err != nil {
			fail(w, r, err)
			return
		}
		bad = append(bad, more...)
	}
	if len(bad) > 0 {
		apikit.Write(w, r, apikit.Invalid(bad...))
		return
	}

	id, err := h.insert(ctx, account, clean)
	if err != nil {
		fail(w, r, err)
		return
	}
	recs, err := h.store.OwnMeetups(ctx, account, []string{id})
	if err != nil || recs[id] == nil {
		if err == nil {
			err = errors.New("created meetup not readable")
		}
		fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/v1/meetups/"+id)
	apikit.JSON(w, http.StatusCreated, recs[id])
}

// insert writes the meetup and its children in one transaction, retrying with a
// new code when the database says the code is taken (the unique key is the only
// collision check, so two simultaneous creates cannot share one).
func (h *handler) insert(ctx context.Context, account string, c cleaned) (string, error) {
	for range codeAttempts {
		id, err := h.attempt(ctx, account, c)
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "uq_meetups_code" {
			continue
		}
		return id, convert(err)
	}
	return "", errors.New("no free invite code after several attempts")
}

// convert gives a venue deleted between the check and the insert its contract
// answer instead of a 500.
func convert(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23503" {
		return apikit.Invalid(detail("candidate_venues", "UNKNOWN_REFERENCE", "There is no such place."))
	}
	return err
}

// ordinals is 1..n, the positions a list is stored in.
func ordinals(n int) []int32 {
	out := make([]int32, n)
	for i := range out {
		out[i] = int32(i + 1)
	}
	return out
}

func (h *handler) attempt(ctx context.Context, account string, c cleaned) (string, error) {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	profile, err := auth.ProfileOn(ctx, tx, account)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", apikit.Unauthenticated()
		}
		return "", err
	}
	now := bizclock.Now()
	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO meetups (code, account_id, title, description, organizer, payer, status, split_mode,
			reminder_channel, source, position, created_at, updated_at)
		VALUES ($1, $2::text::uuid, $3, $4, $5, $5, 'polling', 'orders', $6, 'app',
			(SELECT COALESCE(MAX(position), -1) + 1 FROM meetups), $7, $7)
		RETURNING id`,
		h.newCode(c.title), account, c.title, c.description, profile.Name, profile.ReminderChannel, now).Scan(&id)
	if err != nil {
		return "", err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO meetup_slots (meetup_id, starts_at, position)
		SELECT $1::text, s.t, s.p::smallint FROM unnest($2::timestamptz[], $3::int[]) AS s(t, p)`,
		id, c.slots, ordinals(len(c.slots))); err != nil {
		return "", err
	}
	if len(c.venues) > 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO meetup_candidate_venues (meetup_id, venue_id, position)
			SELECT $1::text, s.v, s.p::smallint FROM unnest($2::text[], $3::int[]) AS s(v, p)`,
			id, c.venues, ordinals(len(c.venues))); err != nil {
			return "", err
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO meetup_people (meetup_id, name, position) VALUES ($1, $2, 1)`, id, profile.Name); err != nil {
		return "", err
	}
	return id, tx.Commit(ctx)
}
