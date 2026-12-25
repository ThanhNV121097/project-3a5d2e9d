package integrations

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/auth"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/db"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/migrations"
)

const (
	finalSlot = "2026-12-27T10:00:00+07:00"
	okToken   = "test-access-token-7731"
	okLink    = "https://calendar.google.com/event?eid=evt-1"
)

type googleCall struct {
	method string
	path   string
	query  url.Values
	header http.Header
	body   []byte
	form   url.Values
}

// stub stands in for Google's token and calendar endpoints and records every request it receives.
type stub struct {
	h http.Handler

	mu          sync.Mutex
	calls       []googleCall
	tokenStatus int
	tokenBody   string
	eventStatus int
	eventBody   string
	readStatus  int
	readBody    string
	eventDelay  time.Duration
	gate        chan struct{}
	entered     chan struct{}
}

func newStub(t *testing.T) *stub {
	t.Helper()
	s := &stub{}
	s.tokenStatus = 200
	s.tokenBody = `{"access_token":"` + okToken + `","token_type":"Bearer"}`
	s.eventStatus = 200
	s.eventBody = `{"id":"evt-1","status":"confirmed","htmlLink":"` + okLink + `"}`
	s.readStatus = 200
	s.readBody = s.eventBody
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		var raw []byte
		if r.Body != nil {
			raw, _ = io.ReadAll(r.Body)
		}
		c := googleCall{method: r.Method, path: r.URL.Path, query: r.URL.Query(), header: r.Header.Clone(), body: raw}
		if r.URL.Path == "/token" {
			c.form, _ = url.ParseQuery(string(raw))
		}
		s.mu.Lock()
		s.calls = append(s.calls, c)
		status, body, delay, gate, entered := 404, `{}`, time.Duration(0), s.gate, s.entered
		switch {
		case r.URL.Path == "/token":
			status, body = s.tokenStatus, s.tokenBody
		case r.Method == http.MethodPost && r.URL.Path == "/calendar/v3/calendars/primary/events":
			status, body, delay = s.eventStatus, s.eventBody, s.eventDelay
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/calendar/v3/calendars/primary/events/"):
			status, body = s.readStatus, s.readBody
		}
		s.mu.Unlock()
		if gate != nil && r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/events") {
			entered <- struct{}{}
			<-gate
		}
		if delay > 0 {
			select {
			case <-time.After(delay):
			case <-r.Context().Done():
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	})
	s.h = mux
	return s
}

// RoundTrip carries a request to the stub inside the process, so no test depends on a socket. A request whose
// context ended while the stub held it fails as a real connection would.
func (s *stub) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	if err := req.Context().Err(); err != nil {
		return nil, err
	}
	return rec.Result(), nil
}

func (s *stub) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.calls)
}

func (s *stub) call(i int) googleCall {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls[i]
}

func (s *stub) set(f func(*stub)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f(s)
}

type fx struct {
	t       *testing.T
	pool    *pgxpool.Pool
	handler http.Handler
	stub    *stub
	n       int
}

// newFx applies the real migrations in a schema of its own on a UTC connection and mounts the routes with a
// stub standing in for Google. It skips when there is no TEST_DATABASE_URL.
func newFx(t *testing.T, opts ...func(*Deps)) *fx {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("integrations_%d", time.Now().UnixNano())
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
	cfg.ConnConfig.RuntimeParams["timezone"] = "UTC"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	st := newStub(t)
	d := Deps{Pool: pool, Sessions: auth.Sessions{Pool: pool}, Config: Config{
		ClientID: "test-client-id", ClientSecret: "test-client-secret", PublicURL: "https://chot.test",
		AuthURL: "https://accounts.example.test/auth", TokenURL: "http://google.stub/token", APIURL: "http://google.stub/calendar/v3",
	}, Transport: st}
	for _, o := range opts {
		o(&d)
	}
	mux := http.NewServeMux()
	Register(mux, d)
	f := &fx{t: t, pool: pool, handler: apikit.RequestID(apikit.PathGuard(mux)), stub: st}
	// The migrations seed sample meetups; every row here is one the test made.
	f.exec(`DELETE FROM meetups`)
	f.exec(`DELETE FROM menu_items`)
	f.exec(`DELETE FROM venues`)
	return f
}

func (f *fx) exec(query string, args ...any) {
	f.t.Helper()
	if _, err := f.pool.Exec(context.Background(), query, args...); err != nil {
		f.t.Fatalf("%s: %v", query, err)
	}
}

func (f *fx) scalar(query string, args ...any) (v string) {
	f.t.Helper()
	if err := f.pool.QueryRow(context.Background(), query, args...).Scan(&v); err != nil {
		f.t.Fatalf("%s: %v", query, err)
	}
	return v
}

