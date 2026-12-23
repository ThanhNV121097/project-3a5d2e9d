package auth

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
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/db"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/password"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/ratelimit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/migrations"
)

type env struct {
	t        *testing.T
	pool     *pgxpool.Pool
	handler  http.Handler
	failures *ratelimit.Failures
}

// newEnv applies the real migrations in a schema of its own and mounts the
// routes on it. It skips when there is no TEST_DATABASE_URL.
func newEnv(t *testing.T, signUps int) *env {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("auth_%d", time.Now().UnixNano())
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE") })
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
	mux := http.NewServeMux()
	failures := ratelimit.NewFailures(10, 15*time.Minute)
	Register(mux, Deps{Pool: pool, SignUps: ratelimit.New(signUps, time.Hour), Failures: failures})
	return &env{t: t, pool: pool, handler: apikit.RequestID(apikit.PathGuard(mux)), failures: failures}
}

type reply struct {
	*httptest.ResponseRecorder
}

func (e *env) do(method, path, body string, cookies ...*http.Cookie) reply {
	e.t.Helper()
	return e.send(method, path, body, "application/json", cookies...)
}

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

func (r reply) cookie() *http.Cookie {
	for _, c := range (&http.Response{Header: r.Header()}).Cookies() {
		if c.Name == CookieName {
			return c
		}
	}
	return nil
}

