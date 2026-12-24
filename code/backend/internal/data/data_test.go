package data_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/data"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/db"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/ratelimit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/upload"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/migrations"
)

const (
	acctA = "11111111-1111-1111-1111-111111111111"
	acctB = "22222222-2222-2222-2222-222222222222"
)

// fakeCreds stands in for the admin and auth stories: a header says who is asking.
type fakeCreds struct{}

func (fakeCreds) IsAdmin(r *http.Request) (bool, error) { return r.Header.Get("X-Test-Admin") == "1", nil }
func (fakeCreds) Account(r *http.Request) (string, bool, error) {
	id := r.Header.Get("X-Test-Account")
	return id, id != "", nil
}

type fixture struct {
	pool *pgxpool.Pool
	h    http.Handler
}

var (
	admin = []string{"X-Test-Admin", "1"}
	orgA  = []string{"X-Test-Account", acctA}
	orgB  = []string{"X-Test-Account", acctB}
)

// newFixture applies the migrations to a schema of its own, so packages can
// test at once, and serves the data routes over it.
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
	schema := pgx.Identifier{"data_" + hex.EncodeToString(salt[:])}.Sanitize()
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
	mux := http.NewServeMux()
	data.Register(mux, data.Deps{
		Pool: pool, Creds: fakeCreds{}, Adds: ratelimit.New(20, time.Hour),
		Upload: upload.Store{Dir: t.TempDir()},
	})
	return &fixture{pool: pool, h: apikit.RequestID(apikit.PathGuard(mux))}
}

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

// do sends a request; body is a JSON string, a value to encode, or nil. hdr is
// header names and values in turn.
func (f *fixture) do(t *testing.T, method, path string, body any, hdr ...[]string) reply {
	t.Helper()
	var rd io.Reader
	switch v := body.(type) {
	case nil:
	case string:
		rd = strings.NewReader(v)
	default:
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, h := range hdr {
		for i := 0; i+1 < len(h); i += 2 {
			req.Header.Set(h[i], h[i+1])
		}
	}
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	out := reply{code: rec.Code, header: rec.Header()}
	if rec.Body.Len() > 0 {
		_ = json.Unmarshal(rec.Body.Bytes(), &out.body)
	}
	return out
}

func (f *fixture) get(t *testing.T, path string, hdr ...[]string) reply {
	t.Helper()
	return f.do(t, http.MethodGet, path, nil, hdr...)
}

func q(kv ...string) string {
	v := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		v.Add(kv[i], kv[i+1])
	}
	return "?" + v.Encode()
}

func (r reply) items() []map[string]any {
	var out []map[string]any
	list, _ := r.body["items"].([]any)
	for _, e := range list {
		m, _ := e.(map[string]any)
		out = append(out, m)
	}
	return out
}

func (r reply) ids() []string {
	var out []string
	for _, m := range r.items() {
		out = append(out, m["id"].(string))
	}
	return out
}

func (r reply) total() int { n, _ := r.body["total"].(float64); return int(n) }

