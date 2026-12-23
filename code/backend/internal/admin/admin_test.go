package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/auth"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/db"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/password"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/ratelimit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/migrations"
)

const (
	adminEmail  = "boss@example.com"
	adminPass   = "right-password"
	orgEmail    = "lan@example.com"
	orgPassword = "organizer-pass"
)

type env struct {
	t       *testing.T
	pool    *pgxpool.Pool
	handler http.Handler
}

// newEnv applies the real migrations in a schema of its own, mounts the admin
// and organizer routes, and makes one admin and one organizer account. It
// skips when there is no TEST_DATABASE_URL.
func newEnv(t *testing.T) *env {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("admin_%d", time.Now().UnixNano())
	root, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(root.Close)
	if _, err := root.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = root.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE") })
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	failures := ratelimit.NewFailures(10, 15*time.Minute)
	organizers := auth.Sessions{Pool: pool}
	mux := http.NewServeMux()
	auth.Register(mux, auth.Deps{Pool: pool, SignUps: ratelimit.New(100, time.Hour), Failures: failures})
	Register(mux, Deps{Pool: pool, Failures: failures, Organizer: organizers})
	e := &env{t: t, pool: pool, handler: apikit.RequestID(apikit.PathGuard(mux))}
	// The migrations seed the sample meetups and venues; the figures are
	// worked out here from rows the test chose.
	e.exec(`DELETE FROM meetups`)
	e.exec(`DELETE FROM menu_items`)
	e.exec(`DELETE FROM venues`)
	for _, a := range [][3]string{{adminEmail, "admin", adminPass}, {orgEmail, "organizer", orgPassword}} {
		hash, err := password.Hash(a[2])
		if err != nil {
			t.Fatal(err)
		}
		e.exec(`INSERT INTO accounts (email, name, password_hash, role) VALUES ($1, 'Someone', $2, $3)`, a[0], hash, a[1])
	}
	return e
}

func (e *env) exec(query string, args ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(), query, args...); err != nil {
		e.t.Fatalf("%s: %v", query, err)
	}
}

type reply struct{ *httptest.ResponseRecorder }

func (e *env) send(method, path, body, contentType string, cookies ...*http.Cookie) reply {
	e.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return reply{rec}
}

func (e *env) do(method, path, body string, cookies ...*http.Cookie) reply {
	e.t.Helper()
	return e.send(method, path, body, "application/json", cookies...)
}

func (e *env) signIn(email, pass string) reply {
	e.t.Helper()
	b, _ := json.Marshal(map[string]string{"email": email, "password": pass})
	return e.do("POST", "/v1/admin/sessions", string(b))
}

