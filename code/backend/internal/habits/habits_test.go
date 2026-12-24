package habits

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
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
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/migrations"
)

type env struct {
	t       *testing.T
	pool    *pgxpool.Pool
	handler http.Handler
	n       int
}

// newEnv applies the real migrations in a schema of its own on a connection
// whose TimeZone is UTC, so a bucket that leaned on the session's zone would
// fail here. It skips when there is no TEST_DATABASE_URL.
func newEnv(t *testing.T) *env {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("habits_%d", time.Now().UnixNano())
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
	mux := http.NewServeMux()
	Register(mux, Deps{Pool: pool, Sessions: auth.Sessions{Pool: pool}})
	e := &env{t: t, pool: pool, handler: apikit.RequestID(apikit.PathGuard(mux))}
	// The migrations seed sample meetups; every figure here comes from rows the test chose.
	e.exec(`DELETE FROM meetups`)
	e.exec(`DELETE FROM menu_items`)
	e.exec(`DELETE FROM venues`)
	return e
}

func (e *env) exec(query string, args ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(), query, args...); err != nil {
		e.t.Fatalf("%s: %v", query, err)
	}
}

// account makes an organizer account with a live session and answers its cookie.
func (e *env) account(name string) *http.Cookie {
	e.t.Helper()
	e.n++
	var id string
	err := e.pool.QueryRow(context.Background(), `INSERT INTO accounts (email, name, password_hash, role, bank_code, bank_account_number)
		VALUES ($1, $2, 'x', 'organizer', 'VCB', '0123456789') RETURNING id::text`,
		fmt.Sprintf("user%d@example.com", e.n), name).Scan(&id)
	if err != nil {
		e.t.Fatal(err)
	}
	raw := sha256.Sum256([]byte(id))
	token := base64.RawURLEncoding.EncodeToString(raw[:])
	hash := sha256.Sum256([]byte(token))
	e.exec(`INSERT INTO sessions (account_id, kind, token_hash) VALUES ($1::text::uuid, 'organizer', $2)`, id, hash[:])
	return &http.Cookie{Name: auth.CookieName, Value: token}
}

func (e *env) venue(id, name string) {
	e.t.Helper()
	e.exec(`INSERT INTO venues (id, name, position) VALUES ($1, $2, 1)`, id, name)
}

func (e *env) item(id, venue, name string) {
	e.t.Helper()
	e.exec(`INSERT INTO menu_items (id, venue_id, name, position) VALUES ($1, $2, $3, 1)`, id, venue, name)
}

func (e *env) slot(meetup, at string) {
	e.t.Helper()
	// Not ON CONFLICT: the position key is deferrable, and Postgres refuses it as an arbiter.
	e.exec(`INSERT INTO meetup_slots (meetup_id, starts_at, position)
		SELECT $1::text, $2::timestamptz, (SELECT count(*) + 1 FROM meetup_slots WHERE meetup_id = $1::text)
		WHERE NOT EXISTS (SELECT 1 FROM meetup_slots WHERE meetup_id = $1::text AND starts_at = $2::timestamptz)`, meetup, at)
}

// meetup inserts a polling meetup; with final set it is locked at that time and
// venue in the given status (the deferred slot key needs the slot row first).
func (e *env) meetup(id, status, payer, venue, final string, bill int) {
	e.t.Helper()
	e.exec(`INSERT INTO meetups (id, code, title, payer, bill_total, position) VALUES ($1, $1, $2, $3, $4, 1)`, id, "T "+id, payer, bill)
	if final != "" {
		e.slot(id, final)
		e.exec(`UPDATE meetups SET status = $2, final_slot = $3, venue_id = $4 WHERE id = $1`, id, status, final, venue)
	}
}

func (e *env) person(meetup, name string, paid bool, share int) string {
	e.t.Helper()
	var id string
	err := e.pool.QueryRow(context.Background(), `INSERT INTO meetup_people (meetup_id, name, position, has_paid, share_amount)
		VALUES ($1, $2, (SELECT count(*) + 1 FROM meetup_people WHERE meetup_id = $1), $3, $4) RETURNING id::text`,
		meetup, name, paid, share).Scan(&id)
	if err != nil {
		e.t.Fatal(err)
	}
	return id
}