// problem reports whether the error carries a detail naming field with code.
func (r reply) problem(field, code string) bool {
	e, _ := r.body["error"].(map[string]any)
	list, _ := e["details"].([]any)
	for _, d := range list {
		m, _ := d.(map[string]any)
		name, _ := m["field"].(string)
		if name == field && m["code"] == code {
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

func want(t *testing.T, r reply, code int) {
	t.Helper()
	if r.code != code {
		t.Fatalf("status %d, want %d: %v", r.code, code, r.body)
	}
}

// realMeetups makes two organizers' meetups the way the meetups story will:
// real-b is organizer B's, with a bill, two people, one answer and one order each.
func (f *fixture) realMeetups(t *testing.T) {
	t.Helper()
	f.exec(t, `INSERT INTO meetups (id, code, account_id, title, source, position, bill_total) VALUES
		('real-b', 'real-b-1111', $1, 'B meetup', 'app', 100, 50000),
		('real-a', 'real-a-2222', $2, 'A meetup', 'app', 101, 0)`, acctB, acctA)
	f.exec(t, `INSERT INTO meetup_slots (meetup_id, starts_at, position) VALUES ('real-b', '2026-12-30T10:00:00+07:00', 1)`)
	f.exec(t, `INSERT INTO meetup_people (meetup_id, name, position, edit_token_hash) VALUES
		('real-b', 'Khanh', 1, sha256('khanh-token'::bytea)), ('real-b', 'Mai', 2, NULL)`)
	f.exec(t, `INSERT INTO responses (id, meetup_id, person_id, dietary, position)
		SELECT 'resp-' || lower(name), meetup_id, id, 'No peanuts', 100 FROM meetup_people WHERE meetup_id = 'real-b'`)
	f.exec(t, `INSERT INTO orders (id, meetup_id, person_id, menu_item_id, price, position)
		SELECT 'ord-' || lower(name), meetup_id, id, 'h24-1', 35000, 100 FROM meetup_people WHERE meetup_id = 'real-b'`)
}

func TestSeedMatchesTheFiles(t *testing.T) {
	f := newFixture(t)
	for table, n := range map[string]int{"venues": 5, "menu_items": 30, "drinks": 9, "meetups": 9, "responses": 18, "orders": 25} {
		if got := f.count(t, "SELECT count(*) FROM "+table); got != n {
			t.Errorf("%s: %d rows, want %d", table, got, n)
		}
	}
	venues := f.get(t, "/v1/venues"+q("limit", "100"))
	want(t, venues, 200)
	got := strings.Join(venues.ids(), ",")
	if got != "hem-24,quan-cay-me,san-thuong-chin,tra-nha-may,ban-dai" || venues.total() != 5 {
		t.Fatalf("venues in file order: %s total %d", got, venues.total())
	}
	hem := venues.items()[0]
	if hem["name"] != "Hẻm 24" || hem["kind"] != "Specialty coffee" || hem["group_max"] != float64(8) ||
		hem["image_back"] != "/images/venues-hem-24-back.webp" || len(hem["good_for"].([]any)) != 3 {
		t.Errorf("hem-24 changed in the seed: %v", hem)
	}
	if _, ok := hem["_source"]; ok {
		t.Error("a visitor reads _source")
	}
	if hem["drinks_from"] != float64(35000) {
		t.Errorf("drinks_from %v, want 35000", hem["drinks_from"])
	}
	item := f.get(t, "/v1/menu_items/h24-4")
	if item.body["price"] != float64(55000) || item.body["size_up"] != float64(0) {
		t.Errorf("h24-4: %v", item.body)
	}
	drinks := f.get(t, "/v1/drinks"+q("limit", "100"))
	if drinks.ids()[0] != "d-ca-phe-sua-da" || drinks.ids()[8] != "d-cappuccino" {
		t.Errorf("drinks out of file order: %v", drinks.ids())
	}
	sat := f.get(t, "/v1/meetups/m-sat")
	want(t, sat, 200)
	if sat.body["code"] != "sat-4k7x" || len(sat.body["slots"].([]any)) != 4 || len(sat.body["people"].([]any)) != 6 {
		t.Errorf("m-sat: %v", sat.body)
	}
	if _, ok := sat.body["final_slot"]; ok {
		t.Error("a polling meetup carries final_slot")
	}
	if n := f.count(t, `SELECT count(*) FROM (SELECT m.id FROM meetups m JOIN meetup_people p ON p.meetup_id = m.id
		WHERE m.bill_total > 0 GROUP BY m.id, m.bill_total HAVING sum(p.share_amount) <> m.bill_total) x`); n != 0 {
		t.Errorf("%d seeded meetups whose shares do not add up to the bill", n)
	}
}

func TestListParameters(t *testing.T) {
	f := newFixture(t)
	menu := f.get(t, "/v1/menu_items")
	if len(menu.items()) != 12 || menu.total() != 30 || menu.body["page"] != float64(1) || menu.body["limit"] != float64(12) {
		t.Fatalf("first page: %d items of %d", len(menu.items()), menu.total())
	}
	if p3 := f.get(t, "/v1/menu_items"+q("page", "3")); len(p3.items()) != 6 {
		t.Errorf("page 3 holds %d", len(p3.items()))
	}
	if far := f.get(t, "/v1/menu_items"+q("page", "99")); len(far.items()) != 0 || far.total() != 30 {
		t.Errorf("page 99: %d items, total %d", len(far.items()), far.total())
	}
	if big := f.get(t, "/v1/menu_items"+q("limit", "1000")); big.body["limit"] != float64(100) || len(big.items()) != 30 {
		t.Errorf("limit=1000 answered %v with %d items", big.body["limit"], len(big.items()))
	}
	if one := f.get(t, "/v1/menu_items"+q("venue", "hem-24", "limit", "1")); len(one.items()) != 1 || one.total() != 6 {
		t.Errorf("venue filter: %d items, total %d", len(one.items()), one.total())
	}
	if two := f.get(t, "/v1/venues"+q("kind", "Rooftop", "kind", "Tea house")); two.total() != 2 {
		t.Errorf("repeated kind: total %d", two.total())
	}
	if all := f.get(t, "/v1/venues"+q("kind", "")); all.total() != 5 {
		t.Errorf("empty kind: total %d", all.total())
	}
	want49 := f.count(t, "SELECT count(*) FROM menu_items WHERE price BETWEEN 40000 AND 49000")
	if r := f.get(t, "/v1/menu_items"+q("price_from", "40000", "price_to", "49000", "limit", "100")); r.total() != want49 || want49 == 0 {
		t.Errorf("price range: total %d, want %d", r.total(), want49)
	}
	for _, c := range []struct {
		name, path, id string
		in             bool
	}{
		{"accents folded", "/v1/menu_items" + q("q", "ca phe muoi"), "stc-1", true},
		{"accents typed", "/v1/menu_items" + q("q", "CÀ PHÊ MUỐI"), "stc-1", true},
		{"decomposed accents", "/v1/menu_items" + q("q", "Cà phê muối"), "stc-1", true},
		{"all words", "/v1/menu_items" + q("q", "ca phe muoi"), "h24-1", false},
		{"search names the field", "/v1/venues" + q("q", "district 3", "search", "name"), "hem-24", false},
		{"every text field", "/v1/venues" + q("q", "district 3"), "hem-24", true},
		{"percent is a character", "/v1/venues" + q("q", "%"), "hem-24", false},
	} {
		r := f.get(t, c.path)
		want(t, r, 200)
		if has := strings.Contains(strings.Join(r.ids(), ","), c.id); has != c.in {
			t.Errorf("%s: %s in %v = %v", c.name, c.id, r.ids(), has)
		}
	}
	if r := f.get(t, "/v1/venues"+q("sort", "-group_max")); r.ids()[0] != "quan-cay-me" {
		t.Errorf("-group_max starts with %v", r.ids())
	}
	if r := f.get(t, "/v1/venues"+q("sort", "group_max")); r.ids()[0] != "hem-24" && r.ids()[0] != "tra-nha-may" {
		t.Errorf("group_max starts with %v", r.ids())
	}
	if r := f.get(t, "/v1/venues"+q("q", "zzzqqxx")); r.code != 200 || len(r.items()) != 0 || r.total() != 0 {
		t.Errorf("no match: %d %v", r.code, r.body)
	}
	for _, c := range []struct{ path, field, code string }{
		{"/v1/venues" + q("nofield", "1"), "nofield", "UNKNOWN_PARAMETER"},
		{"/v1/venues" + q("sort", "nofield"), "sort", "UNKNOWN_PARAMETER"},
		{"/v1/venues" + q("page", "0"), "page", "INVALID_FORMAT"},
		{"/v1/venues" + q("page", "abc"), "page", "INVALID_FORMAT"},
		{"/v1/venues" + q("limit", "-1"), "limit", "INVALID_FORMAT"},
		{"/v1/venues" + q("search", "seats", "q", "x"), "search", "UNKNOWN_PARAMETER"},
		{"/v1/venues" + q("good_for", "x"), "good_for", "NOT_ALLOWED"},
		{"/v1/venues" + q("kind_from", "x"), "kind_from", "NOT_ALLOWED"},
		{"/v1/venues" + q("seats", "many"), "seats", "INVALID_FORMAT"},
		{"/v1/venues" + q("drinks_from", "1"), "drinks_from", "UNKNOWN_PARAMETER"},
		{"/v1/meetups" + q("bill_total_from", "1"), "bill_total_from", "NOT_ALLOWED"},
		{"/v1/meetups" + q("sort", "-split_mode"), "sort", "NOT_ALLOWED"},
		{"/v1/responses" + q("dietary", "x"), "dietary", "NOT_ALLOWED"},
	} {
		r := f.get(t, c.path)
		if r.code != 422 || r.errCode() != "VALIDATION_FAILED" || !r.problem(c.field, c.code) {
			t.Errorf("%s: %d %v", c.path, r.code, r.body)
		}
	}
	if r := f.get(t, "/v1/venues/nope"); r.code != 404 || r.errCode() != "NOT_FOUND" || r.body["error"].(map[string]any)["request_id"] == "" {
		t.Errorf("unknown id: %d %v", r.code, r.body)
	}
	if r := f.get(t, "/v1/nothing"); r.code != 404 {
		t.Errorf("unknown collection: %d", r.code)
	}
	if r := f.get(t, "/v1/venues/hem-24"+q("x", "1")); r.code != 422 {
		t.Errorf("unknown parameter on one record: %d", r.code)
	}
}

func TestVisibility(t *testing.T) {
	f := newFixture(t)
	f.realMeetups(t)

	if r := f.get(t, "/v1/meetups/real-b"); r.code != 404 {
		t.Errorf("a real meetup to nobody: %d", r.code)
	}
	if r := f.get(t, "/v1/meetups/real-b", orgA); r.code != 404 {
		t.Errorf("a real meetup to another organizer: %d", r.code)
	}
	if r := f.get(t, "/v1/meetups/real-b"+q("code", "wrong-0000")); r.code != 404 {
		t.Errorf("a wrong code: %d", r.code)
	}
	pub := f.get(t, "/v1/meetups/real-b"+q("code", "real-b-1111"))
	want(t, pub, 200)
	for _, k := range []string{"bill_total", "ship", "discount", "tip", "split_mode", "paid", "reminder_channel", "_source"} {
		if _, ok := pub.body[k]; ok {
			t.Errorf("the invite code reveals %s", k)
		}
	}
	if pub.body["title"] != "B meetup" || len(pub.body["people"].([]any)) != 2 {
		t.Errorf("public meetup: %v", pub.body)
	}
	for name, who := range map[string][]string{"organizer B": orgB, "admin": admin} {
		r := f.get(t, "/v1/meetups/real-b", who)
		want(t, r, 200)
		if r.body["bill_total"] != float64(50000) || r.body["paid"] == nil || r.body["reminder_channel"] != "email" {
			t.Errorf("%s reads %v", name, r.body)
		}
	}
	list := f.get(t, "/v1/meetups"+q("limit", "100"), orgA)
	if list.total() != 10 || !strings.Contains(strings.Join(list.ids(), ","), "real-a") || strings.Contains(strings.Join(list.ids(), ","), "real-b") {
		t.Errorf("organizer A lists %v (total %d)", list.ids(), list.total())
	}
	if anon := f.get(t, "/v1/meetups"+q("limit", "100")); anon.total() != 9 {
		t.Errorf("a visitor lists %d meetups, want the 9 samples", anon.total())
	}
	if byCode := f.get(t, "/v1/meetups"+q("code", "real-b-1111")); byCode.total() != 1 || byCode.items()[0]["id"] != "real-b" {
		t.Errorf("list by code: %v", byCode.body)
	}

	sample := f.get(t, "/v1/responses/r-sat-3")
	want(t, sample, 200)
	if _, ok := sample.body["dietary"]; ok {
		t.Error("a visitor reads a sample response's dietary")
	}
	if r := f.get(t, "/v1/responses/r-sat-3", admin); r.body["dietary"] != "Lactose intolerant" {
		t.Errorf("admin reads %v", r.body)
	}
	if r := f.get(t, "/v1/orders"+q("meetup", "m-fri", "limit", "100")); r.total() != 6 || r.items()[0]["price"] == nil {
		t.Errorf("sample orders: %v", r.body)
	}
	for _, c := range []string{"/v1/orders", "/v1/responses"} {
		if r := f.get(t, c+q("meetup", "real-b")); r.code != 200 || r.total() != 0 || len(r.items()) != 0 {
			t.Errorf("%s of a real meetup to a visitor: %d %v", c, r.code, r.body)
		}
		if r := f.get(t, c+"/"+map[string]string{"/v1/orders": "ord-khanh", "/v1/responses": "resp-khanh"}[c]); r.code != 404 {
			t.Errorf("%s by id to a visitor: %d", c, r.code)
		}
	}
	mine := f.get(t, "/v1/responses"+q("meetup", "real-b"), []string{"X-Edit-Token", "khanh-token"})
	if mine.total() != 1 || mine.ids()[0] != "resp-khanh" || mine.items()[0]["dietary"] != "No peanuts" {
		t.Errorf("the token's own answer: %v", mine.body)
	}
	if r := f.get(t, "/v1/responses"+q("meetup", "real-b"), []string{"X-Edit-Token", "forged"}); r.total() != 0 {
		t.Errorf("a wrong token reads %d", r.total())
	}
	if r := f.get(t, "/v1/responses/resp-mai", orgB); r.body["dietary"] != "No peanuts" {
		t.Errorf("the organizer reads %v", r.body)
	}
	if r := f.get(t, "/v1/responses/resp-mai", orgA); r.code != 404 {
		t.Errorf("another organizer reads a response: %d", r.code)
	}
}

func TestOwnerWrites(t *testing.T) {
	f := newFixture(t)
	venue := map[string]any{"name": "Góc Phố", "area": "District 2", "kind": "Street stall", "tagline": "A corner", "good_for": []string{"Quick stops"}, "group_max": 6, "seats": 12}

	for _, who := range [][]string{nil, {"X-Edit-Token", "khanh-token"}} {
		if r := f.do(t, http.MethodPut, "/v1/venues/hem-24", map[string]any{"name": "x"}, who); r.code != 401 || r.errCode() != "UNAUTHENTICATED" {
			t.Errorf("PUT with no session: %d %v", r.code, r.body)
		}
	}
	if r := f.do(t, http.MethodPut, "/v1/venues/nope", venue); r.code != 401 {
		t.Errorf("PUT of an unknown id with no session: %d", r.code)
	}
	if r := f.do(t, http.MethodDelete, "/v1/venues/hem-24", nil); r.code != 401 {
		t.Errorf("DELETE with no session: %d", r.code)
	}
	if r := f.do(t, http.MethodPost, "/v1/venues", venue); r.code != 401 {
		t.Errorf("POST with no session: %d", r.code)
	}
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		path := "/v1/venues"
		if m != http.MethodPost {
			path += "/hem-24"
		}
		if r := f.do(t, m, path, venue, orgA); r.code != 403 || r.errCode() != "PERMISSION_DENIED" {
			t.Errorf("%s as an organizer: %d %v", m, r.code, r.body)
		}
	}
	if f.get(t, "/v1/venues/hem-24").body["tagline"] != "A narrow alley café with a slow-drip bar. Easy for six." {
		t.Fatal("a refused write changed hem-24")
	}

	created := f.do(t, http.MethodPost, "/v1/venues", venue, admin)
	want(t, created, 201)
	id := created.body["id"].(string)
	if created.header.Get("Location") != "/v1/venues/"+id || created.body["_source"] != "app" {
		t.Errorf("created: %v %v", created.header, created.body)
	}
	all := f.get(t, "/v1/venues"+q("limit", "100"))
	if all.ids()[5] != id || all.total() != 6 {
		t.Errorf("a new venue goes last: %v", all.ids())
	}
	before := f.get(t, "/v1/venues/hem-24")
	venue["tagline"] = "A new corner"
	time.Sleep(1100 * time.Millisecond) // updated_at is sent to the second
	put := f.do(t, http.MethodPut, "/v1/venues/"+id, venue, admin)
	want(t, put, 200)
	if put.body["tagline"] != "A new corner" || put.body["updated_at"].(string) <= created.body["updated_at"].(string) {
		t.Errorf("PUT: %v", put.body)
	}
	if first := f.get(t, "/v1/venues"+q("sort", "-updated_at")); first.ids()[0] != id {
		t.Errorf("-updated_at starts with %v", first.ids())
	}
	if after := f.get(t, "/v1/venues/hem-24"); after.body["updated_at"] != before.body["updated_at"] {
		t.Error("an untouched record moved")
	}
	if r := f.do(t, http.MethodPut, "/v1/venues/nope", venue, admin); r.code != 404 {
		t.Errorf("PUT of an unknown id: %d", r.code)
	}

	bad := map[string]any{"name": "Góc Phố", "colour": "red"}
	if r := f.do(t, http.MethodPut, "/v1/venues/"+id, bad, admin); r.code != 422 || !r.problem("colour", "UNKNOWN_FIELD") {
		t.Errorf("unknown field: %d %v", r.code, r.body)
	}
	for _, field := range []string{"updated_at", "id", "created_at"} {
		if r := f.do(t, http.MethodPut, "/v1/venues/"+id, map[string]any{"name": "x", field: "2000-01-01T00:00:00+07:00"}, admin); r.code != 422 || !r.problem(field, "NOT_ALLOWED") {
			t.Errorf("readonly %s: %d %v", field, r.code, r.body)
		}
	}
	long := f.do(t, http.MethodPut, "/v1/drinks/d-matcha", map[string]any{"name": strings.Repeat("a", 25)}, admin)
	if long.code != 422 || !long.problem("name", "TOO_LONG") || f.get(t, "/v1/drinks/d-matcha").body["name"] != "Matcha latte" {
		t.Errorf("a 25-character name: %d %v", long.code, long.body)
	}
	if r := f.do(t, http.MethodPost, "/v1/menu_items", map[string]any{"venue": "no-such-venue", "name": "Tea"}, admin); r.code != 422 || !r.problem("venue", "UNKNOWN_REFERENCE") {
		t.Errorf("menu item at a missing venue: %d %v", r.code, r.body)
	}
	if r := f.do(t, http.MethodPost, "/v1/menu_items", map[string]any{"venue": "hem-24"}, admin); r.code != 422 || !r.problem("name", "REQUIRED") {
		t.Errorf("menu item with no name: %d %v", r.code, r.body)
	}
	if r := f.do(t, http.MethodPost, "/v1/venues", "not json", admin); r.code != 400 || r.errCode() != "MALFORMED_REQUEST" {
		t.Errorf("not JSON: %d %v", r.code, r.body)
	}
	if n := f.count(t, "SELECT count(*) FROM menu_items"); n != 30 {
		t.Errorf("%d menu items after refused writes", n)
	}

	ref := f.do(t, http.MethodDelete, "/v1/venues/hem-24", nil, admin)
	if ref.code != 409 || !ref.problem("", "REFERENCED") || !strings.Contains(ref.body["error"].(map[string]any)["message"].(string), "menu_items") {
		t.Errorf("delete of a referenced venue: %d %v", ref.code, ref.body)
	}
	if r := f.do(t, http.MethodDelete, "/v1/venues/"+id, nil, admin); r.code != 204 {
		t.Errorf("DELETE: %d", r.code)
	}
	if r := f.get(t, "/v1/venues/"+id); r.code != 404 {
		t.Errorf("deleted venue: %d", r.code)
	}
	if r := f.do(t, http.MethodDelete, "/v1/venues/"+id, nil, admin); r.code != 404 {
		t.Errorf("DELETE twice: %d", r.code)
	}
}

func TestOwnerWritesAMeetup(t *testing.T) {
	f := newFixture(t)
	slots := []string{"2026-12-30T10:00:00+07:00", "2026-12-31T15:00:00+07:00"}
	body := map[string]any{
		"title": "Tết catch-up", "organizer": "Linh", "payer": "Linh", "slots": slots,
		"candidate_venues": []string{"hem-24"}, "people": []string{"Linh", "Khoa"}, "paid": []string{"khoa"},
	}
	created := f.do(t, http.MethodPost, "/v1/meetups", body, admin)
	want(t, created, 201)
	id := created.body["id"].(string)
	code := created.body["code"].(string)
	if !strings.HasPrefix(code, "tet-catch-up-") || created.body["status"] != "polling" || created.body["paid"].([]any)[0] != "Khoa" {
		t.Errorf("created meetup: %v", created.body)
	}
	khoa := f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1 AND has_paid", id)
	if khoa != 1 {
		t.Errorf("%d people ticked paid", khoa)
	}
	var khoaID string
	if err := f.pool.QueryRow(context.Background(), "SELECT id::text FROM meetup_people WHERE meetup_id = $1 AND name = 'Khoa'", id).Scan(&khoaID); err != nil {
		t.Fatal(err)
	}
	f.exec(t, "UPDATE meetup_people SET edit_token_hash = sha256('t'::bytea) WHERE id::text = $1", khoaID)

	body["people"] = []string{"Khoa", "Bảo"}
	body["paid"] = []string{}
	body["slots"] = []string{slots[1], "2026-12-29T09:00:00+07:00"}
	body["status"] = "scheduled"
	body["final_slot"] = slots[1]
	body["venue"] = "hem-24"
	put := f.do(t, http.MethodPut, "/v1/meetups/"+id, body, admin)
	want(t, put, 200)
	if got := put.body["people"].([]any); got[0] != "Khoa" || got[1] != "Bảo" || put.body["code"] != code {
		t.Errorf("replaced meetup: %v", put.body)
	}
	if put.body["slots"].([]any)[0] != slots[1] || put.body["final_slot"] != slots[1] || put.body["venue"] != "hem-24" {
		t.Errorf("replaced slots: %v", put.body)
	}
	if n := f.count(t, "SELECT count(*) FROM meetup_people WHERE id::text = $1 AND edit_token_hash IS NOT NULL", khoaID); n != 1 {
		t.Error("a name that stays lost its row and edit token")
	}
	if n := f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1 AND name = 'Linh'", id); n != 0 {
		t.Error("a name that went is still there")
	}

	body["final_slot"] = "2030-01-01T00:00:00+07:00"
	if r := f.do(t, http.MethodPut, "/v1/meetups/"+id, body, admin); r.code != 422 || !r.problem("final_slot", "NOT_IN_MEETUP") {
		t.Errorf("a locked time that is not a slot: %d %v", r.code, r.body)
	}
	delete(body, "venue")
	body["final_slot"] = slots[1]
	if r := f.do(t, http.MethodPut, "/v1/meetups/"+id, body, admin); r.code != 422 || !r.problem("venue", "REQUIRED") {
		t.Errorf("a scheduled meetup with no venue: %d %v", r.code, r.body)
	}
	body["paid"] = []string{"Nobody"}
	body["venue"] = "hem-24"
	if r := f.do(t, http.MethodPut, "/v1/meetups/"+id, body, admin); r.code != 422 || !r.problem("paid", "NOT_IN_MEETUP") {
		t.Errorf("paid by a stranger: %d %v", r.code, r.body)
	}
	if r := f.do(t, http.MethodDelete, "/v1/venues/hem-24", nil, admin); r.code != 409 {
		t.Errorf("a venue a meetup uses was deleted: %d", r.code)
	}
	if r := f.do(t, http.MethodDelete, "/v1/meetups/"+id, nil, admin); r.code != 204 {
		t.Errorf("DELETE meetup: %d", r.code)
	}
	if n := f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1", id); n != 0 {
		t.Error("people outlived their meetup")
	}
}

