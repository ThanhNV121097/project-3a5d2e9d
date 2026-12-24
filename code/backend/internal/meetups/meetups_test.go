package meetups_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/data"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/db"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/meetups"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/ratelimit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/migrations"
)

const (
	acctA = "11111111-1111-1111-1111-111111111111"
	acctB = "22222222-2222-2222-2222-222222222222"
	farA  = "2099-12-26T15:00:00+07:00"
	farB  = "2099-12-27T10:00:00+07:00"
)

type fakeSessions struct{}

func (fakeSessions) Account(r *http.Request) (string, bool, error) {
	id := r.Header.Get("X-Test-Account")
	return id, id != "", nil
}

type fixture struct {
	pool *pgxpool.Pool
	h    http.Handler
	next atomic.Pointer[string] // a code the next create is forced to try
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	root, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	var salt [6]byte
	_, _ = rand.Read(salt[:])
	schema := pgx.Identifier{"mtg_" + hex.EncodeToString(salt[:])}.Sanitize()
	if _, err := root.Exec(ctx, strings.Join([]string{"CREATE SCHEMA", schema}, " ")); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = root.Exec(ctx, strings.Join([]string{"DROP SCHEMA", schema, "CASCADE"}, " "))
		root.Close()
	})
	if err := db.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	f := &fixture{pool: pool}
	f.exec(t, `INSERT INTO accounts (id, email, name, password_hash) VALUES
		($1, 'a@example.com', 'Linh', 'x'), ($2, 'b@example.com', 'Minh', 'x')`, acctA, acctB)
	mux := http.NewServeMux()
	deps := meetups.Deps{Pool: pool, Sessions: fakeSessions{}, Admin: fakeCreds{}, Adds: ratelimit.New(20, time.Hour), NewCode: func(title string) string {
		if c := f.next.Swap(nil); c != nil {
			return *c
		}
		return data.NewCode(title)
	}}
	meetups.Register(mux, deps)
	data.Register(mux, data.Deps{Pool: pool, Creds: fakeCreds{}, Adds: deps.Adds, GuestAdd: meetups.AddResponse(deps)})
	f.h = apikit.RequestID(apikit.PathGuard(mux))
	return f
}

type fakeCreds struct{ fakeSessions }

func (fakeCreds) IsAdmin(r *http.Request) (bool, error) { return r.Header.Get("X-Test-Admin") == "1", nil }

