package data

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

const maxBody = 64 << 10

// body is a decoded JSON object, its numbers kept exact.
type body map[string]any

func malformed(msg string) error {
	return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, msg)
}

func readBody(w http.ResponseWriter, r *http.Request) (body, error) {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return nil, malformed("Send the body as application/json.")
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.UseNumber()
	var b body
	if err := dec.Decode(&b); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return nil, malformed("The request body is too large.")
		}
		return nil, malformed("The request body is not a JSON object.")
	}
	if b == nil || dec.More() {
		return nil, malformed("The request body is not a single JSON object.")
	}
	return b, nil
}

// checked is a body that passed validation: every writable field of the
// collection, absent ones at their default.
type checked struct {
	vals   map[string]any
	source *string
}

func validate(c *collection, b body) (*checked, problems) {
	var bad problems
	out := &checked{vals: map[string]any{}}
	for key, raw := range b {
		if key == "_source" {
			s, ok := raw.(string)
			s = strings.TrimSpace(s)
			if !ok || s == "" || utf8.RuneCountInString(s) > 60 {
				bad.add(key, "INVALID_FORMAT", "Give 1 to 60 characters.")
			} else {
				out.source = &s
			}
			continue
		}
		f := c.field(key)
		switch {
		case key == "created_at":
			bad.add(key, "NOT_ALLOWED", "The server sets this.")
		case f == nil:
			bad.add(key, "UNKNOWN_FIELD", "There is no such field.")
		case f.Readonly:
			bad.add(key, "NOT_ALLOWED", "The server sets this.")
		}
	}
	for i := range c.Fields {
		f := &c.Fields[i]
		if f.Readonly {
			continue
		}
		raw, present := b[f.Name]
		v, d := checkField(f, raw, present)
		if d != nil {
			bad = append(bad, *d)
			continue
		}
		out.vals[f.Name] = v
	}
	sort.SliceStable(bad, func(i, j int) bool { return bad[i].Field < bad[j].Field })
	return out, bad
}

func checkField(f *field, raw any, present bool) (any, *apikit.Detail) {
	d := func(code, msg string) (any, *apikit.Detail) {
		return nil, &apikit.Detail{Field: f.Name, Code: code, Message: msg}
	}
	switch f.Type {
	case tText, tRef:
		s := ""
		if present && raw != nil {
			str, ok := raw.(string)
			if !ok {
				return d("INVALID_FORMAT", "Give text.")
			}
			s = strings.TrimSpace(str)
		}
		if s == "" {
			s = f.Default
		}
		if s == "" {
			switch {
			case f.Required:
				return d("REQUIRED", "This is required.")
			case f.Type == tRef:
				return nil, nil
			}
			return "", nil
		}
		if f.Max > 0 && utf8.RuneCountInString(s) > f.Max {
			return d("TOO_LONG", fmt.Sprintf("At most %d characters.", f.Max))
		}
		if len(f.Options) > 0 && !slices.Contains(f.Options, s) {
			return d("NOT_ALLOWED", "Pick one of: "+strings.Join(f.Options, ", ")+".")
		}
		return s, nil
	case tInt:
		n := f.DefInt
		if present && raw != nil {
			num, ok := raw.(json.Number)
			if !ok {
				return d("INVALID_FORMAT", "Give a whole number.")
			}
			v, err := num.Int64()
			if err != nil {
				return d("INVALID_FORMAT", "Give a whole number.")
			}
			n = v
		}
		if n < f.Lo || n > f.Hi {
			return d("OUT_OF_RANGE", fmt.Sprintf("Give a number from %d to %d.", f.Lo, f.Hi))
		}
		if len(f.IntSet) > 0 && !slices.Contains(f.IntSet, n) {
			return d("NOT_ALLOWED", "That value is not one of the choices.")
		}
		return n, nil
	case tTime:
		if !present || raw == nil {
			return nil, nil
		}
		s, ok := raw.(string)
		if !ok {
			return d("INVALID_FORMAT", "Give a moment like 2026-12-26T15:00:00+07:00.")
		}
		if s = strings.TrimSpace(s); s == "" {
			return nil, nil
		}
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return d("INVALID_FORMAT", "Give a moment like 2026-12-26T15:00:00+07:00.")
		}
		return t, nil
	case tList:
		items := []string{}
		if present && raw != nil {
			arr, ok := raw.([]any)
			if !ok {
				return d("INVALID_FORMAT", "Give a list.")
			}
			for _, e := range arr {
				s, ok := e.(string)
				if !ok || strings.TrimSpace(s) == "" {
					return d("INVALID_FORMAT", "Every item must be some text.")
				}
				s = strings.TrimSpace(s)
				if f.ItemMax > 0 && utf8.RuneCountInString(s) > f.ItemMax {
					return d("TOO_LONG", fmt.Sprintf("Each item at most %d characters.", f.ItemMax))
				}
				items = append(items, s)
			}
		}
		if f.Max > 0 && len(items) > f.Max {
			return d("TOO_MANY", fmt.Sprintf("At most %d items.", f.Max))
		}
		if distinct(items) != len(items) {
			return d("NOT_UNIQUE", "Each item once.")
		}
		return items, nil
	}
	return d("INVALID_FORMAT", "Not a value this field takes.")
}