func cart(person string, lines int) map[string]any {
	items := make([]map[string]any, lines)
	for i := range items {
		items[i] = map[string]any{"item": "h24-1", "size": "L", "sugar": 30, "ice": "less", "note": "n", "qty": 1, "price": 1, "id": "mine"}
	}
	return map[string]any{"meetup": "m-sat", "person": person, "lines": items, "price": 5}
}

func TestPublicAdds(t *testing.T) {
	f := newFixture(t)

	answer := map[string]any{"meetup": "m-sat", "name": "Khanh", "free_slots": []string{"2026-12-26T15:00:00+07:00"}, "area": "District 3", "budget": "40-60",
		"favourite": "Bạc xỉu", "dietary": "No nuts", "rsvp": "going", "id": "mine", "_source": "owner", "updated_at": "2000-01-01T00:00:00+07:00"}
	r := f.do(t, http.MethodPost, "/v1/responses", answer)
	want(t, r, 201)
	if r.body["rsvp"] != "pending" || r.body["id"] == "mine" || r.body["name"] != "Khanh" || r.body["dietary"] != "No nuts" || r.header.Get("Location") == "" {
		t.Errorf("answer: %v", r.body)
	}
	if _, ok := r.body["_source"]; ok {
		t.Error("a visitor is shown _source")
	}
	if f.count(t, "SELECT count(*) FROM responses WHERE source = 'app' AND rsvp = 'pending'") != 1 || f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = 'm-sat' AND name = 'Khanh'") != 1 {
		t.Error("the answer or its person row is missing")
	}
	if dup := f.do(t, http.MethodPost, "/v1/responses", answer); dup.code != 409 || !dup.problem("name", "NAME_TAKEN") {
		t.Errorf("the same name twice: %d %v", dup.code, dup.body)
	}
	answer["name"] = "Mai"
	answer["colour"] = "red"
	if r := f.do(t, http.MethodPost, "/v1/responses", answer); r.code != 400 || !r.problem("colour", "UNKNOWN_FIELD") {
		t.Errorf("an unknown field: %d %v", r.code, r.body)
	}
	delete(answer, "colour")
	answer["free_slots"] = []string{"2031-01-01T00:00:00+07:00"}
	if r := f.do(t, http.MethodPost, "/v1/responses", answer); r.code != 422 || !r.problem("free_slots", "NOT_IN_MEETUP") {
		t.Errorf("a time that is not the meetup's: %d %v", r.code, r.body)
	}
	answer["free_slots"] = []string{}
	answer["meetup"] = "no-such"
	if r := f.do(t, http.MethodPost, "/v1/responses", answer); r.code != 422 || !r.problem("meetup", "UNKNOWN_REFERENCE") {
		t.Errorf("an unknown meetup: %d %v", r.code, r.body)
	}
	if n := f.count(t, "SELECT count(*) FROM responses"); n != 19 {
		t.Errorf("%d responses after refused adds", n)
	}

	for _, c := range []struct{ path string }{{"/v1/venues"}, {"/v1/meetups"}, {"/v1/menu_items"}, {"/v1/drinks"}} {
		if r := f.do(t, http.MethodPost, c.path, map[string]any{"name": "x"}); r.code != 401 {
			t.Errorf("POST %s with no session: %d", c.path, r.code)
		}
	}
	if r := f.do(t, http.MethodPut, "/v1/responses/r-sat-1", map[string]any{"meetup": "m-sat", "name": "Linh"}, []string{"X-Edit-Token", "x"}); r.code != 401 {
		t.Errorf("PUT of a response with a token: %d", r.code)
	}

	order := f.do(t, http.MethodPost, "/v1/orders", cart("Khanh", 3))
	want(t, order, 201)
	lines := order.items()
	if len(lines) != 3 || lines[0]["price"] != float64(45000) || lines[0]["id"] == "mine" || lines[0]["person"] != "Khanh" || lines[0]["size"] != "L" {
		t.Errorf("order lines: %v", order.body)
	}
	if flat := f.do(t, http.MethodPost, "/v1/orders", map[string]any{"meetup": "m-sat", "person": "Khanh", "item": "h24-1"}); flat.code != 422 || !flat.problem("lines", "REQUIRED") {
		t.Errorf("a visitor's flat order: %d %v", flat.code, flat.body)
	}
	noL := cart("Khanh", 1)
	noL["lines"].([]map[string]any)[0]["item"] = "h24-4"
	if r := f.do(t, http.MethodPost, "/v1/orders", noL); r.code != 422 || !r.problem("lines[0].size", "NOT_ALLOWED") {
		t.Errorf("size L of a drink with none: %d %v", r.code, r.body)
	}
	missing := cart("Khanh", 2)
	missing["lines"].([]map[string]any)[1]["item"] = "no-such-item"
	if r := f.do(t, http.MethodPost, "/v1/orders", missing); r.code != 422 || !r.problem("lines[1].item", "UNKNOWN_REFERENCE") {
		t.Errorf("an unknown drink: %d %v", r.code, r.body)
	}
	if n := f.count(t, "SELECT count(*) FROM orders WHERE source = 'app'"); n != 3 {
		t.Errorf("%d app orders: a cart with one bad line stored some of it", n)
	}
	odd := cart("Khanh", 1)
	odd["lines"].([]map[string]any)[0]["flavour"] = "x"
	if r := f.do(t, http.MethodPost, "/v1/orders", odd); r.code != 400 || !r.problem("lines[0].flavour", "UNKNOWN_FIELD") {
		t.Errorf("an unknown line field: %d %v", r.code, r.body)
	}
}