func (r reply) cookie(name string) *http.Cookie {
	for _, c := range (&http.Response{Header: r.Header()}).Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// errorOf is the envelope's code, first detail code and message.
func (r reply) errorOf() (code, detail, message string) {
	var env struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
			Details []struct {
				Code string `json:"code"`
			} `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &env); err != nil {
		return "unreadable: " + r.Body.String(), "", ""
	}
	if len(env.Error.Details) > 0 {
		detail = env.Error.Details[0].Code
	}
	return env.Error.Code, detail, env.Error.Message
}

func (e *env) expect(r reply, status int, code, detail string) {
	e.t.Helper()
	if r.Code != status {
		e.t.Fatalf("status %d, want %d: %s", r.Code, status, r.Body)
	}
	if code == "" {
		return
	}
	if c, d, _ := r.errorOf(); c != code || d != detail {
		e.t.Fatalf("error %s/%s, want %s/%s: %s", c, d, code, detail, r.Body)
	}
}

// adminCookie signs the admin in; organizerCookie signs the organizer in at
// the organizer's own door.
func (e *env) adminCookie() *http.Cookie {
	e.t.Helper()
	r := e.signIn(adminEmail, adminPass)
	e.expect(r, 200, "", "")
	c := r.cookie(CookieName)
	if c == nil {
		e.t.Fatal("no admin cookie")
	}
	return c
}

func (e *env) organizerCookie() *http.Cookie {
	e.t.Helper()
	b, _ := json.Marshal(map[string]string{"email": orgEmail, "password": orgPassword})
	r := e.do("POST", "/v1/sessions", string(b))
	e.expect(r, 200, "", "")
	c := r.cookie(auth.CookieName)
	if c == nil {
		e.t.Fatal("no organizer cookie")
	}
	return c
}

func TestSignInAnswersTheContractAndSetsOnlyTheAdminCookie(t *testing.T) {
	e := newEnv(t)
	r := e.signIn(" "+strings.ToUpper(adminEmail)+" ", adminPass)
	e.expect(r, 200, "", "")
	var got struct {
		Account map[string]string `json:"account"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Account) != 3 || got.Account["email"] != adminEmail || got.Account["role"] != "admin" || got.Account["name"] == "" {
		t.Fatalf("account %v", got.Account)
	}
	c := r.cookie(CookieName)
	if c == nil || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.MaxAge != 30*24*3600 {
		t.Fatalf("cookie %+v", c)
	}
	if r.cookie(auth.CookieName) != nil {
		t.Fatal("an organizer cookie was set")
	}
	if strings.Contains(r.Body.String(), "$2") || strings.Contains(r.Header().Get("Content-Type"), "text") {
		t.Fatalf("body or type: %s %s", r.Header().Get("Content-Type"), r.Body)
	}
	if r.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("answer is cacheable")
	}
}

func TestSignInRefusalsLookTheSame(t *testing.T) {
	e := newEnv(t)
	wrong := e.signIn(adminEmail, "not-the-password-1")
	unknown := e.signIn("nobody-1@example.com", "12345678")
	organizer := e.signIn(orgEmail, orgPassword)
	malformed := e.signIn("not-an-address", "12345678")
	var want string
	for name, r := range map[string]reply{"wrong": wrong, "unknown": unknown, "organizer": organizer, "malformed": malformed} {
		e.expect(r, 401, "UNAUTHENTICATED", "INVALID_CREDENTIALS")
		if r.cookie(CookieName) != nil || len(r.Result().Cookies()) != 0 {
			t.Fatalf("%s set a cookie", name)
		}
		_, _, msg := r.errorOf()
		if want == "" {
			want = msg
		}
		if msg != want || msg != "Email or password is not right." {
			t.Fatalf("%s says %q", name, msg)
		}
	}
	// The organizer door does not let the admin in either.
	b, _ := json.Marshal(map[string]string{"email": adminEmail, "password": adminPass})
	e.expect(e.do("POST", "/v1/sessions", string(b)), 401, "UNAUTHENTICATED", "INVALID_CREDENTIALS")
}

func TestSignInBoundary(t *testing.T) {
	e := newEnv(t)
	e.expect(e.do("POST", "/v1/admin/sessions", `{"email":"a@b.co","password":"12345678","role":"admin"}`), 400, "MALFORMED_REQUEST", "UNKNOWN_FIELD")
	e.expect(e.send("POST", "/v1/admin/sessions", `{"email":"a@b.co","password":"12345678"}`, "text/plain"), 400, "MALFORMED_REQUEST", "")
	e.expect(e.do("POST", "/v1/admin/sessions", `{"email":"  ","password":""}`), 422, "VALIDATION_FAILED", "REQUIRED")
	e.expect(e.do("POST", "/v1/admin/sessions", `nope`), 400, "MALFORMED_REQUEST", "")
}