func distinct(items []string) int {
	seen := map[string]bool{}
	for _, s := range items {
		seen[strings.ToLower(s)] = true
	}
	return len(seen)
}

// ---- database helpers ----

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

const codeAlphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// newCode is an invite code: the title as a lower-case slug cut to 12, a dash,
// four random characters.
func newCode(title string) string {
	slug := strings.Trim(nonAlnum.ReplaceAllString(fold(stripMarks(title)), "-"), "-")
	if len(slug) > 12 {
		slug = strings.Trim(slug[:12], "-")
	}
	if slug == "" {
		slug = "meetup"
	}
	var b [4]byte
	_, _ = rand.Read(b[:])
	for i := range b {
		b[i] = codeAlphabet[int(b[i])%len(codeAlphabet)]
	}
	return slug + "-" + string(b[:])
}

var referencedFrom = regexp.MustCompile(`from table "([^"]+)"`)

var collectionOf = map[string]string{
	"menu_items": "menu_items", "meetups": "meetups", "meetup_candidate_venues": "meetups",
	"orders": "orders", "responses": "responses",
}

// classify gives the failures this package anticipates their contract answer;
// anything else is returned as it is for apikit.Fail.
func classify(err error, deleting bool) error {
	var pg *pgconn.PgError
	if !errors.As(err, &pg) {
		return err
	}
	switch pg.Code {
	case "23503":
		if !deleting {
			return apikit.Invalid(apikit.Detail{Code: "UNKNOWN_REFERENCE", Message: "A record it points to does not exist."})
		}
		by := "other records"
		if m := referencedFrom.FindStringSubmatch(pg.Detail); m != nil {
			if name, ok := collectionOf[m[1]]; ok {
				by = name
			}
		}
		return apikit.E(http.StatusConflict, apikit.CodeConflict, "This record is still used by "+by+".",
			apikit.Detail{Code: "REFERENCED", Message: "Still used by " + by + "."})
	case "23505":
		switch pg.ConstraintName {
		case "uq_responses_person_id", "uq_meetup_people_meetup_id_name_key":
			return apikit.E(http.StatusConflict, apikit.CodeConflict, "That name already has an answer on this meetup.",
				apikit.Detail{Field: "name", Code: "NAME_TAKEN"})
		}
	}
	return err
}

// NewStore is the Store over pool.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{db: pool, pool: pool} }

func (s *Store) inTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func insertRow(ctx context.Context, q queryer, c *collection, id string, vals, extra map[string]any, source string, now time.Time) error {
	var a args
	cols := []string{"id", "position", "source", "created_at", "updated_at"}
	ph := []string{a.add(id), "(SELECT COALESCE(MAX(position), -1) + 1 FROM " + c.Table + ")", a.add(source), a.add(now), a.add(now)}
	for _, f := range c.Fields {
		if col := f.writeCol(); col != "" {
			cols = append(cols, col)
			ph = append(ph, a.add(vals[f.Name]))
		}
	}
	for _, k := range sortedKeys(extra) {
		cols = append(cols, k)
		ph = append(ph, extraPlaceholder(k, extra[k], &a))
	}
	stmt := strings.Join([]string{"INSERT INTO", c.Table, "(" + strings.Join(cols, ", ") + ")", "VALUES (" + strings.Join(ph, ", ") + ")"}, " ")
	_, err := q.Exec(ctx, stmt, a...)
	return err
}

// updateRow sets every writable column of the record and stamps updated_at.
// It answers whether the record exists.
func updateRow(ctx context.Context, q queryer, c *collection, id string, vals, extra map[string]any, source *string, now time.Time) (bool, error) {
	var a args
	sets := []string{"updated_at = " + a.add(now)}
	if source != nil {
		sets = append(sets, "source = "+a.add(*source))
	}
	for _, f := range c.Fields {
		if col := f.writeCol(); col != "" {
			sets = append(sets, col+" = "+a.add(vals[f.Name]))
		}
	}
	for _, k := range sortedKeys(extra) {
		sets = append(sets, k+" = "+extraPlaceholder(k, extra[k], &a))
	}
	stmt := strings.Join([]string{"UPDATE", c.Table, "SET", strings.Join(sets, ", "), "WHERE id = " + a.add(id)}, " ")
	tag, err := q.Exec(ctx, stmt, a...)
	return tag.RowsAffected() > 0, err
}