// The allowance counts requests, not records: a cart of three is one, a
// request refused before the store is none, the owner is never counted.
func TestAddAllowance(t *testing.T) {
	f := newFixture(t)
	if r := f.do(t, http.MethodPost, "/v1/orders", cart("Khanh", 21)); r.code != 422 || !r.problem("lines", "TOO_MANY") {
		t.Fatalf("21 lines: %d %v", r.code, r.body)
	}
	if n := f.count(t, "SELECT count(*) FROM orders WHERE source = 'app'"); n != 0 {
		t.Fatalf("%d lines stored from a refused cart", n)
	}
	for range 19 {
		want(t, f.do(t, http.MethodPost, "/v1/orders", cart("Khanh", 1)), 201)
	}
	want(t, f.do(t, http.MethodPost, "/v1/orders", cart("Khanh", 3)), 201) // the 20th add request, three lines
	over := f.do(t, http.MethodPost, "/v1/orders", cart("Khanh", 1))
	if over.code != 429 || over.errCode() != "RATE_LIMITED" || over.header.Get("Retry-After") == "" {
		t.Fatalf("the 21st add: %d %v", over.code, over.body)
	}
	if n := f.count(t, "SELECT count(*) FROM orders WHERE source = 'app'"); n != 22 {
		t.Errorf("%d lines stored, want 22", n)
	}
	if r := f.do(t, http.MethodPost, "/v1/responses", map[string]any{"meetup": "m-sat", "name": "Late"}); r.code != 429 {
		t.Errorf("the allowance is shared by responses: %d", r.code)
	}
	if r := f.do(t, http.MethodPost, "/v1/orders", cart("Khanh", 1), []string{"X-Forwarded-For", "9.9.9.9"}); r.code != 201 {
		t.Errorf("another address: %d", r.code)
	}
	for range 25 {
		want(t, f.do(t, http.MethodPost, "/v1/orders", cart("Owner", 1), admin), 201)
	}
	flat := map[string]any{"meetup": "m-sat", "person": "Owner", "item": "h24-1", "size": "L", "price": 1}
	if r := f.do(t, http.MethodPost, "/v1/orders", flat, admin); r.code != 422 || !r.problem("price", "NOT_ALLOWED") {
		t.Errorf("an owner's flat order with a price: %d %v", r.code, r.body)
	}
	delete(flat, "price")
	flatOrder := f.do(t, http.MethodPost, "/v1/orders", flat, admin)
	want(t, flatOrder, 201)
	if flatOrder.body["price"] != float64(45000) {
		t.Errorf("the owner's flat order is priced %v", flatOrder.body["price"])
	}
	id := flatOrder.body["id"].(string)
	flat["item"] = "h24-2"
	flat["size"] = "M"
	if r := f.do(t, http.MethodPut, "/v1/orders/"+id, flat, admin); r.code != 200 || r.body["price"] != float64(39000) {
		t.Errorf("changing the drink re-prices: %d %v", r.code, r.body)
	}
	f.exec(t, "UPDATE menu_items SET price = 99000 WHERE id = 'h24-2'")
	flat["note"] = "less sweet"
	if r := f.do(t, http.MethodPut, "/v1/orders/"+id, flat, admin); r.code != 200 || r.body["price"] != float64(39000) {
		t.Errorf("a menu change re-priced a stored line: %d %v", r.code, r.body)
	}
}