// account makes an organizer with a live session and answers its cookie and id.
func (f *fx) account(name string) (*http.Cookie, string) {
	f.t.Helper()
	f.n++
	id := f.scalar(`INSERT INTO accounts (email, name, password_hash, role, bank_code, bank_account_number)
		VALUES ($1, $2, 'x', 'organizer', 'VCB', '0123456789') RETURNING id::text`, fmt.Sprintf("user%d@example.com", f.n), name)
	raw := sha256.Sum256([]byte(id))
	token := base64.RawURLEncoding.EncodeToString(raw[:])
	hash := sha256.Sum256([]byte(token))
	f.exec(`INSERT INTO sessions (account_id, kind, token_hash) VALUES ($1::uuid, 'organizer', $2)`, id, hash[:])
	return &http.Cookie{Name: auth.CookieName, Value: token}, id
}

// meetup makes a meetup of account; locked puts it at the final slot in the Hem 24 venue.
func (f *fx) meetup(id, account string, locked bool) {
	f.t.Helper()
	f.exec(`INSERT INTO venues (id, name, area, position) VALUES ('hem-24', 'Hem 24', 'Quận 1', 1) ON CONFLICT DO NOTHING`)
	f.exec(`INSERT INTO meetups (id, code, title, description, account_id, position) VALUES ($1, $1, 'Saturday catch-up', 'Quiet table, we talk.', $2::uuid, 1)`, id, account)
	if locked {
		f.exec(`INSERT INTO meetup_slots (meetup_id, starts_at, position) VALUES ($1, $2, 1)`, id, finalSlot)
		f.exec(`UPDATE meetups SET status = 'scheduled', final_slot = $2, venue_id = 'hem-24' WHERE id = $1`, id, finalSlot)
	}
}

func (f *fx) do(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	f.t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rd)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}