// free records an answer of person on meetup ticking the given times.
func (e *env) free(meetup, person, dietary string, at ...string) {
	e.t.Helper()
	var id string
	err := e.pool.QueryRow(context.Background(), `INSERT INTO responses (meetup_id, person_id, dietary, position)
		VALUES ($1, $2::text::uuid, $3, 1) RETURNING id`, meetup, person, dietary).Scan(&id)
	if err != nil {
		e.t.Fatal(err)
	}
	for _, a := range at {
		e.slot(meetup, a)
		e.exec(`INSERT INTO response_free_slots (response_id, starts_at, meetup_id) VALUES ($1, $2, $3)`, id, a, meetup)
	}
}

func (e *env) order(meetup, person, item, size string, qty int) {
	e.t.Helper()
	e.exec(`INSERT INTO orders (meetup_id, person_id, menu_item_id, size, qty, price, position)
		VALUES ($1, $2::text::uuid, $3, $4, $5, 30000, 1)`, meetup, person, item, size, qty)
}

type reply struct{ *httptest.ResponseRecorder }

func (e *env) get(path string, cookie *http.Cookie, headers ...string) reply {
	e.t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return reply{rec}
}

func (r reply) errorCode() (code, detail, field string) {
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Details []struct {
				Code  string `json:"code"`
				Field string `json:"field"`
			} `json:"details"`
		} `json:"error"`
	}
	_ = json.Unmarshal(r.Body.Bytes(), &body)
	if len(body.Error.Details) > 0 {
		detail, field = body.Error.Details[0].Code, body.Error.Details[0].Field
	}
	return body.Error.Code, detail, field
}

func (e *env) stats(cookie *http.Cookie) Stats {
	e.t.Helper()
	r := e.get("/v1/habits", cookie)
	if r.Code != http.StatusOK {
		e.t.Fatalf("status %d: %s", r.Code, r.Body)
	}
	var s Stats
	if err := json.Unmarshal(r.Body.Bytes(), &s); err != nil {
		e.t.Fatal(err)
	}
	return s
}

func (e *env) cell(s Stats, day int, part string) int {
	e.t.Helper()
	for _, c := range s.FreeGrid {
		if c.Day == day && c.Part == part {
			return c.Count
		}
	}
	e.t.Fatalf("no cell %d %s", day, part)
	return 0
}

const (
	fri  = "2026-12-25T19:00:00+07:00"
	sat  = "2026-12-26T15:00:00+07:00"
	late = "2026-12-26T23:30:00+07:00"
)

func TestEmptyPersonIsZerosAndEmptyListsNotNull(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	r := e.get("/v1/habits", c)
	if r.Code != 200 {
		t.Fatalf("status %d: %s", r.Code, r.Body)
	}
	if ct := r.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("content type %q", ct)
	}
	if r.Header().Get("Cache-Control") != "no-store" || r.Header().Get(apikit.RequestIDHeader) == "" {
		t.Fatalf("headers %v", r.Header())
	}
	for _, want := range []string{`"person":"Lan"`, `"top_drinks":[]`, `"top_venues":[]`, `"you_owe":[]`, `"owed_to_you":[]`, `"history":[]`,
		`"figures":{"meetups":0,"times_paid":0,"you_owe":0,"owed_to_you":0}`} {
		if !strings.Contains(r.Body.String(), want) {
			t.Fatalf("missing %s in %s", want, r.Body)
		}
	}
	s := e.stats(c)
	if len(s.FreeGrid) != 21 {
		t.Fatalf("grid has %d cells", len(s.FreeGrid))
	}
	for _, cl := range s.FreeGrid {
		if cl.Count != 0 {
			t.Fatalf("cell %+v is not empty", cl)
		}
	}
}