func TestUpload(t *testing.T) {
	f := newFixture(t)
	var pic bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	img.Set(1, 1, color.RGBA{R: 255, A: 255})
	if err := png.Encode(&pic, img); err != nil {
		t.Fatal(err)
	}
	send := func(content []byte, hdr ...[]string) reply {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		part, err := mw.CreateFormFile("file", "IMG_0001.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatal(err)
		}
		if err := mw.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/v1/uploads", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		for _, h := range hdr {
			req.Header.Set(h[0], h[1])
		}
		rec := httptest.NewRecorder()
		f.h.ServeHTTP(rec, req)
		out := reply{code: rec.Code, header: rec.Header()}
		_ = json.Unmarshal(rec.Body.Bytes(), &out.body)
		return out
	}
	if r := send(pic.Bytes()); r.code != 401 {
		t.Errorf("upload with no session: %d", r.code)
	}
	if r := send(pic.Bytes(), orgA); r.code != 403 {
		t.Errorf("upload as an organizer: %d", r.code)
	}
	ok := send(pic.Bytes(), admin)
	want(t, ok, 201)
	loc, _ := ok.body["url"].(string)
	if !strings.HasPrefix(loc, "/api/v1/files/") || !strings.HasSuffix(loc, ".webp") {
		t.Fatalf("url %q", loc)
	}
	served := httptest.NewRecorder()
	f.h.ServeHTTP(served, httptest.NewRequest(http.MethodGet, strings.TrimPrefix(loc, "/api"), nil))
	if served.Code != 200 || served.Header().Get("Content-Type") != "image/webp" || served.Body.Len() == 0 {
		t.Errorf("the url answers %d %s", served.Code, served.Header().Get("Content-Type"))
	}
	if r := send([]byte("not a picture"), admin); r.code != 422 || !r.problem("file", "INVALID_FORMAT") {
		t.Errorf("a text file: %d %v", r.code, r.body)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/uploads", strings.NewReader("x"))
	req.Header.Set("X-Test-Admin", "1")
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	if rec.Code != 422 {
		t.Errorf("no file: %d", rec.Code)
	}
	if f.get(t, "/v1/venues/hem-24").body["image"] != "/images/venues-hem-24.webp" {
		t.Error("a seeded picture lost its /images path")
	}
}

func TestClosedDatabaseIsUnavailable(t *testing.T) {
	f := newFixture(t)
	f.pool.Close()
	if r := f.get(t, "/v1/venues"); r.code != 503 || r.errCode() != "UNAVAILABLE" {
		t.Errorf("a closed pool: %d %v", r.code, r.body)
	}
}