func (f *fixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func (f *fixture) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := f.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

type reply struct {
	code   int
	body   map[string]any
	header http.Header
}

func (f *fixture) do(t *testing.T, method, path, contentType string, body any, hdr ...string) reply {
	t.Helper()
	var rd *bytes.Reader
	switch v := body.(type) {
	case nil:
		rd = bytes.NewReader(nil)
	case string:
		rd = bytes.NewReader([]byte(v))
	default:
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rd)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	out := reply{code: rec.Code, header: rec.Header()}
	_ = json.Unmarshal(rec.Body.Bytes(), &out.body)
	return out
}

func (f *fixture) post(t *testing.T, acct string, body any) reply {
	t.Helper()
	hdr := []string{}
	if acct != "" {
		hdr = []string{"X-Test-Account", acct}
	}
	return f.do(t, http.MethodPost, "/v1/my-meetups", "application/json", body, hdr...)
}

func (f *fixture) list(t *testing.T, acct, query string) reply {
	t.Helper()
	hdr := []string{}
	if acct != "" {
		hdr = []string{"X-Test-Account", acct}
	}
	return f.do(t, http.MethodGet, "/v1/my-meetups"+query, "", nil, hdr...)
}

func (r reply) problem(field, code string) bool {
	e, _ := r.body["error"].(map[string]any)
	list, _ := e["details"].([]any)
	for _, d := range list {
		m, _ := d.(map[string]any)
		if m["field"] == field && m["code"] == code {
			return true
		}
	}
	return false
}

func (r reply) errCode() string {
	e, _ := r.body["error"].(map[string]any)
	s, _ := e["code"].(string)
	return s
}

func (r reply) titles() []string {
	var out []string
	list, _ := r.body["items"].([]any)
	for _, e := range list {
		m, _ := e.(map[string]any)
		out = append(out, m["title"].(string))
	}
	return out
}

func want(t *testing.T, r reply, code int) {
	t.Helper()
	if r.code != code {
		t.Fatalf("status %d, want %d: %v", r.code, code, r.body)
	}
}

func valid(title string) map[string]any {
	return map[string]any{"title": title, "description": "", "slots": []string{farA, farB}, "candidate_venues": []string{}}
}

func TestCreateStoresAPollingMeetup(t *testing.T) {
	f := newFixture(t)
	f.exec(t, "UPDATE accounts SET reminder_channel = 'zalo' WHERE id = $1", acctB)

	body := valid("Friday drinks")
	body["candidate_venues"] = []string{"hem-24"}
	body["slots"] = []string{"2099-12-26T08:00:00Z", farB}
	r := f.post(t, acctA, body)
	want(t, r, http.StatusCreated)
	id, _ := r.body["id"].(string)
	if loc := r.header.Get("Location"); loc != "/v1/meetups/"+id {
		t.Errorf("Location %q", loc)
	}
	if ct := r.header.Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type %q", ct)
	}
	slots, _ := r.body["slots"].([]any)
	if r.body["status"] != "polling" || r.body["organizer"] != "Linh" || r.body["payer"] != "Linh" ||
		r.body["split_mode"] != "orders" || r.body["reminder_channel"] != "email" ||
		len(slots) != 2 || slots[0] != "2099-12-26T15:00:00+07:00" || slots[1] != farB {
		t.Errorf("body %v", r.body)
	}
	if people, _ := r.body["people"].([]any); len(people) != 1 || people[0] != "Linh" {
		t.Errorf("people %v", r.body["people"])
	}
	if v, _ := r.body["candidate_venues"].([]any); len(v) != 1 || v[0] != "hem-24" {
		t.Errorf("venues %v", r.body["candidate_venues"])
	}
	if _, has := r.body["final_slot"]; has {
		t.Error("final_slot should be omitted while empty")
	}
	if n := f.count(t, "SELECT count(*) FROM meetup_slots WHERE meetup_id = $1", id); n != 2 {
		t.Errorf("%d slot rows", n)
	}

	z := f.post(t, acctB, valid("Quick coffee"))
	want(t, z, http.StatusCreated)
	if z.body["reminder_channel"] != "zalo" || z.body["organizer"] != "Minh" {
		t.Errorf("channel %v", z.body)
	}
}