func errorOf(rec *httptest.ResponseRecorder) (code, detail, field string) {
	var b struct {
		Error struct {
			Code    string `json:"code"`
			Details []struct {
				Code  string `json:"code"`
				Field string `json:"field"`
			} `json:"details"`
		} `json:"error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &b)
	if len(b.Error.Details) > 0 {
		detail, field = b.Error.Details[0].Code, b.Error.Details[0].Field
	}
	return b.Error.Code, detail, field
}

// begin presses the button and answers the consent address.
func (f *fx) begin(id, body string, cookie *http.Cookie) *url.URL {
	f.t.Helper()
	rec := f.do(http.MethodPost, "/v1/meetups/"+id+"/calendar-event", body, cookie)
	if rec.Code != http.StatusOK {
		f.t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	var out map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || len(out) != 1 {
		f.t.Fatalf("start body %s (%v)", rec.Body, err)
	}
	u, err := url.Parse(out["url"])
	if err != nil {
		f.t.Fatal(err)
	}
	return u
}

func stateOf(u *url.URL) string { return u.Query().Get("state") }

// returnFromGoogle is Google sending the browser back with query.
func (f *fx) returnFromGoogle(query string, cookie *http.Cookie) *httptest.ResponseRecorder {
	f.t.Helper()
	rec := f.do(http.MethodGet, "/v1/integrations/google/callback?"+query, "", cookie)
	if rec.Code != http.StatusSeeOther {
		f.t.Fatalf("callback answered %d, want 303: %s", rec.Code, rec.Body)
	}
	return rec
}

func (f *fx) callback(state, code string, cookie *http.Cookie) string {
	q := url.Values{"state": {state}, "code": {code}, "scope": {"x"}, "authuser": {"0"}}
	return f.returnFromGoogle(q.Encode(), cookie).Header().Get("Location")
}

func (f *fx) pendingRows() string { return f.scalar(`SELECT count(*)::text FROM google_calendar_requests`) }

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &buf
}

func keysMissing(d *Deps) { d.Config.ClientSecret = "" }

func TestStatus(t *testing.T) {
	f := newFx(t)
	cookie, acct := f.account("Lan")
	other, _ := f.account("Mai")
	f.meetup("m1", acct, true)

	rec := f.do(http.MethodGet, "/v1/meetups/m1/calendar-event", "", cookie)
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("content type %q", ct)
	}
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get(apikit.RequestIDHeader) == "" {
		t.Fatalf("headers %v", rec.Header())
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"available":true,"created":false,"event_url":"","invited":0}` {
		t.Fatalf("body %s", got)
	}
	if rec := f.do(http.MethodGet, "/v1/meetups/m1/calendar-event", "", other); rec.Code != 404 {
		t.Fatalf("another organizer: %d", rec.Code)
	} else if strings.Contains(rec.Body.String(), "created") {
		t.Fatalf("another organizer's answer leaks: %s", rec.Body)
	}
	if rec := f.do(http.MethodGet, "/v1/meetups/m1/calendar-event", "", nil); rec.Code != 401 {
		t.Fatalf("no session: %d", rec.Code)
	}
	if rec := f.do(http.MethodGet, "/v1/meetups/nope/calendar-event", "", cookie); rec.Code != 404 {
		t.Fatalf("unknown meetup: %d", rec.Code)
	}
	rec = f.do(http.MethodGet, "/v1/meetups/m1/calendar-event?x=1", "", cookie)
	if code, detail, field := errorOf(rec); rec.Code != 422 || code != "VALIDATION_FAILED" || detail != "UNKNOWN_PARAMETER" || field != "x" {
		t.Fatalf("undefined parameter: %d %s %s %s", rec.Code, code, detail, field)
	}

	f.exec(`UPDATE meetups SET google_event_id = 'evt-1', google_event_url = $1, google_invited = 2 WHERE id = 'm1'`, okLink)
	rec = f.do(http.MethodGet, "/v1/meetups/m1/calendar-event", "", cookie)
	if got := strings.TrimSpace(rec.Body.String()); got != `{"available":true,"created":true,"event_url":"`+okLink+`","invited":2}` {
		t.Fatalf("created body %s", got)
	}
	if f.stub.count() != 0 {
		t.Fatalf("the status read called Google %d times", f.stub.count())
	}
}

func TestStatusUnavailableWhenAKeyIsEmpty(t *testing.T) {
	for name, opt := range map[string]func(*Deps){
		"secret": keysMissing,
		"id":     func(d *Deps) { d.Config.ClientID = "" },
	} {
		t.Run(name, func(t *testing.T) {
			f := newFx(t, opt)
			cookie, acct := f.account("Lan")
			f.meetup("m1", acct, true)
			rec := f.do(http.MethodGet, "/v1/meetups/m1/calendar-event", "", cookie)
			if !strings.Contains(rec.Body.String(), `"available":false`) || !strings.Contains(rec.Body.String(), `"created":false`) {
				t.Fatalf("body %s", rec.Body)
			}
		})
	}
}

func TestStartRefusals(t *testing.T) {
	f := newFx(t)
	cookie, acct := f.account("Lan")
	other, _ := f.account("Mai")
	f.meetup("poll", acct, false)
	f.meetup("m1", acct, true)
	f.meetup("done", acct, true)
	f.exec(`UPDATE meetups SET google_event_id = 'evt-1', google_event_url = $1, google_invited = 1 WHERE id = 'done'`, okLink)

	cases := []struct {
		name   string
		path   string
		body   string
		cookie *http.Cookie
		status int
		code   string
		detail string
	}{
		{"not locked", "poll", `{"emails":[]}`, cookie, 409, "CONFLICT", "NOT_LOCKED_YET"},
		{"already created", "done", `{"emails":[]}`, cookie, 409, "CONFLICT", "ALREADY_CREATED"},
		{"another organizer", "m1", `{"emails":[]}`, other, 404, "NOT_FOUND", ""},
		{"no session", "m1", `{"emails":[]}`, nil, 401, "UNAUTHENTICATED", ""},
		{"unknown meetup", "nope", `{"emails":[]}`, cookie, 404, "NOT_FOUND", ""},
		{"unknown field", "m1", `{"emails":[],"attendees":["ann@example.com"]}`, cookie, 400, "MALFORMED_REQUEST", "UNKNOWN_FIELD"},
		{"wrong type", "m1", `{"emails":"ann@example.com"}`, cookie, 400, "MALFORMED_REQUEST", "INVALID_TYPE"},
		{"not json", "m1", `emails`, cookie, 400, "MALFORMED_REQUEST", ""},
	}
	for _, c := range cases {
		rec := f.do(http.MethodPost, "/v1/meetups/"+c.path+"/calendar-event", c.body, c.cookie)
		code, detail, _ := errorOf(rec)
		if rec.Code != c.status || code != c.code || detail != c.detail {
			t.Errorf("%s: %d %s %s: %s", c.name, rec.Code, code, detail, rec.Body)
		}
	}
	rec := f.do(http.MethodPost, "/v1/meetups/m1/calendar-event?x=1", `{}`, cookie)
	if rec.Code != 422 {
		t.Errorf("undefined parameter: %d", rec.Code)
	}
	if f.pendingRows() != "0" || f.stub.count() != 0 {
		t.Fatalf("a refusal stored %s rows and made %d Google calls", f.pendingRows(), f.stub.count())
	}
}

func TestStartNotConfigured(t *testing.T) {
	f := newFx(t, keysMissing)
	cookie, acct := f.account("Lan")
	f.meetup("m1", acct, true)
	rec := f.do(http.MethodPost, "/v1/meetups/m1/calendar-event", `{"emails":[]}`, cookie)
	if code, _, _ := errorOf(rec); rec.Code != 503 || code != "NOT_CONFIGURED" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if f.pendingRows() != "0" || f.stub.count() != 0 {
		t.Fatal("nothing may be stored or sent without keys")
	}
}

func TestStartEmails(t *testing.T) {
	f := newFx(t)
	cookie, acct := f.account("Lan")
	f.meetup("m1", acct, true)
	many := func(n int) string {
		var parts []string
		for i := 0; i < n; i++ {
			parts = append(parts, fmt.Sprintf("%q", fmt.Sprintf("g%d@example.com", i)))
		}
		return `{"emails":[` + strings.Join(parts, ",") + `]}`
	}
	for name, c := range map[string]struct{ body, detail string }{
		"invalid":   {`{"emails":["ann@example.com","not-an-email"]}`, "INVALID_FORMAT"},
		"no dot":    {`{"emails":["ann@localhost"]}`, "INVALID_FORMAT"},
		"display":   {`{"emails":["Ann <ann@example.com>"]}`, "INVALID_FORMAT"},
		"duplicate": {`{"emails":["Ann@example.com","ann@EXAMPLE.com"]}`, "NOT_UNIQUE"},
		"21":        {many(21), "TOO_MANY"},
	} {
		rec := f.do(http.MethodPost, "/v1/meetups/m1/calendar-event", c.body, cookie)
		code, detail, field := errorOf(rec)
		if rec.Code != 422 || code != "VALIDATION_FAILED" || detail != c.detail || field != "emails" {
			t.Errorf("%s: %d %s %s %s", name, rec.Code, code, detail, field)
		}
	}
	if f.pendingRows() != "0" {
		t.Fatal("a refused start stored a row")
	}
	for name, body := range map[string]string{"twenty": many(20), "empty list": `{"emails":[]}`, "object": `{}`, "null": `{"emails":null}`, "no body": ``} {
		if rec := f.do(http.MethodPost, "/v1/meetups/m1/calendar-event", body, cookie); rec.Code != 200 {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
}

func TestStartRateLimit(t *testing.T) {
	f := newFx(t)
	cookie, acct := f.account("Lan")
	f.meetup("m1", acct, true)
	for i := 0; i < 10; i++ {
		if rec := f.do(http.MethodPost, "/v1/meetups/m1/calendar-event", `{}`, cookie); rec.Code != 200 {
			t.Fatalf("start %d: %d", i+1, rec.Code)
		}
	}
	// A refusal before the work does not spend the allowance, and the 11th start is limited.
	rec := f.do(http.MethodPost, "/v1/meetups/m1/calendar-event", `{}`, cookie)
	if code, _, _ := errorOf(rec); rec.Code != 429 || code != "RATE_LIMITED" || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("11th start: %d %s %v", rec.Code, rec.Body, rec.Header())
	}
}

func TestStartAddressAndPendingRow(t *testing.T) {
	f := newFx(t)
	cookie, acct := f.account("Lan")
	f.meetup("m1", acct, true)

	u := f.begin("m1", `{"emails":["Ann@Example.com","ben@example.com"]}`, cookie)
	if u.Scheme+"://"+u.Host+u.Path != "https://accounts.example.test/auth" {
		t.Fatalf("consent address %s", u)
	}
	q := u.Query()
	if len(q) != 6 {
		t.Fatalf("query holds %d parameters: %v", len(q), q)
	}
	for _, kv := range [][2]string{
		{"client_id", "test-client-id"},
		{"response_type", "code"},
		{"access_type", "online"},
		{"scope", "https://www.googleapis.com/auth/calendar.events"},
		{"redirect_uri", "https://chot.test/api/v1/integrations/google/callback"},
	} {
		if q.Get(kv[0]) != kv[1] {
			t.Errorf("%s = %q, want %q", kv[0], q.Get(kv[0]), kv[1])
		}
	}
	state := stateOf(u)
	if len(state) != 43 || strings.Contains(u.String(), "test-client-secret") {
		t.Fatalf("state %q, address %s", state, u)
	}
	// Only the hash of the state is stored, and the guest addresses lower-cased.
	hash := sha256.Sum256([]byte(state))
	if n := f.scalar(`SELECT count(*)::text FROM google_calendar_requests WHERE state_hash = $1 AND guest_emails = ARRAY['ann@example.com','ben@example.com']`, hash[:]); n != "1" {
		t.Fatalf("pending row not found by the hash of the state (%s)", n)
	}
	if n := f.scalar(`SELECT count(*)::text FROM google_calendar_requests WHERE state_hash = $1`, []byte(state)); n != "0" {
		t.Fatal("the state itself is stored")
	}

	// A second press replaces the first: the earlier state stops working.
	u2 := f.begin("m1", `{}`, cookie)
	if stateOf(u2) == state || f.pendingRows() != "1" {
		t.Fatalf("second press kept %s rows, same state %v", f.pendingRows(), stateOf(u2) == state)
	}
	if loc := f.callback(state, "ok-code", cookie); loc != "/meetups?calendar=failed" {
		t.Fatalf("replaced state: %s", loc)
	}
	if f.stub.count() != 0 {
		t.Fatal("a refused state reached Google")
	}
}

func TestRedirectURIIsDerivedFromTheRequestWhenNoPublicURL(t *testing.T) {
	f := newFx(t, func(d *Deps) { d.Config.PublicURL = "" })
	cookie, acct := f.account("Lan")
	f.meetup("m1", acct, true)
	req := httptest.NewRequest(http.MethodPost, "/v1/meetups/m1/calendar-event", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("X-Forwarded-Host", "chot.example")
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), url.QueryEscape("https://chot.example/api/v1/integrations/google/callback")) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	req = httptest.NewRequest(http.MethodPost, "/v1/meetups/m1/calendar-event", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-Host", "bad host/")
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	if rec.Code != 500 {
		t.Fatalf("an unusable host answered %d", rec.Code)
	}
}

func TestCallbackCreatesTheEvent(t *testing.T) {
	f := newFx(t)
	cookie, acct := f.account("Lan")
	f.meetup("m1", acct, true)
	u := f.begin("m1", `{"emails":["ann@example.com","ben@example.com"]}`, cookie)

	rec := f.returnFromGoogle(url.Values{"state": {stateOf(u)}, "code": {"ok-code"}, "scope": {"x"}, "authuser": {"0"}}.Encode(), cookie)
	if loc := rec.Header().Get("Location"); loc != "/meetups/m1?calendar=created" {
		t.Fatalf("location %q", loc)
	}
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("headers %v", rec.Header())
	}
	for _, s := range []string{okToken, "test-client-secret"} {
		if strings.Contains(fmt.Sprint(rec.Header()), s) || strings.Contains(rec.Body.String(), s) {
			t.Fatalf("the answer to the browser holds %s", s)
		}
	}
	if f.stub.count() != 2 {
		t.Fatalf("Google was called %d times", f.stub.count())
	}
	tok := f.stub.call(0)
	for _, kv := range [][2]string{
		{"code", "ok-code"},
		{"client_id", "test-client-id"},
		{"client_secret", "test-client-secret"},
		{"redirect_uri", "https://chot.test/api/v1/integrations/google/callback"},
		{"grant_type", "authorization_code"},
	} {
		if tok.form.Get(kv[0]) != kv[1] {
			t.Errorf("token request %s = %q", kv[0], tok.form.Get(kv[0]))
		}
	}
	ins := f.stub.call(1)
	if ins.method != http.MethodPost || ins.query.Get("sendUpdates") != "all" || ins.header.Get("Authorization") != "Bearer "+okToken {
		t.Fatalf("insert %s ?%v %v", ins.method, ins.query, ins.header)
	}
	var ev struct {
		ID          string `json:"id"`
		Summary     string `json:"summary"`
		Description string `json:"description"`
		Location    string `json:"location"`
		Start       struct{ DateTime, TimeZone string }
		End         struct{ DateTime, TimeZone string }
		Attendees   []struct{ Email string }
		Reminders   struct {
			UseDefault bool `json:"useDefault"`
		}
	}
	if err := json.Unmarshal(ins.body, &ev); err != nil {
		t.Fatal(err)
	}
	if ev.ID != eventID("m1") || len(ev.ID) != 68 || ev.Summary != "Saturday catch-up" || ev.Location != "Hem 24, Quận 1" {
		t.Fatalf("event %+v", ev)
	}
	if ev.Start.DateTime != "2026-12-27T10:00:00+07:00" || ev.End.DateTime != "2026-12-27T12:00:00+07:00" ||
		ev.Start.TimeZone != "Asia/Ho_Chi_Minh" || ev.End.TimeZone != "Asia/Ho_Chi_Minh" {
		t.Fatalf("times %+v %+v", ev.Start, ev.End)
	}
	if !strings.Contains(ev.Description, "Quiet table, we talk.") || !strings.Contains(ev.Description, "https://chot.test/join/m1") {
		t.Fatalf("description %q", ev.Description)
	}
	if len(ev.Attendees) != 2 || ev.Attendees[0].Email != "ann@example.com" || ev.Attendees[1].Email != "ben@example.com" || !ev.Reminders.UseDefault {
		t.Fatalf("attendees %+v", ev.Attendees)
	}
	if got := f.scalar(`SELECT google_event_id || '|' || google_event_url || '|' || google_invited FROM meetups WHERE id = 'm1'`); got != fmt.Sprintf("%s|%s|2", eventID("m1"), okLink) {
		t.Fatalf("stored %s", got)
	}
	if f.pendingRows() != "0" || f.scalar(`SELECT count(*)::text FROM meetup_people`) != "0" {
		t.Fatal("the pending row survived or a guest address became a person")
	}
	rec2 := f.do(http.MethodGet, "/v1/meetups/m1/calendar-event", "", cookie)
	if !strings.Contains(rec2.Body.String(), `"created":true`) || !strings.Contains(rec2.Body.String(), `"invited":2`) {
		t.Fatalf("status after: %s", rec2.Body)
	}
	for _, path := range []string{"/v1/meetups/m1", "/v1/my-meetups/m1"} {
		if got := f.do(http.MethodGet, path, "", cookie).Body.String(); strings.Contains(got, "ann@example.com") || strings.Contains(got, eventID("m1")) {
			t.Fatalf("%s shows the event's private data", path)
		}
	}
	// The state is single-use: a replay creates nothing and says failed.
	if loc := f.callback(stateOf(u), "ok-code", cookie); loc != "/meetups?calendar=failed" || f.stub.count() != 2 {
		t.Fatalf("replay: %s after %d calls", loc, f.stub.count())
	}
	// A later press is refused as already created.
	rec = f.do(http.MethodPost, "/v1/meetups/m1/calendar-event", `{}`, cookie)
	if _, detail, _ := errorOf(rec); rec.Code != 409 || detail != "ALREADY_CREATED" {
		t.Fatalf("second start: %d %s", rec.Code, rec.Body)
	}
}

func TestCallbackWithoutGuestsSendsNoAttendees(t *testing.T) {
	f := newFx(t)
	cookie, acct := f.account("Lan")
	f.meetup("m1", acct, true)
	u := f.begin("m1", `{}`, cookie)
	if loc := f.callback(stateOf(u), "ok-code", cookie); loc != "/meetups/m1?calendar=created" {
		t.Fatalf("location %q", loc)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(f.stub.call(1).body, &raw); err != nil {
		t.Fatal(err)
	}
	if _, has := raw["attendees"]; has {
		t.Fatal("an event with no guests carries attendees")
	}
	if f.scalar(`SELECT google_invited::text FROM meetups WHERE id = 'm1'`) != "0" {
		t.Fatal("invited is not 0")
	}
}

func TestCallbackRefusals(t *testing.T) {
	type setup struct {
		name  string
		build func(f *fx, state string, mine, other *http.Cookie) (query string, cookie *http.Cookie)
		want  string
		calls int
		rows  string // pending rows left
	}
	valid := func(s string, extra url.Values) string {
		q := url.Values{"state": {s}}
		for k, v := range extra {
			q[k] = v
		}
		return q.Encode()
	}
	cases := []setup{
		{"unknown state", func(f *fx, _ string, mine, _ *http.Cookie) (string, *http.Cookie) {
			return valid(strings.Repeat("A", 43), url.Values{"code": {"ok-code"}}), mine
		}, "/meetups?calendar=failed", 0, "1"},
		{"malformed state", func(f *fx, _ string, mine, _ *http.Cookie) (string, *http.Cookie) {
			return valid("short", url.Values{"code": {"ok-code"}}), mine
		}, "/meetups?calendar=failed", 0, "1"},
		{"no state", func(f *fx, _ string, mine, _ *http.Cookie) (string, *http.Cookie) {
			return "code=ok-code", mine
		}, "/meetups?calendar=failed", 0, "1"},
		{"no session", func(f *fx, s string, _, _ *http.Cookie) (string, *http.Cookie) {
			return valid(s, url.Values{"code": {"ok-code"}}), nil
		}, "/meetups?calendar=failed", 0, "1"},
		{"another account", func(f *fx, s string, _, other *http.Cookie) (string, *http.Cookie) {
			return valid(s, url.Values{"code": {"ok-code"}}), other
		}, "/meetups?calendar=failed", 0, "0"},
		{"expired", func(f *fx, s string, mine, _ *http.Cookie) (string, *http.Cookie) {
			f.exec(`UPDATE google_calendar_requests SET expires_at = $1`, bizclock.Now().Add(-time.Second))
			return valid(s, url.Values{"code": {"ok-code"}}), mine
		}, "/meetups?calendar=failed", 0, "0"},
		{"denied", func(f *fx, s string, mine, _ *http.Cookie) (string, *http.Cookie) {
			return valid(s, url.Values{"error": {"access_denied"}}), mine
		}, "/meetups/m1?calendar=denied", 0, "0"},
		{"other google error", func(f *fx, s string, mine, _ *http.Cookie) (string, *http.Cookie) {
			return valid(s, url.Values{"error": {"server_error"}}), mine
		}, "/meetups/m1?calendar=failed", 0, "0"},
		{"no code", func(f *fx, s string, mine, _ *http.Cookie) (string, *http.Cookie) {
			return valid(s, nil), mine
		}, "/meetups/m1?calendar=failed", 0, "0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			mine, acct := f.account("Lan")
			other, _ := f.account("Mai")
			f.meetup("m1", acct, true)
			state := stateOf(f.begin("m1", `{"emails":["ann@example.com"]}`, mine))
			q, cookie := c.build(f, state, mine, other)
			loc := f.returnFromGoogle(q, cookie).Header().Get("Location")
			if loc != c.want || f.stub.count() != c.calls || f.pendingRows() != c.rows {
				t.Fatalf("location %q, %d Google calls, %s pending rows", loc, f.stub.count(), f.pendingRows())
			}
			if f.scalar(`SELECT (google_event_id IS NULL)::text FROM meetups WHERE id = 'm1'`) != "true" {
				t.Fatal("a refused callback stored an event")
			}
			if c.name == "denied" {
				if again := f.callback(state, "ok-code", mine); again != "/meetups?calendar=failed" {
					t.Fatalf("the state of a denied flow still works: %s", again)
				}
			}
		})
	}
}

func TestCallbackAcceptsAStateUpToTenMinutesOld(t *testing.T) {
	f := newFx(t)
	cookie, acct := f.account("Lan")
	f.meetup("m1", acct, true)
	u := f.begin("m1", `{}`, cookie)
	f.exec(`UPDATE google_calendar_requests SET expires_at = $1`, bizclock.Now().Add(time.Minute))
	if loc := f.callback(stateOf(u), "ok-code", cookie); loc != "/meetups/m1?calendar=created" {
		t.Fatalf("location %q", loc)
	}
}

func TestCallbackGoogleFailures(t *testing.T) {
	cases := []struct {
		name   string
		opts   []func(*Deps)
		script func(*stub)
		reason string
		calls  int
		want   string
	}{
		{"token refused", nil, func(s *stub) { s.tokenStatus, s.tokenBody = 400, `{"error":"invalid_grant"}` }, "invalid_grant", 1, "failed"},
		{"token missing", nil, func(s *stub) { s.tokenBody = `{}` }, "no_token", 1, "failed"},
		{"calendar api off", nil, func(s *stub) {
			s.eventStatus, s.eventBody = 403, `{"error":{"code":403,"status":"PERMISSION_DENIED","errors":[{"reason":"accessNotConfigured"}]}}`
		}, "accessNotConfigured", 2, "failed"},
		{"google error", nil, func(s *stub) { s.eventStatus, s.eventBody = 500, `{}` }, "unknown", 2, "failed"},
		{"link is not a web address", nil, func(s *stub) { s.eventBody = `{"id":"e","htmlLink":"javascript:alert(1)"}` }, "bad_link", 2, "failed"},
		{"no link", nil, func(s *stub) { s.eventBody = `{"id":"e"}` }, "bad_link", 2, "failed"},
		{"too slow", []func(*Deps){func(d *Deps) { d.Timeout = 300 * time.Millisecond }}, func(s *stub) { s.eventDelay = 3 * time.Second }, "timeout", 2, "failed"},
		{"already inserted, read back", nil, func(s *stub) {
			s.eventStatus, s.eventBody = 409, `{"error":{"errors":[{"reason":"duplicate"}]}}`
			s.readBody = `{"id":"e","status":"confirmed","htmlLink":"https://calendar.google.com/event?eid=back"}`
		}, "", 3, "created"},
		{"already inserted, deleted since", nil, func(s *stub) {
			s.eventStatus, s.eventBody = 409, `{"error":{"errors":[{"reason":"duplicate"}]}}`
			s.readBody = `{"id":"e","status":"cancelled","htmlLink":"https://calendar.google.com/event?eid=back"}`
		}, "cancelled", 3, "failed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			logs := captureLog(t)
			f := newFx(t, c.opts...)
			cookie, acct := f.account("Lan")
			f.meetup("m1", acct, true)
			f.stub.set(c.script)
			u := f.begin("m1", `{"emails":["ann@example.com"]}`, cookie)
			state := stateOf(u)
			loc := f.callback(state, "ok-code", cookie)
			if loc != "/meetups/m1?calendar="+c.want || f.stub.count() != c.calls {
				t.Fatalf("location %q after %d Google calls", loc, f.stub.count())
			}
			stored := f.scalar(`SELECT (google_event_id IS NOT NULL)::text FROM meetups WHERE id = 'm1'`)
			if (c.want == "created") != (stored == "true") {
				t.Fatalf("stored event: %s", stored)
			}
			log := logs.String()
			if c.reason != "" && !strings.Contains(log, "reason="+c.reason) {
				t.Fatalf("the log does not say why (%s): %s", c.reason, log)
			}
			for _, secret := range []string{"ok-code", okToken, "test-client-secret", state, "ann@example.com"} {
				if strings.Contains(log, secret) {
					t.Fatalf("the log holds %q: %s", secret, log)
				}
			}
		})
	}
}