func TestFiguresCountSettledMeetupsAndPayerByBillingsRule(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.venue("hem-24", "Hem 24")
	// Five settled. Lan pays three: by the payer text, by a case-and-space
	// variant of it, and by position 1 when the text names nobody.
	cases := []struct{ id, payer, lan string }{
		{"m-1", "Lan", "Lan"}, {"m-2", " LAN ", "lan "}, {"m-3", "Ghost", "Lan"}, {"m-4", "Mai", "Lan"}, {"m-5", "Mai", "Lan"},
	}
	for _, k := range cases {
		e.meetup(k.id, "settled", k.payer, "hem-24", sat, 100000)
		if k.id == "m-3" {
			e.person(k.id, "Lan", true, 0) // position 1 is the payer when the text names nobody
		}
	}
	for _, k := range cases {
		switch k.id {
		case "m-1", "m-2":
			e.person(k.id, k.lan, true, 0)
		case "m-3":
		default:
			e.person(k.id, "Mai", true, 0)
			e.person(k.id, k.lan, true, 0)
		}
	}
	e.meetup("m-poll", "polling", "Lan", "", "", 0)
	e.person("m-poll", "Lan", false, 0)
	s := e.stats(c)
	if s.Figures.Meetups != 5 || s.Figures.TimesPaid != 3 {
		t.Fatalf("figures %+v, want 5 meetups and 3 paid (m-1, m-2, m-3)", s.Figures)
	}
	if len(s.History) != 5 {
		t.Fatalf("history has %d rows", len(s.History))
	}
}

func TestDebtsAreSavedSharesOnLockedOrSettledMeetupsWithABill(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.venue("hem-24", "Hem 24")
	e.meetup("m-fri", "orders-locked", "Mai", "hem-24", fri, 150000)
	e.person("m-fri", "Mai", false, 75000)
	e.person("m-fri", "Lan", false, 40000)
	e.person("m-fri", "Khanh", false, 35000)
	e.meetup("m-sat", "orders-locked", "Mai", "hem-24", sat, 100000)
	e.person("m-sat", "Mai", false, 65000)
	e.person("m-sat", "Lan", false, 35000)
	e.meetup("m-lunch", "settled", "Lan", "hem-24", sat, 100000)
	e.person("m-lunch", "Lan", false, 25000)
	e.person("m-lunch", "Khanh", false, 55000)
	e.person("m-lunch", "Mai", true, 20000)
	e.meetup("m-nobill", "orders-locked", "Mai", "hem-24", sat, 0)
	e.person("m-nobill", "Mai", false, 0)
	e.person("m-nobill", "Lan", false, 9999)
	e.meetup("m-sched", "scheduled", "Mai", "hem-24", sat, 50000)
	e.person("m-sched", "Mai", false, 0)
	e.person("m-sched", "Lan", false, 12345)
	s := e.stats(c)
	if s.Figures.YouOwe != 75000 || s.Figures.OwedToYou != 55000 {
		t.Fatalf("figures %+v", s.Figures)
	}
	if len(s.YouOwe) != 2 || s.YouOwe[0].Payer != "Mai" || s.YouOwe[0].Title == "" {
		t.Fatalf("you_owe %+v", s.YouOwe)
	}
	if len(s.OwedToYou) != 1 || s.OwedToYou[0].Person != "Khanh" || s.OwedToYou[0].Amount != 55000 || s.OwedToYou[0].Meetup != "m-lunch" {
		t.Fatalf("owed_to_you %+v", s.OwedToYou)
	}
	// Ticking Khanh paid takes his row away on the next load.
	e.exec(`UPDATE meetup_people SET has_paid = true WHERE meetup_id = 'm-lunch' AND name_key = 'khanh'`)
	if s = e.stats(c); len(s.OwedToYou) != 0 || s.Figures.OwedToYou != 0 {
		t.Fatalf("after the tick: %+v %+v", s.OwedToYou, s.Figures)
	}
	// The payer never appears as owing.
	for _, d := range s.YouOwe {
		if d.Payer == "Lan" {
			t.Fatalf("the payer owes herself: %+v", d)
		}
	}
}