func TestCreateBoundaries(t *testing.T) {
	f := newFixture(t)
	long := func(n int) string { return strings.Repeat("a", n) }
	ok := valid(long(80))
	ok["description"] = long(300)
	r := f.post(t, acctA, ok)
	want(t, r, http.StatusCreated)
	if r.body["title"] != long(80) || r.body["description"] != long(300) {
		t.Error("80/300 not stored whole")
	}

	for _, c := range []struct {
		name  string
		edit  func(m map[string]any)
		field string
		code  string
	}{
		{"title 81", func(m map[string]any) { m["title"] = long(81) }, "title", "TOO_LONG"},
		{"title blank", func(m map[string]any) { m["title"] = "   " }, "title", "REQUIRED"},
		{"description 301", func(m map[string]any) { m["description"] = long(301) }, "description", "TOO_LONG"},
		{"no slots", func(m map[string]any) { m["slots"] = []string{} }, "slots", "REQUIRED"},
		{"past", func(m map[string]any) { m["slots"] = []string{"2020-01-01T10:00:00+07:00"} }, "slots[0]", "IN_THE_PAST"},
		{"repeat", func(m map[string]any) { m["slots"] = []string{farA, "2099-12-26T08:00:00Z"} }, "slots[1]", "NOT_UNIQUE"},
		{"bad moment", func(m map[string]any) { m["slots"] = []string{"tomorrow"} }, "slots[0]", "INVALID_FORMAT"},
		{"eleven", func(m map[string]any) {
			var s []string
			for i := 1; i <= 11; i++ {
				s = append(s, fmt.Sprintf("2099-12-%02dT10:00:00+07:00", i))
			}
			m["slots"] = s
		}, "slots", "TOO_MANY"},
		{"four venues", func(m map[string]any) { m["candidate_venues"] = []string{"a", "b", "c", "d"} }, "candidate_venues", "TOO_MANY"},
		{"unknown venue", func(m map[string]any) { m["candidate_venues"] = []string{"no-such-venue"} }, "candidate_venues[0]", "UNKNOWN_REFERENCE"},
		{"repeated venue", func(m map[string]any) { m["candidate_venues"] = []string{"hem-24", "hem-24"} }, "candidate_venues[1]", "NOT_UNIQUE"},
		{"venues null", func(m map[string]any) { m["candidate_venues"] = nil }, "candidate_venues", "REQUIRED"},
	} {
		m := valid("Friday drinks")
		c.edit(m)
		r := f.post(t, acctA, m)
		if r.code != http.StatusUnprocessableEntity || r.errCode() != "VALIDATION_FAILED" || !r.problem(c.field, c.code) {
			t.Errorf("%s: %d %v", c.name, r.code, r.body)
		}
	}

	// Every problem of one request comes back together.
	all := f.post(t, acctA, map[string]any{"title": "", "slots": []string{}, "candidate_venues": []string{"nope"}})
	if !all.problem("title", "REQUIRED") || !all.problem("slots", "REQUIRED") || !all.problem("candidate_venues[0]", "UNKNOWN_REFERENCE") {
		t.Errorf("not all reported: %v", all.body)
	}
	if n := f.count(t, "SELECT count(*) FROM meetups WHERE title = 'Friday drinks'"); n != 0 {
		t.Errorf("%d meetups made by refused requests", n)
	}
}

func TestCreateRefusals(t *testing.T) {
	f := newFixture(t)
	if r := f.post(t, "", valid("x")); r.code != http.StatusUnauthorized || r.errCode() != "UNAUTHENTICATED" {
		t.Errorf("no session: %d %v", r.code, r.body)
	}
	for _, field := range []string{"code", "status", "organizer", "reminder_channel", "people", "account_id"} {
		m := valid("Friday drinks")
		m[field] = "x"
		r := f.post(t, acctA, m)
		if r.code != http.StatusBadRequest || r.errCode() != "MALFORMED_REQUEST" || !r.problem(field, "UNKNOWN_FIELD") {
			t.Errorf("%s: %d %v", field, r.code, r.body)
		}
	}
	b, _ := json.Marshal(valid("Friday drinks"))
	if r := f.do(t, http.MethodPost, "/v1/my-meetups", "text/plain", string(b), "X-Test-Account", acctA); r.code != http.StatusBadRequest || r.errCode() != "MALFORMED_REQUEST" {
		t.Errorf("text/plain: %d %v", r.code, r.body)
	}
	if r := f.do(t, http.MethodPost, "/v1/meetups", "application/json", valid("Friday drinks"), "X-Test-Account", acctA); r.code != http.StatusForbidden {
		t.Errorf("organizer on the admin's route: %d %v", r.code, r.body)
	}
	if n := f.count(t, "SELECT count(*) FROM meetups WHERE account_id IS NOT NULL"); n != 0 {
		t.Errorf("%d meetups made by refused requests", n)
	}
}