// extraPlaceholder passes a uuid as text and casts it in SQL, which every
// driver encoding agrees on.
func extraPlaceholder(col string, v any, a *args) string {
	if col == "person_id" {
		return a.add(v) + "::text::uuid"
	}
	return a.add(v)
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func checkRefs(ctx context.Context, q queryer, c *collection, vals map[string]any) (problems, error) {
	var bad problems
	for i := range c.Fields {
		f := &c.Fields[i]
		id, _ := vals[f.Name].(string)
		if f.Type != tRef || id == "" {
			continue
		}
		var ok bool
		stmt := strings.Join([]string{"SELECT EXISTS (SELECT 1 FROM", collections[f.Ref].Table, "WHERE id = $1)"}, " ")
		if err := q.QueryRow(ctx, stmt, id).Scan(&ok); err != nil {
			return nil, err
		}
		if !ok {
			bad.add(f.Name, "UNKNOWN_REFERENCE", "There is no such record.")
		}
	}
	return bad, nil
}

// Writer is the owner's write of one collection. This package supplies one
// for each of the six; a story that owns a collection's rules registers its
// own through Deps.Writers and the routes call that instead.
type Writer interface {
	Create(ctx context.Context, b map[string]any) (id string, err error)
	Replace(ctx context.Context, id string, b map[string]any) error
	Delete(ctx context.Context, id string) error
}

type baseWriter struct {
	s *Store
	c *collection
}

func (w baseWriter) Create(ctx context.Context, b map[string]any) (string, error) {
	ck, bad := validate(w.c, b)
	if err := bad.err(); err != nil {
		return "", err
	}
	id := newID()
	err := w.s.inTx(ctx, func(tx pgx.Tx) error { return w.s.save(ctx, tx, w.c, id, true, ck, bizclock.Now()) })
	return id, classify(err, false)
}

func (w baseWriter) Replace(ctx context.Context, id string, b map[string]any) error {
	ck, bad := validate(w.c, b)
	if err := bad.err(); err != nil {
		return err
	}
	return classify(w.s.inTx(ctx, func(tx pgx.Tx) error { return w.s.save(ctx, tx, w.c, id, false, ck, bizclock.Now()) }), false)
}

func (w baseWriter) Delete(ctx context.Context, id string) error {
	stmt := strings.Join([]string{"DELETE FROM", w.c.Table, "WHERE id = $1"}, " ")
	tag, err := w.s.pool.Exec(ctx, stmt, id)
	if err != nil {
		return classify(err, true)
	}
	if tag.RowsAffected() == 0 {
		return apikit.NotFound()
	}
	return nil
}

// save writes one validated record inside tx.
func (s *Store) save(ctx context.Context, tx pgx.Tx, c *collection, id string, create bool, ck *checked, now time.Time) error {
	bad, err := checkRefs(ctx, tx, c, ck.vals)
	if err != nil {
		return err
	}
	if e := bad.err(); e != nil {
		return e
	}
	switch c.Name {
	case "meetups":
		return s.saveMeetup(ctx, tx, c, id, create, ck, now)
	case "responses":
		return s.saveResponse(ctx, tx, c, id, create, ck, now)
	case "orders":
		return s.saveOrder(ctx, tx, c, id, create, ck, now)
	}
	source := "app"
	if ck.source != nil {
		source = *ck.source
	}
	if create {
		return insertRow(ctx, tx, c, id, ck.vals, nil, source, now)
	}
	ok, err := updateRow(ctx, tx, c, id, ck.vals, nil, ck.source, now)
	if err == nil && !ok {
		return apikit.NotFound()
	}
	return err
}

// ---- meetups ----

func (s *Store) saveMeetup(ctx context.Context, tx pgx.Tx, c *collection, id string, create bool, ck *checked, now time.Time) error {
	v := ck.vals
	var bad problems
	slots := []time.Time{}
	for _, raw := range v["slots"].([]string) {
		t, err := time.Parse(time.RFC3339, raw)
		switch {
		case err != nil:
			bad.add("slots", "INVALID_FORMAT", "Give moments like 2026-12-26T15:00:00+07:00.")
		case slices.ContainsFunc(slots, t.Equal):
			bad.add("slots", "NOT_UNIQUE", "Each time once.")
		default:
			slots = append(slots, t)
		}
	}
	if len(slots) == 0 && len(bad) == 0 {
		bad.add("slots", "REQUIRED", "Propose at least one time.")
	}
	final, hasFinal := v["final_slot"].(time.Time)
	if hasFinal && !slices.ContainsFunc(slots, final.Equal) {
		bad.add("final_slot", "NOT_IN_MEETUP", "The locked time must be one of the proposed times.")
	}
	venue, _ := v["venue"].(string)
	if v["status"] != "polling" {
		if !hasFinal {
			bad.add("final_slot", "REQUIRED", "A meetup past polling has a locked time.")
		}
		if venue == "" {
			bad.add("venue", "REQUIRED", "A meetup past polling has a locked venue.")
		}
	}
	people := v["people"].([]string)
	known := map[string]bool{}
	for _, n := range people {
		known[strings.ToLower(n)] = true
	}
	for _, n := range v["paid"].([]string) {
		if !known[strings.ToLower(n)] {
			bad.add("paid", "NOT_IN_MEETUP", n+" is not on this meetup.")
		}
	}
	for _, vid := range v["candidate_venues"].([]string) {
		var ok bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM venues WHERE id = $1)", vid).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			bad.add("candidate_venues", "UNKNOWN_REFERENCE", vid+" is not a venue.")
		}
	}
	if e := bad.err(); e != nil {
		return e
	}

	if create {
		code, err := s.freeCode(ctx, tx, v["title"].(string))
		if err != nil {
			return err
		}
		source := "app"
		if ck.source != nil {
			source = *ck.source
		}
		if err := insertRow(ctx, tx, c, id, v, map[string]any{"code": code}, source, now); err != nil {
			return err
		}
	} else {
		var locked int
		if err := tx.QueryRow(ctx, "SELECT 1 FROM meetups WHERE id = $1 FOR UPDATE", id).Scan(&locked); err != nil {
			return err // no rows is 404 through apikit.Fail
		}
		if _, err := updateRow(ctx, tx, c, id, v, nil, ck.source, now); err != nil {
			return err
		}
	}
	return saveMeetupChildren(ctx, tx, id, slots, v)
}