func TestFreeGridBucketsOnTheVietnamClock(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.venue("hem-24", "Hem 24")
	e.meetup("m-a", "polling", "Lan", "", "", 0)
	a := e.person("m-a", "Lan", false, 0)
	e.free("m-a", a, "", "2026-12-26T11:59:00+07:00", "2026-12-26T12:00:00+07:00", "2026-12-26T17:00:00+07:00", late, sat, "2026-12-27T10:00:00+07:00")
	for _, id := range []string{"m-b", "m-c"} {
		e.meetup(id, "polling", "Lan", "", "", 0)
		e.free(id, e.person(id, "Lan", false, 0), "", sat)
	}
	e.meetup("m-fri", "settled", "Lan", "hem-24", fri, 0)
	e.person("m-fri", "Lan", true, 0)
	s := e.stats(c)
	want := map[[2]any]int{
		{5, "MORNING"}: 1, {5, "AFTERNOON"}: 1 + 3, {5, "EVENING"}: 2, {6, "MORNING"}: 1, {4, "EVENING"}: 1,
	}
	for _, cl := range s.FreeGrid {
		if got := want[[2]any{cl.Day, cl.Part}]; cl.Count != got {
			t.Errorf("day %d %s: %d, want %d", cl.Day, cl.Part, cl.Count, got)
		}
	}
	if e.cell(s, 6, "EVENING") != 0 {
		t.Fatal("23:30+07:00 on Saturday leaked into Sunday")
	}
}

func TestTopDrinksAddSizesAndTieByNameAndVenuesRankByVisits(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.venue("hem-24", "Hem 24")
	e.venue("cafe-a", "Cafe A")
	for i, name := range []string{"Coffee", "Tea", "Soda", "Juice", "Milk", "Smoothie", "Water"} {
		e.item(fmt.Sprintf("i-%d", i), "hem-24", name)
	}
	e.item("i-coffee-2", "cafe-a", "Coffee")
	for i := 1; i <= 3; i++ {
		id := fmt.Sprintf("m-h%d", i)
		e.meetup(id, "settled", "Lan", "hem-24", sat, 0)
		e.person(id, "Lan", true, 0)
	}
	e.meetup("m-c", "settled", "Lan", "cafe-a", sat, 0)
	lan := e.person("m-c", "Lan", true, 0)
	for _, o := range []struct {
		item, size string
		qty        int
	}{{"i-0", "M", 2}, {"i-0", "L", 1}, {"i-coffee-2", "M", 1}, {"i-1", "M", 2}, {"i-2", "M", 2}, {"i-3", "M", 1}, {"i-4", "M", 1}, {"i-5", "M", 1}, {"i-6", "M", 1}} {
		e.order("m-c", lan, o.item, o.size, o.qty)
	}
	s := e.stats(c)
	want := []drink{{"Coffee", 4}, {"Soda", 2}, {"Tea", 2}, {"Juice", 1}, {"Milk", 1}}
	if fmt.Sprint(s.TopDrinks) != fmt.Sprint(want) {
		t.Fatalf("drinks %v, want %v", s.TopDrinks, want)
	}
	if len(s.TopVenues) != 2 || s.TopVenues[0] != (venue{"hem-24", "Hem 24", 3}) || s.TopVenues[1] != (venue{"cafe-a", "Cafe A", 1}) {
		t.Fatalf("venues %v", s.TopVenues)
	}
}