func TestInviteCode(t *testing.T) {
	f := newFixture(t)
	shape := regexp.MustCompile(`^[a-z0-9-]{1,12}-[a-z0-9]{4}$`)
	for title, prefix := range map[string]string{
		"Saturday catch-up": "saturday-cat-", "☕☕": "meetup-", "Hạnh's Đêm!": "hanh-s-dem-",
	} {
		r := f.post(t, acctA, valid(title))
		want(t, r, http.StatusCreated)
		code, _ := r.body["code"].(string)
		if !shape.MatchString(code) || len(code) > 20 || !strings.HasPrefix(code, prefix) {
			t.Errorf("%q got code %q", title, code)
		}
	}

	// A code that is taken is retried, never shared.
	first := f.post(t, acctA, valid("Friday drinks"))
	taken, _ := first.body["code"].(string)
	forced := taken
	f.next.Store(&forced)
	second := f.post(t, acctB, valid("Friday drinks"))
	want(t, second, http.StatusCreated)
	if second.body["code"] == taken || second.body["code"] == "" {
		t.Errorf("collision not retried: %v", second.body["code"])
	}

	// The database refuses a change of code from any writer.
	_, err := f.pool.Exec(context.Background(), "UPDATE meetups SET code = 'changed-0000' WHERE code = $1", taken)
	if err == nil || apikit.Classify(err).Status != http.StatusUnprocessableEntity {
		t.Errorf("code change: %v", err)
	}
	if _, err := f.pool.Exec(context.Background(), "UPDATE meetups SET code = code, title = 'Same code' WHERE code = $1", taken); err != nil {
		t.Errorf("setting the code to itself: %v", err)
	}
	// The admin's generic edit names the field.
	id, _ := first.body["id"].(string)
	put := f.do(t, http.MethodPut, "/v1/meetups/"+id, "application/json",
		map[string]any{"title": "Friday drinks", "code": "changed-0000", "slots": []string{farA}}, "X-Test-Admin", "1")
	if put.code != http.StatusUnprocessableEntity || !put.problem("code", "NOT_ALLOWED") {
		t.Errorf("admin put: %d %v", put.code, put.body)
	}
}

func TestListIsTheOrganizersOwn(t *testing.T) {
	f := newFixture(t)
	mk := func(acct, title string, slots ...string) string {
		m := valid(title)
		m["slots"] = slots
		r := f.post(t, acct, m)
		want(t, r, http.StatusCreated)
		return r.body["id"].(string)
	}
	late := mk(acctA, "Late", "2099-12-20T10:00:00+07:00")
	mk(acctA, "Early", "2099-12-26T10:00:00+07:00")
	mk(acctA, "Mid", "2099-12-28T09:00:00+07:00")
	old := mk(acctA, "Old", "2099-11-01T10:00:00+07:00")
	older := mk(acctA, "Older", "2099-10-01T10:00:00+07:00")
	mk(acctB, "Quick coffee", "2099-12-26T10:00:00+07:00")

	// Late is locked to a later time than its first slot, so it sorts by that.
	f.exec(t, `INSERT INTO meetup_slots (meetup_id, starts_at, position) VALUES ($1, '2099-12-30T15:00:00+07:00', 2)`, late)
	f.exec(t, `UPDATE meetups SET status = 'scheduled', final_slot = '2099-12-30T15:00:00+07:00', venue_id = 'hem-24' WHERE id = $1`, late)
	f.exec(t, `UPDATE meetups SET status = 'settled', final_slot = starts_at, venue_id = 'hem-24'
		FROM meetup_slots s WHERE meetups.id = s.meetup_id AND meetups.id = ANY($1::text[])`, []string{old, older})

	open := f.list(t, acctA, "?state=open")
	want(t, open, http.StatusOK)
	if got := strings.Join(open.titles(), ","); got != "Early,Mid,Late" {
		t.Errorf("open order %q", got)
	}
	if open.body["total"] != float64(3) || open.body["limit"] != float64(12) || open.body["page"] != float64(1) {
		t.Errorf("paging %v", open.body)
	}
	if got := strings.Join(f.list(t, acctA, "?state=settled").titles(), ","); got != "Old,Older" {
		t.Errorf("settled order %q", got)
	}
	if got := strings.Join(f.list(t, acctB, "?state=open").titles(), ","); got != "Quick coffee" {
		t.Errorf("B's list %q", got)
	}

	// Late's card carries its locked time on the Vietnam clock and its counts.
	items, _ := open.body["items"].([]any)
	card, _ := items[2].(map[string]any)
	if card["final_slot"] != "2099-12-30T15:00:00+07:00" || card["venue"] != "hem-24" || card["people_count"] != float64(1) || card["answered_count"] != float64(0) {
		t.Errorf("card %v", card)
	}
	if _, has := card["_source"]; has {
		t.Error("_source leaked")
	}

	// Answers are counted from the responses of each meetup.
	f.exec(t, `INSERT INTO meetup_people (meetup_id, name, position) VALUES ($1, 'Mai', 2), ($1, 'Nam', 3)`, late)
	f.exec(t, `INSERT INTO responses (id, meetup_id, person_id, position)
		SELECT 'r-' || name, meetup_id, id, 900 + position FROM meetup_people WHERE meetup_id = $1 AND position > 1`, late)
	card, _ = f.list(t, acctA, "?state=open").body["items"].([]any)[2].(map[string]any)
	if card["answered_count"] != float64(2) || card["people_count"] != float64(3) {
		t.Errorf("counts %v", card)
	}

	if l := f.list(t, acctA, "?state=open&limit=1000"); l.body["limit"] != float64(100) {
		t.Errorf("limit %v", l.body["limit"])
	}
	if l := f.list(t, acctA, "?state=open&page=9"); l.code != http.StatusOK || len(l.titles()) != 0 || l.body["total"] != float64(3) {
		t.Errorf("past the end: %d %v", l.code, l.body)
	}
	if l := f.list(t, acctB, "?state=settled"); l.code != http.StatusOK || l.body["total"] != float64(0) || len(l.titles()) != 0 {
		t.Errorf("empty history: %d %v", l.code, l.body)
	}

	if r := f.list(t, "", "?state=open"); r.code != http.StatusUnauthorized || r.errCode() != "UNAUTHENTICATED" {
		t.Errorf("signed out: %d %v", r.code, r.body)
	}
	for _, c := range []struct{ q, field string }{
		{"", "state"}, {"?state=closed", "state"}, {"?state=open&page=0", "page"},
		{"?state=open&limit=x", "limit"}, {"?state=open&sort=title", "sort"}, {"?state=open&state=settled", "state"},
	} {
		if r := f.list(t, acctA, c.q); r.code != http.StatusUnprocessableEntity || r.errCode() != "VALIDATION_FAILED" || !hasField(r, c.field) {
			t.Errorf("%q: %d %v", c.q, r.code, r.body)
		}
	}
}