func (s *Store) freeCode(ctx context.Context, q queryer, title string) (string, error) {
	for range 5 {
		code := newCode(title)
		var taken bool
		if err := q.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM meetups WHERE code = $1)", code).Scan(&taken); err != nil {
			return "", err
		}
		if !taken {
			return code, nil
		}
	}
	return "", errors.New("no free invite code")
}

// saveMeetupChildren makes the slots, candidate venues and people exactly the
// given lists, by diff: a name that stays keeps its row, edit token, paid
// tick and share; one that goes is deleted with its answers and orders.
func saveMeetupChildren(ctx context.Context, tx pgx.Tx, id string, slots []time.Time, v map[string]any) error {
	for i, t := range slots {
		if _, err := tx.Exec(ctx, `INSERT INTO meetup_slots (meetup_id, starts_at, position) VALUES ($1, $2, $3)
			ON CONFLICT (meetup_id, starts_at) DO UPDATE SET position = EXCLUDED.position`, id, t, i+1); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, "DELETE FROM meetup_slots WHERE meetup_id = $1 AND NOT (starts_at = ANY($2::timestamptz[]))", id, slots); err != nil {
		return err
	}
	cands := v["candidate_venues"].([]string)
	for i, vid := range cands {
		if _, err := tx.Exec(ctx, `INSERT INTO meetup_candidate_venues (meetup_id, venue_id, position) VALUES ($1, $2, $3)
			ON CONFLICT (meetup_id, venue_id) DO UPDATE SET position = EXCLUDED.position`, id, vid, i+1); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, "DELETE FROM meetup_candidate_venues WHERE meetup_id = $1 AND NOT (venue_id = ANY($2::text[]))", id, cands); err != nil {
		return err
	}
	kept := []string{}
	for i, name := range v["people"].([]string) {
		var pid string
		if err := tx.QueryRow(ctx, `INSERT INTO meetup_people (meetup_id, name, position) VALUES ($1, $2, $3)
			ON CONFLICT ON CONSTRAINT uq_meetup_people_meetup_id_name_key DO UPDATE SET name = EXCLUDED.name, position = EXCLUDED.position
			RETURNING id::text`, id, name, i+1).Scan(&pid); err != nil {
			return err
		}
		kept = append(kept, pid)
	}
	if _, err := tx.Exec(ctx, "DELETE FROM meetup_people WHERE meetup_id = $1 AND NOT (id::text = ANY($2::text[]))", id, kept); err != nil {
		return err
	}
	paid := []string{}
	for _, n := range v["paid"].([]string) {
		paid = append(paid, strings.ToLower(strings.TrimSpace(n)))
	}
	_, err := tx.Exec(ctx, "UPDATE meetup_people SET has_paid = (name_key = ANY($2::text[])) WHERE meetup_id = $1", id, paid)
	return err
}