func TestHistoryIsSettledMeetupsNewestFirstOnTheVietnamClock(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.venue("hem-24", "Hem 24")
	e.venue("cafe-a", "Cafe A")
	for _, k := range []struct{ id, at, venue string }{
		{"m-older", "2026-12-19T19:00:00+07:00", "cafe-a"}, {"m-newer", sat, "hem-24"}, {"m-late", late, "hem-24"}, {"m-admin", "2026-12-20T10:00:00+07:00", "hem-24"},
	} {
		e.meetup(k.id, "settled", "Lan", k.venue, k.at, 850000)
		e.person(k.id, "Lan", true, 0)
		e.person(k.id, "Mai", true, 0)
	}
	// The admin set this one settled while a share stays unticked.
	e.person("m-admin", "Khanh", false, 20000)
	e.meetup("m-collecting", "polling", "Lan", "", "", 0)
	e.person("m-collecting", "Lan", false, 0)
	s := e.stats(c)
	var ids []string
	for _, h := range s.History {
		ids = append(ids, h.Meetup)
	}
	if got := strings.Join(ids, ","); got != "m-late,m-newer,m-admin,m-older" {
		t.Fatalf("history order %s", got)
	}
	first := s.History[0]
	if first.Date != late || first.Title != "T m-late" || first.Venue != "hem-24" || first.VenueName != "Hem 24" ||
		first.PeopleCount != 2 || first.BillTotal != 850000 || first.StillOweCount != 0 {
		t.Fatalf("first row %+v", first)
	}
	if admin := s.History[2]; admin.PeopleCount != 3 || admin.StillOweCount != 1 {
		t.Fatalf("admin row %+v", admin)
	}
	if s.Figures.Meetups != 4 {
		t.Fatalf("figures %+v", s.Figures)
	}
}

func TestEachOrganizerSeesOnlyTheirOwnFigures(t *testing.T) {
	e := newEnv(t)
	lan, mai := e.account("Lan"), e.account("Mai")
	e.venue("hem-24", "Hem 24")
	for i := 1; i <= 2; i++ {
		id := fmt.Sprintf("m-lan-%d", i)
		e.meetup(id, "settled", "Lan", "hem-24", sat, 1000)
		e.person(id, "Lan", true, 0)
	}
	e.meetup("m-mai", "settled", "Mai", "hem-24", sat, 1000)
	e.person("m-mai", "Mai", true, 0)
	if s := e.stats(lan); s.Person != "Lan" || s.Figures.Meetups != 2 {
		t.Fatalf("Lan sees %+v", s.Figures)
	}
	s := e.stats(mai)
	if s.Person != "Mai" || s.Figures.Meetups != 1 || len(s.History) != 1 || s.History[0].Meetup != "m-mai" {
		t.Fatalf("Mai sees %+v", s)
	}
}

func TestTheBodyHoldsNothingOfAnotherPerson(t *testing.T) {
	e := newEnv(t)
	lan := e.account("Lan")
	e.account("Khanh")
	e.venue("hem-24", "Hem 24")
	e.meetup("m-fri", "orders-locked", "Lan", "hem-24", fri, 100000)
	e.person("m-fri", "Lan", false, 65000)
	khanh := e.person("m-fri", "Khanh", false, 35000)
	e.free("m-fri", khanh, "peanut-allergy-HAB", fri)
	e.meetup("m-private", "orders-locked", "Mai", "hem-24", fri, 200000)
	e.person("m-private", "Mai", false, 123000)
	e.person("m-private", "Khanh", false, 77000)
	r := e.get("/v1/habits", lan)
	if r.Code != 200 {
		t.Fatalf("status %d: %s", r.Code, r.Body)
	}
	body := r.Body.String()
	for _, banned := range []string{"peanut-allergy-HAB", "0123456789", "T m-private", "77000", "123000", "dietary", "edit_token", "bank"} {
		if strings.Contains(body, banned) {
			t.Fatalf("the body holds %q: %s", banned, body)
		}
	}
	if !strings.Contains(body, `"person":"Khanh"`) || !strings.Contains(body, `"amount":35000`) {
		t.Fatalf("Khanh's own share on Lan's meetup is missing: %s", body)
	}
}