func hasField(r reply, field string) bool {
	e, _ := r.body["error"].(map[string]any)
	list, _ := e["details"].([]any)
	for _, d := range list {
		if m, _ := d.(map[string]any); m["field"] == field {
			return true
		}
	}
	return false
}

func TestAnotherOrganizersMeetupIsNotFound(t *testing.T) {
	f := newFixture(t)
	r := f.post(t, acctB, valid("B meetup"))
	want(t, r, http.StatusCreated)
	id, code := r.body["id"].(string), r.body["code"].(string)

	if got := f.do(t, http.MethodGet, "/v1/meetups/"+id, "", nil, "X-Test-Account", acctA); got.code != http.StatusNotFound || got.errCode() != "NOT_FOUND" {
		t.Errorf("A reads B's: %d %v", got.code, got.body)
	}
	got := f.do(t, http.MethodGet, "/v1/meetups/"+id+"?code="+code, "", nil, "X-Test-Account", acctA)
	want(t, got, http.StatusOK)
	for _, k := range []string{"bill_total", "paid", "reminder_channel"} {
		if _, has := got.body[k]; has {
			t.Errorf("%s leaked with the invite code", k)
		}
	}
	if got.body["title"] != "B meetup" {
		t.Errorf("public fields: %v", got.body)
	}
	if bad := f.do(t, http.MethodGet, "/v1/meetups/"+id+"?code=wrong-0000", "", nil, "X-Test-Account", acctA); bad.code != http.StatusNotFound {
		t.Errorf("wrong code: %d", bad.code)
	}
	mine := f.do(t, http.MethodGet, "/v1/meetups/"+id, "", nil, "X-Test-Account", acctB)
	want(t, mine, http.StatusOK)
	if _, has := mine.body["bill_total"]; !has {
		t.Error("the owner reads the private fields")
	}
}