func TestTheEleventhAttemptIsRefusedEvenWithTheRightPassword(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < 10; i++ {
		e.expect(e.signIn(adminEmail, "not-the-password-1"), 401, "UNAUTHENTICATED", "INVALID_CREDENTIALS")
	}
	r := e.signIn(adminEmail, adminPass)
	e.expect(r, 429, "RATE_LIMITED", "")
	if r.Header().Get("Retry-After") == "" || r.cookie(CookieName) != nil {
		t.Fatalf("headers %v", r.Header())
	}
	// The organizer door draws on the same allowance.
	b, _ := json.Marshal(map[string]string{"email": adminEmail, "password": "x-not-the-one"})
	e.expect(e.do("POST", "/v1/sessions", string(b)), 429, "RATE_LIMITED", "")
}

func TestSessionLifecycleAndSeparateCookies(t *testing.T) {
	e := newEnv(t)
	current := func(cs ...*http.Cookie) map[string]any {
		r := e.do("GET", "/v1/admin/sessions/current", "", cs...)
		e.expect(r, 200, "", "")
		var out map[string]any
		if err := json.Unmarshal(r.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	if current()["account"] != nil {
		t.Fatal("somebody is signed in")
	}
	admin := e.adminCookie()
	if current(admin)["account"] == nil {
		t.Fatal("the admin is not signed in")
	}
	// An organizer's cookie alone is nobody at this door, and the admin's is
	// nobody at the organizer's.
	org := e.organizerCookie()
	if current(org)["account"] != nil {
		t.Fatal("an organizer read as an admin")
	}
	if r := e.do("GET", "/v1/sessions/current", "", &http.Cookie{Name: auth.CookieName, Value: admin.Value}); strings.Contains(r.Body.String(), adminEmail) {
		t.Fatalf("the admin's token opened the organizer door: %s", r.Body)
	}
	// Signing in again with the old cookie replaces its session.
	r := e.do("POST", "/v1/admin/sessions", fmt.Sprintf(`{"email":%q,"password":%q}`, adminEmail, adminPass), admin)
	e.expect(r, 200, "", "")
	fresh := r.cookie(CookieName)
	if fresh.Value == admin.Value {
		t.Fatal("a session was reused")
	}
	e.expect(e.do("GET", "/v1/admin/overview", "", admin), 401, "UNAUTHENTICATED", "")
	e.expect(e.do("GET", "/v1/admin/overview", "", fresh), 200, "", "")
	// Sign-out is 204, idempotent, and ends only this session.
	del := e.do("DELETE", "/v1/admin/sessions/current", "", fresh)
	e.expect(del, 204, "", "")
	if c := del.cookie(CookieName); c == nil || c.MaxAge >= 0 {
		t.Fatalf("cookie not expired: %+v", c)
	}
	e.expect(e.do("GET", "/v1/admin/overview", "", fresh), 401, "UNAUTHENTICATED", "")
	e.expect(e.do("DELETE", "/v1/admin/sessions/current", "", fresh), 204, "", "")
	e.expect(e.do("DELETE", "/v1/admin/sessions/current", ""), 204, "", "")
	if e.do("GET", "/v1/accounts/me", "", org).Code != 200 {
		t.Fatal("the organizer was signed out by the admin's sign-out")
	}
}

func TestAnIdleAdminSessionIsOverAndPurgedAtSignIn(t *testing.T) {
	e := newEnv(t)
	c := e.adminCookie()
	e.exec(`UPDATE sessions SET last_used_at = $1`, time.Now().Add(-31*24*time.Hour))
	r := e.do("GET", "/v1/admin/sessions/current", "", c)
	if !strings.Contains(r.Body.String(), `"account":null`) || r.cookie(CookieName) == nil || r.cookie(CookieName).MaxAge >= 0 {
		t.Fatalf("an idle session read as alive: %s", r.Body)
	}
	e.exec(`INSERT INTO sessions (account_id, kind, token_hash, last_used_at)
		SELECT id, 'admin', sha256('old'::bytea), $1 FROM accounts WHERE role = 'admin'`, time.Now().Add(-40*24*time.Hour))
	e.adminCookie()
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM sessions WHERE kind = 'admin'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("admin sessions after sign-in: %d %v", n, err)
	}
}

func TestOverviewGuard(t *testing.T) {
	e := newEnv(t)
	none := e.do("GET", "/v1/admin/overview", "")
	e.expect(none, 401, "UNAUTHENTICATED", "")
	e.expect(e.do("GET", "/v1/admin/overview?from=2026-12-01", ""), 401, "UNAUTHENTICATED", "")
	org := e.organizerCookie()
	forbidden := e.do("GET", "/v1/admin/overview", "", org)
	e.expect(forbidden, 403, "PERMISSION_DENIED", "")
	for _, r := range []reply{none, forbidden} {
		if strings.Contains(r.Body.String(), "meetups") {
			t.Fatalf("a refusal carries figures: %s", r.Body)
		}
	}
	admin := e.adminCookie()
	e.expect(e.do("GET", "/v1/admin/overview?from=2026-12-01", "", admin), 422, "VALIDATION_FAILED", "UNKNOWN_PARAMETER")
	// A browser holding both cookies is judged as admin.
	e.expect(e.do("GET", "/v1/admin/overview", "", org, admin), 200, "", "")
}

func TestOverviewOfNothingIsZerosAndEmptyLists(t *testing.T) {
	e := newEnv(t)
	r := e.do("GET", "/v1/admin/overview", "", e.adminCookie())
	e.expect(r, 200, "", "")
	for _, want := range []string{
		`"meetups":{"total":0,"in_progress":0}`, `"organizers":0`, `"cups":{"total":0,"orders":0}`,
		`"bills_fully_paid":{"count":0,"of_settled":0}`, `"meetups_by_month":[]`, `"cups_by_kind":[]`,
		`"meetups_by_venue":[]`, `"answers_collected":0`, `"rsvp":{"going":0,"not_going":0,"pending":0}`,
		`"outstanding_vnd":0`, `"meetups_per_week":[]`,
		`"meetups_by_status":[{"status":"polling","count":0},{"status":"scheduled","count":0},{"status":"orders-locked","count":0},{"status":"settled","count":0}]`,
	} {
		if !strings.Contains(r.Body.String(), want) {
			t.Fatalf("missing %s in %s", want, r.Body)
		}
	}
}

func TestTheDatabaseGoneIs503(t *testing.T) {
	e := newEnv(t)
	c := e.adminCookie()
	e.pool.Close()
	r := e.do("GET", "/v1/admin/overview", "", c)
	e.expect(r, 503, "UNAVAILABLE", "")
	if strings.Contains(r.Body.String(), `"meetups"`) {
		t.Fatalf("figures in a failure: %s", r.Body)
	}
}

// meetup inserts a polling meetup with its proposed slots, then locks it when
// final is set (the deferred slot key needs the slot row first).
func (e *env) meetup(id, account, status, payer, venue, final string, slots ...string) {
	e.t.Helper()
	var acc any
	if account != "" {
		acc = account
	}
	e.exec(`INSERT INTO meetups (id, code, account_id, title, payer, position) VALUES ($1, $1, $2, $1, $3, 1)`, id, acc, payer)
	for i, s := range slots {
		e.exec(`INSERT INTO meetup_slots (meetup_id, starts_at, position) VALUES ($1, $2, $3)`, id, s, i+1)
	}
	if final != "" {
		e.exec(`UPDATE meetups SET status = $2, final_slot = $3, venue_id = $4 WHERE id = $1`, id, status, final, venue)
	}
}

func (e *env) person(meetup, name string, paid bool, share int) string {
	e.t.Helper()
	var id string
	err := e.pool.QueryRow(context.Background(), `
		INSERT INTO meetup_people (meetup_id, name, position, has_paid, share_amount)
		VALUES ($1, $2, (SELECT count(*) + 1 FROM meetup_people WHERE meetup_id = $1), $3, $4) RETURNING id::text`,
		meetup, name, paid, share).Scan(&id)
	if err != nil {
		e.t.Fatal(err)
	}
	return id
}

func TestOverviewFigures(t *testing.T) {
	e := newEnv(t)
	var orgID string
	if err := e.pool.QueryRow(context.Background(), `SELECT id::text FROM accounts WHERE role = 'organizer'`).Scan(&orgID); err != nil {
		t.Fatal(err)
	}
	e.exec(`INSERT INTO venues (id, name, position) VALUES ('hem-24', 'Hem 24', 1)`)
	e.exec(`INSERT INTO menu_items (id, venue_id, name, kind, position) VALUES ('i-coffee', 'hem-24', 'Black', 'coffee', 1), ('i-tea', 'hem-24', 'Oolong', 'tea', 2)`)

	// m1: settled on 31 Dec 23:30 (+07), everybody ticked. m2: settled by hand
	// on a Sunday evening with an unticked share. m3: still polling, its first
	// slot half past midnight on Monday 28 Dec.
	e.meetup("m1", orgID, "settled", "Lan", "hem-24", "2026-12-31T23:30:00+07:00", "2026-12-31T23:30:00+07:00")
	e.meetup("m2", orgID, "settled", "Lan", "hem-24", "2026-12-27T20:00:00+07:00", "2026-12-27T20:00:00+07:00")
	e.meetup("m3", "", "polling", "Lan", "", "", "2026-12-28T00:30:00+07:00", "2027-01-05T10:00:00+07:00")
	e.exec(`UPDATE meetups SET bill_total = 100000 WHERE id IN ('m1', 'm2', 'm3')`)
	payer := e.person("m1", "Lan", false, 60000) // the payer's own share is never owed
	minh := e.person("m1", "Minh", true, 40000)
	hoa2 := e.person("m2", "Hoa", false, 40000)
	hoa3 := e.person("m3", "Hoa", false, 55000)
	e.person("m3", "Lan", false, 30000) // the payer again

	for _, o := range []struct {
		id, meetup, person, item string
		qty                      int
	}{{"o1", "m1", payer, "i-coffee", 3}, {"o2", "m1", minh, "i-coffee", 1}, {"o3", "m1", minh, "i-tea", 2}} {
		e.exec(`INSERT INTO orders (id, meetup_id, person_id, menu_item_id, qty, price, position) VALUES ($1, $2, $3, $4, $5, 30000, 1)`,
			o.id, o.meetup, o.person, o.item, o.qty)
	}
	for i, r := range []struct{ meetup, person, rsvp string }{{"m1", payer, "going"}, {"m2", hoa2, "not-going"}, {"m3", hoa3, "pending"}} {
		e.exec(`INSERT INTO responses (id, meetup_id, person_id, rsvp, position) VALUES ($1, $2, $3, $4, $5)`,
			fmt.Sprintf("r%d", i), r.meetup, r.person, r.rsvp, i+1)
	}

	r := e.do("GET", "/v1/admin/overview", "", e.adminCookie())
	e.expect(r, 200, "", "")
	var got Overview
	if err := json.Unmarshal(r.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := Overview{
		Meetups:          meetupCounts{Total: 3, InProgress: 1},
		Organizers:       1,
		Cups:             cupCounts{Total: 6, Orders: 3},
		BillsFullyPaid:   paidCounts{Count: 1, OfSettled: 2},
		MeetupsByMonth:   []monthCount{{"2026-12", 3}},
		CupsByKind:       []kindCount{{"coffee", 4}, {"tea", 2}},
		MeetupsByVenue:   []venueCount{{"hem-24", "Hem 24", 2}},
		MeetupsByStatus:  []statusCount{{"polling", 1}, {"scheduled", 0}, {"orders-locked", 0}, {"settled", 2}},
		AnswersCollected: 3,
		RSVP:             rsvpCounts{Going: 1, NotGoing: 1, Pending: 1},
		OutstandingVND:   95000,
		MeetupsPerWeek:   []weekCount{{"2026-12-21", 1}, {"2026-12-28", 2}},
	}
	if fmt.Sprintf("%+v", got) != fmt.Sprintf("%+v", want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
	for _, private := range []string{"Lan", "Minh", "Hoa", orgEmail, adminEmail, "$2a$"} {
		if strings.Contains(r.Body.String(), private) {
			t.Fatalf("the overview carries %q: %s", private, r.Body)
		}
	}
}

func TestOverviewIsNotCappedAtAPage(t *testing.T) {
	e := newEnv(t)
	e.exec(`INSERT INTO meetups (id, code, title, position)
		SELECT 'm' || g, 'c' || g, 'Meetup ' || g, g FROM generate_series(1, 250) g`)
	var got Overview
	r := e.do("GET", "/v1/admin/overview", "", e.adminCookie())
	e.expect(r, 200, "", "")
	if err := json.Unmarshal(r.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Meetups.Total != 250 || got.Meetups.InProgress != 250 || got.Organizers != 0 || len(got.MeetupsByMonth) != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestSeed(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	hashOf := func(email string) string {
		var h string
		if err := e.pool.QueryRow(ctx, `SELECT password_hash FROM accounts WHERE email = $1`, email).Scan(&h); err != nil {
			t.Fatal(err)
		}
		return h
	}
	count := func(query string, args ...any) int {
		var n int
		if err := e.pool.QueryRow(ctx, query, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Either variable empty skips everything, removal included.
	t.Setenv("ADMIN_EMAIL", "")
	t.Setenv("ADMIN_PASSWORD", "seeded-password")
	if err := Seed(ctx, e.pool); err != nil || count(`SELECT count(*) FROM accounts WHERE role = 'admin'`) != 1 {
		t.Fatalf("an empty email changed the admins: %v", err)
	}

	// A new pair is made, and the stale admin goes with its sessions.
	e.adminCookie()
	t.Setenv("ADMIN_EMAIL", " Owner@Example.com ")
	if err := Seed(ctx, e.pool); err != nil {
		t.Fatal(err)
	}
	if count(`SELECT count(*) FROM accounts WHERE role = 'admin'`) != 1 || count(`SELECT count(*) FROM accounts WHERE email = $1`, adminEmail) != 0 ||
		count(`SELECT count(*) FROM sessions WHERE kind = 'admin'`) != 0 {
		t.Fatal("the stale admin is still there")
	}
	first := hashOf("owner@example.com")
	if !password.Check(first, "seeded-password") {
		t.Fatal("the password is not the variable")
	}

	// Unchanged: nothing is rewritten. Changed: the password follows.
	if err := Seed(ctx, e.pool); err != nil || hashOf("owner@example.com") != first {
		t.Fatalf("a seed with nothing new rewrote the hash: %v", err)
	}
	t.Setenv("ADMIN_PASSWORD", "another-password")
	if err := Seed(ctx, e.pool); err != nil || !password.Check(hashOf("owner@example.com"), "another-password") {
		t.Fatalf("the rotated password did not take: %v", err)
	}

	// An organizer's address is never turned into an admin, and an invalid
	// pair is skipped without touching the real admin.
	t.Setenv("ADMIN_EMAIL", orgEmail)
	if err := Seed(ctx, e.pool); err != nil || count(`SELECT count(*) FROM accounts WHERE role = 'admin'`) != 1 ||
		count(`SELECT count(*) FROM accounts WHERE email = $1 AND role = 'organizer'`, orgEmail) != 1 {
		t.Fatalf("a seed changed an organizer: %v", err)
	}
	t.Setenv("ADMIN_EMAIL", "not-an-address")
	if err := Seed(ctx, e.pool); err != nil || count(`SELECT count(*) FROM accounts WHERE email = 'owner@example.com'`) != 1 {
		t.Fatalf("an invalid pair removed the admin: %v", err)
	}
}