func TestCredentialsAndQuery(t *testing.T) {
	e := newEnv(t)
	lan := e.account("Lan")
	e.venue("hem-24", "Hem 24")
	e.meetup("m-1", "settled", "Lan", "hem-24", sat, 1000)
	e.person("m-1", "lan ", true, 0)
	guest := strings.Repeat("A", 43)
	for _, k := range []struct {
		name, path string
		cookie     *http.Cookie
		headers    []string
		status     int
		code       string
		detail     string
		field      string
	}{
		{"no session", "/v1/habits", nil, nil, 401, apikit.CodeUnauth, "", ""},
		{"a dead cookie", "/v1/habits", &http.Cookie{Name: auth.CookieName, Value: strings.Repeat("B", 43)}, nil, 401, apikit.CodeUnauth, "", ""},
		{"a guest token", "/v1/habits", nil, []string{"X-Edit-Token", guest}, 403, apikit.CodeDenied, "", ""},
		{"another person", "/v1/habits?person=Khanh", lan, nil, 403, apikit.CodeDenied, "", ""},
		{"an empty person", "/v1/habits?person=", lan, nil, 403, apikit.CodeDenied, "", ""},
		{"sixty characters that are not hers", "/v1/habits?person=" + strings.Repeat("b", 60), lan, nil, 403, apikit.CodeDenied, "", ""},
		{"sixty-one characters", "/v1/habits?person=" + strings.Repeat("a", 61), lan, nil, 422, apikit.CodeValidation, "TOO_LONG", "person"},
		{"an undefined parameter", "/v1/habits?sort=asc", lan, nil, 422, apikit.CodeValidation, "UNKNOWN_PARAMETER", "sort"},
		{"person twice", "/v1/habits?person=Lan&person=Lan", lan, nil, 422, apikit.CodeValidation, "INVALID_FORMAT", "person"},
		{"her own name by its key", "/v1/habits?person=%20LAN%20", lan, nil, 200, "", "", ""},
		{"no person", "/v1/habits", lan, nil, 200, "", "", ""},
	} {
		t.Run(k.name, func(t *testing.T) {
			r := e.get(k.path, k.cookie, k.headers...)
			if r.Code != k.status {
				t.Fatalf("status %d, want %d: %s", r.Code, k.status, r.Body)
			}
			if k.code == "" {
				var s Stats
				if err := json.Unmarshal(r.Body.Bytes(), &s); err != nil || s.Person != "Lan" || s.Figures.Meetups != 1 {
					t.Fatalf("answer %s (%v)", r.Body, err)
				}
				return
			}
			if code, detail, field := r.errorCode(); code != k.code || detail != k.detail || field != k.field {
				t.Fatalf("error %s/%s/%s: %s", code, detail, field, r.Body)
			}
			if strings.Contains(r.Body.String(), `"figures"`) {
				t.Fatalf("a statistic in a refusal: %s", r.Body)
			}
		})
	}
}

func TestTheDatabaseGoneIs503(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.pool.Close()
	r := e.get("/v1/habits", c)
	if code, _, _ := r.errorCode(); r.Code != 503 || code != apikit.CodeUnavailable {
		t.Fatalf("status %d %s", r.Code, r.Body)
	}
}

func TestAFailedQueryIs500WithNothingInternalInTheAnswer(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.exec(`ALTER TABLE meetup_people RENAME TO meetup_people_gone`)
	r := e.get("/v1/habits", c)
	if code, _, _ := r.errorCode(); r.Code != 500 || code != apikit.CodeInternal {
		t.Fatalf("status %d %s", r.Code, r.Body)
	}
	for _, leak := range []string{"meetup_people", "SQLSTATE", "relation"} {
		if strings.Contains(r.Body.String(), leak) {
			t.Fatalf("the answer leaks %q: %s", leak, r.Body)
		}
	}
	if !strings.Contains(r.Body.String(), `"request_id"`) {
		t.Fatalf("no request id: %s", r.Body)
	}
}

func TestTheModuleOnlyReads(t *testing.T) {
	for _, q := range []string{qAccount, qFigures, qOwe, qOwed, qOweSum, qOwedSum, qGrid, qDrinks, qVenues, qHistory} {
		up := strings.ToUpper(q)
		for _, w := range []string{"INSERT ", "UPDATE ", "DELETE ", "FOR UPDATE"} {
			if strings.Contains(up, w) {
				t.Fatalf("a statement writes or locks (%s): %s", w, q)
			}
		}
	}
}