// errorOf decodes the error envelope: its code and its first detail.
func (r reply) errorOf() (code, detailField, detailCode string) {
	var env struct {
		Error struct {
			Code      string `json:"code"`
			RequestID string `json:"request_id"`
			Details   []struct {
				Field string `json:"field"`
				Code  string `json:"code"`
			} `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &env); err != nil {
		return "unreadable: " + r.Body.String(), "", ""
	}
	if len(env.Error.Details) > 0 {
		return env.Error.Code, env.Error.Details[0].Field, env.Error.Details[0].Code
	}
	return env.Error.Code, "", ""
}

func (e *env) expect(r reply, status int, code, field, detailCode string) {
	e.t.Helper()
	if r.Code != status {
		e.t.Fatalf("status %d, want %d: %s", r.Code, status, r.Body)
	}
	if code == "" {
		return
	}
	gotCode, gotField, gotDetail := r.errorOf()
	if gotCode != code || gotField != field || gotDetail != detailCode {
		e.t.Fatalf("error %s/%s/%s, want %s/%s/%s: %s", gotCode, gotField, gotDetail, code, field, detailCode, r.Body)
	}
}

func (e *env) signUp(email, name, pass string) reply {
	e.t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "name": name, "password": pass})
	return e.do("POST", "/v1/accounts", string(body))
}

// insert adds an account straight to the table, with a hash made once.
func (e *env) insert(email, name, role, hash string) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(),
		`INSERT INTO accounts (email, name, password_hash, role) VALUES ($1, $2, $3, $4)`, email, name, hash, role); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) count(query string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

func TestSignUp(t *testing.T) {
	e := newEnv(t, 1000)

	r := e.signUp("  Lan.Tran@Example.com ", "", "correct-horse")
	e.expect(r, 201, "", "", "")
	if ct := r.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("content type %q", ct)
	}
	if r.Header().Get("Cache-Control") != "no-store" || r.Header().Get(apikit.RequestIDHeader) == "" {
		t.Errorf("headers %v", r.Header())
	}
	c := r.cookie()
	if c == nil || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.MaxAge != 30*24*3600 || c.Path != "/" {
		t.Fatalf("cookie %+v", c)
	}
	var body struct{ Account accountView }
	if err := json.Unmarshal(r.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Account != (accountView{Email: "lan.tran@example.com", Name: "Lan Tran", Role: "organizer"}) {
		t.Errorf("account %+v", body.Account)
	}
	if strings.Contains(r.Body.String(), "correct-horse") || strings.Contains(r.Body.String(), "$2") {
		t.Errorf("the answer carries the password or its hash: %s", r.Body)
	}

	var stored, role string
	if err := e.pool.QueryRow(context.Background(), `SELECT password_hash, role FROM accounts`).Scan(&stored, &role); err != nil {
		t.Fatal(err)
	}
	if stored == "correct-horse" || !strings.HasPrefix(stored, "$2") || !password.Check(stored, "correct-horse") || role != "organizer" {
		t.Errorf("stored %q role %q", stored, role)
	}
	if n := e.count(`SELECT count(*) FROM sessions WHERE kind = 'organizer'`); n != 1 {
		t.Errorf("%d sessions", n)
	}
	if s := e.count(`SELECT count(*) FROM sessions WHERE token_hash = $1`, []byte(c.Value)); s != 0 {
		t.Error("the cookie value itself is stored")
	}

	r = e.signUp("LAN.TRAN@example.com ", "Other", "another-password")
	e.expect(r, 409, "CONFLICT", "email", "EMAIL_TAKEN")
	if n := e.count(`SELECT count(*) FROM accounts`); n != 1 {
		t.Errorf("%d accounts after a duplicate", n)
	}

	local := strings.Repeat("a", 120-len("@example.com"))
	e.expect(e.signUp(local+"@example.com", "Boundary", strings.Repeat("p", 60)), 201, "", "", "")
	e.expect(e.signUp("a"+local+"@example.com", "", "12345678"), 422, "VALIDATION_FAILED", "email", "TOO_LONG")
	e.expect(e.signUp("min@example.com", "", "1234567"), 422, "VALIDATION_FAILED", "password", "TOO_SHORT")
	e.expect(e.signUp("min@example.com", "", strings.Repeat("p", 61)), 422, "VALIDATION_FAILED", "password", "TOO_LONG")
	e.expect(e.signUp("min@example.com", "", strings.Repeat("ệ", 30)), 422, "VALIDATION_FAILED", "password", "TOO_LONG")
	e.expect(e.signUp("min@example.com", strings.Repeat("n", 61), "12345678"), 422, "VALIDATION_FAILED", "name", "TOO_LONG")
	e.expect(e.signUp("not-an-email", "", "12345678"), 422, "VALIDATION_FAILED", "email", "INVALID_FORMAT")
	e.expect(e.signUp("", "", "12345678"), 422, "VALIDATION_FAILED", "email", "REQUIRED")
	if n := e.count(`SELECT count(*) FROM accounts`); n != 2 {
		t.Errorf("%d accounts after the refusals, want 2", n)
	}

	e.expect(e.do("POST", "/v1/accounts", `{"email":"x@example.com","password":"12345678","role":"admin"}`), 400, "MALFORMED_REQUEST", "role", "UNKNOWN_FIELD")
	e.expect(e.do("POST", "/v1/accounts", `{"email":5}`), 400, "MALFORMED_REQUEST", "email", "INVALID_TYPE")
	e.expect(e.send("POST", "/v1/accounts", `email=x`, "application/x-www-form-urlencoded"), 400, "MALFORMED_REQUEST", "", "")
	e.expect(e.send("POST", "/v1/accounts", `{}`, ""), 400, "MALFORMED_REQUEST", "", "")
}

func TestSignUpIsLimitedPerAddressAndRefusalsAreNotCounted(t *testing.T) {
	e := newEnv(t, 2)
	for i := 0; i < 3; i++ {
		e.expect(e.signUp("bad", "", "12345678"), 422, "", "", "") // a refused request spends nothing
	}
	e.expect(e.signUp("one@example.com", "", "12345678"), 201, "", "", "")
	e.expect(e.signUp("two@example.com", "", "12345678"), 201, "", "", "")
	r := e.signUp("three@example.com", "", "12345678")
	e.expect(r, 429, "RATE_LIMITED", "", "")
	if r.Header().Get("Retry-After") == "" {
		t.Error("no Retry-After")
	}
	if n := e.count(`SELECT count(*) FROM accounts`); n != 2 {
		t.Errorf("%d accounts", n)
	}
}

func TestSignIn(t *testing.T) {
	e := newEnv(t, 1000)
	hash, err := password.Hash("right-password")
	if err != nil {
		t.Fatal(err)
	}
	e.insert("lan@example.com", "Lan", "organizer", hash)
	e.insert("boss@example.com", "Boss", "admin", hash)

	r := e.do("POST", "/v1/sessions", `{"email":" LAN@example.com","password":"right-password"}`)
	e.expect(r, 200, "", "", "")
	if c := r.cookie(); c == nil || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie %+v", c)
	}
	if !strings.Contains(r.Body.String(), `"name":"Lan"`) || !strings.Contains(r.Body.String(), `"role":"organizer"`) {
		t.Errorf("body %s", r.Body)
	}

	wrong := e.do("POST", "/v1/sessions", `{"email":"lan@example.com","password":"wrong-password"}`)
	unknown := e.do("POST", "/v1/sessions", `{"email":"nobody@example.com","password":"wrong-password"}`)
	admin := e.do("POST", "/v1/sessions", `{"email":"boss@example.com","password":"right-password"}`)
	malformed := e.do("POST", "/v1/sessions", `{"email":"not an email","password":"right-password"}`)
	for name, got := range map[string]reply{"wrong": wrong, "unknown": unknown, "admin": admin, "malformed": malformed} {
		e.expect(got, 401, "UNAUTHENTICATED", "", "INVALID_CREDENTIALS")
		if got.cookie() != nil {
			t.Errorf("%s: a refused sign-in set a session", name)
		}
		var a, b struct{ Error struct{ Message string } }
		_ = json.Unmarshal(got.Body.Bytes(), &a)
		_ = json.Unmarshal(wrong.Body.Bytes(), &b)
		if a.Error.Message != b.Error.Message || a.Error.Message != "Email or password is not right." {
			t.Errorf("%s: message %q differs from the wrong-password one", name, a.Error.Message)
		}
	}

	e.expect(e.do("POST", "/v1/sessions", `{"email":"","password":""}`), 422, "VALIDATION_FAILED", "email", "REQUIRED")
	e.expect(e.do("POST", "/v1/sessions", `{"email":"lan@example.com","password":"x","name":"Somebody else"}`), 400, "MALFORMED_REQUEST", "name", "UNKNOWN_FIELD")
}

func TestSignInIsBlockedAfterTenFailuresEvenWithTheRightPassword(t *testing.T) {
	e := newEnv(t, 1000)
	hash, err := password.Hash("right-password")
	if err != nil {
		t.Fatal(err)
	}
	e.insert("lan@example.com", "Lan", "organizer", hash)
	e.expect(e.do("POST", "/v1/sessions", `{"email":"lan@example.com","password":"wrong-password"}`), 401, "", "", "")
	for i := 0; i < 9; i++ { // the other failures, without paying for nine hashes
		e.failures.Begin("lan@example.com")
	}
	r := e.do("POST", "/v1/sessions", `{"email":"lan@example.com","password":"right-password"}`)
	e.expect(r, 429, "RATE_LIMITED", "", "")
	if r.Header().Get("Retry-After") == "" || r.cookie() != nil {
		t.Errorf("retry-after %q cookie %v", r.Header().Get("Retry-After"), r.cookie())
	}
	// Another email is not affected.
	e.insert("minh@example.com", "Minh", "organizer", hash)
	e.expect(e.do("POST", "/v1/sessions", `{"email":"minh@example.com","password":"right-password"}`), 200, "", "", "")
}

func TestSignInSuccessesDoNotCount(t *testing.T) {
	e := newEnv(t, 1000)
	hash, err := password.Hash("right-password")
	if err != nil {
		t.Fatal(err)
	}
	e.insert("lan@example.com", "Lan", "organizer", hash)
	for i := 0; i < 9; i++ {
		e.failures.Begin("lan@example.com")
	}
	e.expect(e.do("POST", "/v1/sessions", `{"email":"lan@example.com","password":"right-password"}`), 200, "", "", "")
	// The success took its own attempt back: this one is the 10th, not refused.
	e.expect(e.do("POST", "/v1/sessions", `{"email":"lan@example.com","password":"wrong-password"}`), 401, "", "", "")
	e.expect(e.do("POST", "/v1/sessions", `{"email":"lan@example.com","password":"wrong-password"}`), 429, "", "", "")
}

func TestSessionLifecycle(t *testing.T) {
	e := newEnv(t, 1000)
	r := e.signUp("lan@example.com", "Lan", "12345678")
	e.expect(r, 201, "", "", "")
	cookie := r.cookie()

	got := e.do("GET", "/v1/sessions/current", "", cookie)
	e.expect(got, 200, "", "", "")
	if !strings.Contains(got.Body.String(), `"email":"lan@example.com"`) {
		t.Errorf("current: %s", got.Body)
	}

	none := e.do("GET", "/v1/sessions/current", "")
	e.expect(none, 200, "", "", "")
	if strings.TrimSpace(none.Body.String()) != `{"account":null}` {
		t.Errorf("a visitor reads %s", none.Body)
	}
	garbage := e.do("GET", "/v1/sessions/current", "", &http.Cookie{Name: CookieName, Value: "not-a-token"})
	if c := garbage.cookie(); garbage.Code != 200 || c == nil || c.MaxAge >= 0 {
		t.Errorf("a forged cookie must read null and be expired: %d %+v", garbage.Code, c)
	}

	// Only an admin cookie is no organizer session.
	e.expect(e.do("GET", "/v1/accounts/me", "", &http.Cookie{Name: "chot_admin_session", Value: cookie.Value}), 401, "UNAUTHENTICATED", "", "")

	// Idle for two minutes: the session slides and the cookie is sent again.
	if _, err := e.pool.Exec(context.Background(), `UPDATE sessions SET last_used_at = $1`, time.Now().Add(-2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	slid := e.do("GET", "/v1/sessions/current", "", cookie)
	if c := slid.cookie(); c == nil || c.Value != cookie.Value || c.MaxAge != 30*24*3600 {
		t.Errorf("the cookie was not re-sent: %+v", c)
	}
	if n := e.count(`SELECT count(*) FROM sessions WHERE last_used_at > $1`, time.Now().Add(-time.Minute)); n != 1 {
		t.Error("last_used_at was not bumped")
	}

	// Unused for 31 days: refused.
	if _, err := e.pool.Exec(context.Background(), `UPDATE sessions SET last_used_at = $1`, time.Now().Add(-31*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	old := e.do("GET", "/v1/accounts/me", "", cookie)
	e.expect(old, 401, "UNAUTHENTICATED", "", "")
	if c := old.cookie(); c == nil || c.MaxAge >= 0 {
		t.Errorf("a lapsed session's cookie must be expired: %+v", c)
	}

	// Sign-out: 204 with or without a session, and the cookie is dead after.
	in := e.do("POST", "/v1/sessions", `{"email":"lan@example.com","password":"12345678"}`)
	e.expect(in, 200, "", "", "")
	fresh := in.cookie()
	e.expect(e.do("GET", "/v1/accounts/me", "", fresh), 200, "", "", "")
	out := e.do("DELETE", "/v1/sessions/current", "", fresh)
	if out.Code != 204 || out.Body.Len() != 0 {
		t.Errorf("sign-out: %d %q", out.Code, out.Body)
	}
	if c := out.cookie(); c == nil || c.MaxAge >= 0 {
		t.Errorf("sign-out must expire the cookie: %+v", c)
	}
	e.expect(e.do("GET", "/v1/accounts/me", "", fresh), 401, "UNAUTHENTICATED", "", "")
	e.expect(e.send("DELETE", "/v1/sessions/current", "", ""), 204, "", "", "")

	// A second sign-in from a browser that holds a session revokes that one.
	first := e.do("POST", "/v1/sessions", `{"email":"lan@example.com","password":"12345678"}`).cookie()
	second := e.do("POST", "/v1/sessions", `{"email":"lan@example.com","password":"12345678"}`, first).cookie()
	e.expect(e.do("GET", "/v1/accounts/me", "", first), 401, "UNAUTHENTICATED", "", "")
	e.expect(e.do("GET", "/v1/accounts/me", "", second), 200, "", "", "")
}

func TestAccountPage(t *testing.T) {
	e := newEnv(t, 1000)
	a := e.signUp("lan@example.com", "Lan", "12345678").cookie()
	b := e.signUp("minh@example.com", "Minh", "12345678").cookie()

	e.expect(e.do("GET", "/v1/accounts/me", ""), 401, "UNAUTHENTICATED", "", "")
	e.expect(e.do("PATCH", "/v1/accounts/me", `{"reminder_channel":"zalo"}`), 401, "UNAUTHENTICATED", "", "")

	var p AccountProfile
	read := func(c *http.Cookie) AccountProfile {
		r := e.do("GET", "/v1/accounts/me", "", c)
		e.expect(r, 200, "", "", "")
		p = AccountProfile{}
		if err := json.Unmarshal(r.Body.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	want := AccountProfile{Email: "lan@example.com", Name: "Lan", Role: "organizer", ReminderChannel: "email", RemindDayBefore: true, RemindHourBefore: true}
	if got := read(a); got != want {
		t.Fatalf("defaults %+v", got)
	}

	saved := e.do("PATCH", "/v1/accounts/me", `{"bank_code":"VCB","bank_account_number":"0123456789","bank_account_holder":" NGUYEN VAN A "}`, a)
	e.expect(saved, 200, "", "", "")
	want.BankCode, want.BankAccountNumber, want.BankAccountHolder = "VCB", "0123456789", "NGUYEN VAN A"
	if got := read(a); got != want {
		t.Fatalf("after the bank save %+v", got)
	}

	// The reminders panel sends only its own fields and leaves the bank alone.
	e.expect(e.do("PATCH", "/v1/accounts/me", `{"reminder_channel":"zalo","remind_day_before":true,"remind_hour_before":false}`, a), 200, "", "", "")
	want.ReminderChannel, want.RemindHourBefore = "zalo", false
	if got := read(a); got != want {
		t.Fatalf("after the reminders save %+v", got)
	}

	// Organizer B sees only B's own.
	if got := read(b); got.Email != "minh@example.com" || got.BankCode != "" || got.ReminderChannel != "email" || !got.RemindHourBefore {
		t.Fatalf("B reads %+v", got)
	}

	bad := []struct{ body, field, code string }{
		{`{"bank_account_number":"` + strings.Repeat("1", 21) + `"}`, "bank_account_number", "TOO_LONG"},
		{`{"bank_account_number":"12ab34"}`, "bank_account_number", "INVALID_FORMAT"},
		{`{"bank_account_holder":"` + strings.Repeat("h", 61) + `"}`, "bank_account_holder", "TOO_LONG"},
		{`{"bank_code":"XYZ"}`, "bank_code", "NOT_ALLOWED"},
		{`{"reminder_channel":"sms"}`, "reminder_channel", "NOT_ALLOWED"},
		{`{"bank_code":""}`, "bank_account_number", "REQUIRED"},    // clearing only the bank leaves a number alone
		{`{}`, "body", "REQUIRED"},
		{`{"bank_code":null}`, "body", "REQUIRED"},
	}
	for _, c := range bad {
		e.expect(e.do("PATCH", "/v1/accounts/me", c.body, a), 422, "VALIDATION_FAILED", c.field, c.code)
	}
	if got := read(a); got != want {
		t.Fatalf("a refused save changed something: %+v", got)
	}
	e.expect(e.do("PATCH", "/v1/accounts/me", `{"bank_code":"MB"}`, b), 422, "VALIDATION_FAILED", "bank_account_number", "REQUIRED")

	e.expect(e.do("PATCH", "/v1/accounts/me", `{"name":"New"}`, a), 400, "MALFORMED_REQUEST", "name", "UNKNOWN_FIELD")
	e.expect(e.do("PATCH", "/v1/accounts/me", `{"email":"x@example.com"}`, a), 400, "MALFORMED_REQUEST", "email", "UNKNOWN_FIELD")
	e.expect(e.do("PATCH", "/v1/accounts/me", `{"remind_day_before":"yes"}`, a), 400, "MALFORMED_REQUEST", "remind_day_before", "INVALID_TYPE")

	// Clearing the whole bank at once is allowed.
	e.expect(e.do("PATCH", "/v1/accounts/me", `{"bank_code":"","bank_account_number":"","bank_account_holder":""}`, a), 200, "", "", "")
	if got := read(a); got.BankCode != "" || got.BankAccountNumber != "" || got.BankAccountHolder != "" {
		t.Fatalf("not cleared: %+v", got)
	}
}

func TestBanksRoute(t *testing.T) {
	e := newEnv(t, 1000)
	r := e.do("GET", "/v1/banks", "")
	e.expect(r, 200, "", "", "")
	var body struct{ Items []Bank }
	if err := json.Unmarshal(r.Body.Bytes(), &body); err != nil || len(body.Items) != 10 || body.Items[0].Code != "VCB" {
		t.Fatalf("banks: %v %s", err, r.Body)
	}
}

func TestSessionsAccountSeamAndPurge(t *testing.T) {
	e := newEnv(t, 1000)
	cookie := e.signUp("lan@example.com", "Lan", "12345678").cookie()
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(cookie)
	id, ok, err := Sessions{Pool: e.pool}.Account(req)
	if err != nil || !ok || id == "" {
		t.Fatalf("Account: %q %v %v", id, ok, err)
	}
	if _, ok, _ := (Sessions{Pool: e.pool}).Account(httptest.NewRequest("GET", "/", nil)); ok {
		t.Fatal("a request with no cookie is signed in")
	}
}

// A store failure that is not a refused connection is INTERNAL; a closed pool
// is the one UNAVAILABLE.
func TestStoreErrors(t *testing.T) {
	e := newEnv(t, 1000)
	cookie := e.signUp("lan@example.com", "Lan", "12345678").cookie()
	if _, err := e.pool.Exec(context.Background(), `ALTER TABLE accounts RENAME TO accounts_gone`); err != nil {
		t.Fatal(err)
	}
	e.expect(e.do("POST", "/v1/sessions", `{"email":"lan@example.com","password":"12345678"}`), 500, "INTERNAL", "", "")

	e.pool.Close()
	e.expect(e.do("GET", "/v1/accounts/me", "", cookie), 503, "UNAVAILABLE", "", "")
	e.expect(e.do("POST", "/v1/sessions", `{"email":"other@example.com","password":"12345678"}`), 503, "UNAVAILABLE", "", "")
}

func TestSeed(t *testing.T) {
	e := newEnv(t, 1000)
	ctx := context.Background()
	t.Setenv("ORGANIZER_EMAIL", "Starter.Organizer@example.com")
	t.Setenv("ORGANIZER_PASSWORD", "first-password")
	if err := Seed(ctx, e.pool); err != nil {
		t.Fatal(err)
	}
	e.expect(e.do("POST", "/v1/sessions", `{"email":"starter.organizer@example.com","password":"first-password"}`), 200, "", "", "")
	var name string
	if err := e.pool.QueryRow(ctx, `SELECT name FROM accounts`).Scan(&name); err != nil || name != "Starter Organizer" {
		t.Fatalf("name %q %v", name, err)
	}

	t.Setenv("ORGANIZER_PASSWORD", "second-password")
	if err := Seed(ctx, e.pool); err != nil {
		t.Fatal(err)
	}
	e.expect(e.do("POST", "/v1/sessions", `{"email":"starter.organizer@example.com","password":"second-password"}`), 200, "", "", "")

	// An admin's row is left alone, and an empty pair is skipped.
	if _, err := e.pool.Exec(ctx, `DELETE FROM sessions`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `UPDATE accounts SET role = 'admin'`); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ORGANIZER_PASSWORD", "third-password")
	if err := Seed(ctx, e.pool); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := e.pool.QueryRow(ctx, `SELECT password_hash FROM accounts`).Scan(&hash); err != nil || !password.Check(hash, "second-password") {
		t.Fatalf("the admin's password was changed by a seed: %v", err)
	}
	t.Setenv("ORGANIZER_EMAIL", "")
	if err := Seed(ctx, e.pool); err != nil {
		t.Fatal(err)
	}
}