func TestReadBackStoresTheLinkOfTheEarlierEvent(t *testing.T) {
	f := newFx(t)
	cookie, acct := f.account("Lan")
	f.meetup("m1", acct, true)
	f.stub.set(func(s *stub) {
		s.eventStatus, s.eventBody = 409, `{"error":{"errors":[{"reason":"duplicate"}]}}`
		s.readBody = `{"id":"e","status":"confirmed","htmlLink":"https://calendar.google.com/event?eid=back"}`
	})
	if loc := f.callback(stateOf(f.begin("m1", `{}`, cookie)), "ok-code", cookie); loc != "/meetups/m1?calendar=created" {
		t.Fatalf("location %q", loc)
	}
	if got := f.scalar(`SELECT google_event_url FROM meetups WHERE id = 'm1'`); got != "https://calendar.google.com/event?eid=back" {
		t.Fatalf("stored %s", got)
	}
	if read := f.stub.call(2); read.method != http.MethodGet || !strings.HasSuffix(read.path, "/"+eventID("m1")) {
		t.Fatalf("read-back %s %s", read.method, read.path)
	}
}

func TestTwoCallbacksMakeOneEvent(t *testing.T) {
	f := newFx(t)
	cookie, acct := f.account("Lan")
	f.meetup("m1", acct, true)
	gate, entered := make(chan struct{}), make(chan struct{}, 4)
	f.stub.set(func(s *stub) { s.gate, s.entered = gate, entered })

	first := stateOf(f.begin("m1", `{}`, cookie))
	var wg sync.WaitGroup
	locs := make([]string, 2)
	wg.Add(1)
	go func() {
		defer wg.Done()
		locs[0] = f.callback(first, "ok-code", cookie)
	}()
	select { // the first callback is inside Google's insert, holding the meetup's lock
	case <-entered:
	case <-time.After(10 * time.Second):
		close(gate)
		wg.Wait()
		t.Fatalf("the first callback never reached Google (%q)", locs[0])
	}
	// A second press while the first is in flight stores a new pending row; its callback must wait for the lock.
	second := stateOf(f.begin("m1", `{}`, cookie))
	wg.Add(1)
	go func() {
		defer wg.Done()
		locs[1] = f.callback(second, "ok-code", cookie)
	}()
	time.Sleep(200 * time.Millisecond)
	close(gate)
	wg.Wait()
	for i, loc := range locs {
		if loc != "/meetups/m1?calendar=created" {
			t.Fatalf("callback %d: %q", i, loc)
		}
	}
	inserts := 0
	for i := 0; i < f.stub.count(); i++ {
		if c := f.stub.call(i); c.method == http.MethodPost && strings.HasSuffix(c.path, "/events") {
			inserts++
		}
	}
	if inserts != 1 || f.stub.count() != 2 {
		t.Fatalf("%d inserts in %d Google calls", inserts, f.stub.count())
	}
}

func TestEventColumnsAreAllOrNothing(t *testing.T) {
	f := newFx(t)
	_, acct := f.account("Lan")
	f.meetup("m1", acct, true)
	for _, q := range []string{
		`UPDATE meetups SET google_event_id = 'x' WHERE id = 'm1'`,
		`UPDATE meetups SET google_invited = 3 WHERE id = 'm1'`,
		`UPDATE meetups SET google_event_id = 'x', google_event_url = 'https://e', google_invited = 21 WHERE id = 'm1'`,
	} {
		if _, err := f.pool.Exec(context.Background(), q); err == nil {
			t.Errorf("accepted: %s", q)
		}
	}
}

// TestLogsNeverNameTheSecrets reads this package's own log calls: none may be handed the authorization code,
// a token, the client secret, the state or an address.
func TestLogsNeverNameTheSecrets(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		raw, err := os.ReadFile(e.Name())
		if err != nil {
			t.Fatal(err)
		}
		var stmt string
		for _, line := range strings.Split(string(raw), "\n") {
			if stmt == "" && !strings.Contains(line, "slog.") {
				continue
			}
			stmt += line + "\n"
			if strings.Count(stmt, "(") > strings.Count(stmt, ")") {
				continue
			}
			low := strings.ToLower(stmt)
			for _, bad := range []string{"token", "secret", "state", "code", "email"} {
				if strings.Contains(low, bad) {
					t.Errorf("%s: a log call mentions %q:\n%s", e.Name(), bad, stmt)
				}
			}
			stmt = ""
		}
	}
}
