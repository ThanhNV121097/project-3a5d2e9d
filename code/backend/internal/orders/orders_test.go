package orders

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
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
	m1    = "m-ord"
)

type fakeCreds struct{}

func (fakeCreds) Account(r *http.Request) (string, bool, error) {
	id := r.Header.Get("X-Test-Account")
	return id, id != "", nil
}

func (fakeCreds) IsAdmin(r *http.Request) (bool, error) { return r.Header.Get("X-Test-Admin") == "1", nil }

type fixture struct {
	pool      *pgxpool.Pool
	h         http.Handler
	fault     func() error
	afterLock func() error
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
	schema := pgx.Identifier{"ord_" + hex.EncodeToString(salt[:])}.Sanitize()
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
	f.exec(t, `INSERT INTO menu_items (id, venue_id, name, price, size_up, position) VALUES
		('t-a', 'hem-24', 'Test A', 40000, 10000, 9001), ('t-b', 'hem-24', 'Test B', 35000, 0, 9002)`)
	f.exec(t, `INSERT INTO menu_items (id, venue_id, name, price, size_up, position)
		SELECT 't-other', id, 'Elsewhere', 20000, 0, 9003 FROM venues WHERE id <> 'hem-24' LIMIT 1`)
	f.meetup(t, m1, "scheduled")

	adds := ratelimit.New(20, time.Hour)
	mux := http.NewServeMux()
	deps := orders2Deps(pool, adds, func() error {
		if f.fault != nil {
			return f.fault()
		}
		return nil
	})
	deps.AfterLock = func(context.Context, pgx.Tx, string, time.Time) error {
		if f.afterLock != nil {
			return f.afterLock()
		}
		return nil
	}
	meetupDeps := meetups.Deps{Pool: pool, Sessions: fakeCreds{}, Admin: fakeCreds{}, Adds: adds}
	data.Register(mux, data.Deps{Pool: pool, Creds: fakeCreds{}, Adds: adds,
		GuestAdd: meetups.AddResponse(meetupDeps), GuestOrder: Add(deps)})
	meetups.Register(mux, meetupDeps)
	Register(mux, deps)
	f.h = apikit.RequestID(apikit.PathGuard(mux))
	return f
}

func orders2Deps(pool *pgxpool.Pool, adds *ratelimit.Limiter, fault func() error) Deps {
	return Deps{Pool: pool, Sessions: fakeCreds{}, Admin: fakeCreds{}, Adds: adds, fault: fault}
}

// meetup makes a meetup of acctA at Hem 24 in the given status, with the organizer as its first person.
func (f *fixture) meetup(t *testing.T, id, status string) {
	t.Helper()
	at := time.Date(2099, 12, 26, 15, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	venue, final := any(nil), any(nil)
	if status != "polling" {
		venue, final = "hem-24", at
	}
	err := pgx.BeginFunc(context.Background(), f.pool, func(tx pgx.Tx) error {
		for _, s := range []struct {
			sql  string
			args []any
		}{
			{`INSERT INTO meetups (id, code, account_id, title, organizer, status, final_slot, venue_id, position)
				VALUES ($1, $2, $3, 'Order test', 'Linh', $4, $5, $6, 9000)`, []any{id, id + "-code", acctA, status, final, venue}},
			{`INSERT INTO meetup_slots (meetup_id, starts_at, position) VALUES ($1, $2, 1)`, []any{id, at}},
			{`INSERT INTO meetup_people (meetup_id, name, position) VALUES ($1, 'Linh', 1)`, []any{id}},
		} {
			if _, err := tx.Exec(context.Background(), s.sql, s.args...); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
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

func (f *fixture) do(t *testing.T, method, path string, body any, hdr ...string) reply {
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
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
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

func (r reply) problem(field, code string) bool {
	e, _ := r.body["error"].(map[string]any)
	list, _ := e["details"].([]any)
	for _, x := range list {
		m, _ := x.(map[string]any)
		if m["field"] == field && m["code"] == code {
			return true
		}
	}
	return false
}

func (r reply) detail(code string) bool {
	e, _ := r.body["error"].(map[string]any)
	list, _ := e["details"].([]any)
	for _, x := range list {
		if m, _ := x.(map[string]any); m["code"] == code {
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

func (r reply) items() []map[string]any {
	var out []map[string]any
	list, _ := r.body["items"].([]any)
	for _, x := range list {
		out = append(out, x.(map[string]any))
	}
	return out
}

func (r reply) token() string {
	s, _ := r.body["edit_token"].(string)
	return s
}

func want(t *testing.T, r reply, code int) {
	t.Helper()
	if r.code != code {
		t.Fatalf("status %d, want %d: %v", r.code, code, r.body)
	}
}

func cup(item, size string, sugar int, ice string, qty int) map[string]any {
	return map[string]any{"item": item, "size": size, "sugar": sugar, "ice": ice, "note": "", "qty": qty}
}

func cartOf(meetup, person string, lines ...map[string]any) map[string]any {
	ls := make([]any, 0, len(lines))
	for _, l := range lines {
		ls = append(ls, l)
	}
	return map[string]any{"meetup": meetup, "person": person, "lines": ls}
}

func lines(ls ...map[string]any) map[string]any {
	out := make([]any, 0, len(ls))
	for _, l := range ls {
		out = append(out, l)
	}
	return map[string]any{"lines": out}
}

func tok(token string) []string { return []string{"X-Edit-Token", token} }

func (f *fixture) put(t *testing.T, meetup, name string, body any, hdr ...string) reply {
	t.Helper()
	return f.do(t, http.MethodPut, "/v1/meetups/"+meetup+"/orders/"+url.PathEscape(name), body, hdr...)
}

func (f *fixture) stored(t *testing.T, meetup string) string {
	t.Helper()
	rows, err := f.pool.Query(context.Background(),
		"SELECT id, person_id::text, menu_item_id, size, sugar, ice, note, qty, price, updated_at::text FROM orders WHERE meetup_id = $1 ORDER BY position, id", meetup)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var sb strings.Builder
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintln(&sb, vals...)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return sb.String()
}

func TestSendPricesFromTheMenuAndIssuesAToken(t *testing.T) {
	f := newFixture(t)
	body := cartOf(m1, " Khanh ", cup("t-a", "L", 30, "less", 2), cup("t-b", "M", 50, "regular", 1), cup("t-b", "M", 50, "regular", 2))
	body["price"] = 1
	body["lines"].([]any)[0].(map[string]any)["price"] = 1
	r := f.do(t, http.MethodPost, "/v1/orders", body)
	want(t, r, http.StatusCreated)
	items := r.items()
	if len(items) != 2 || items[0]["price"] != float64(50000) || items[1]["price"] != float64(35000) || items[1]["qty"] != float64(3) {
		t.Fatalf("items %v", items)
	}
	if items[0]["person"] != "Khanh" || items[0]["meetup"] != m1 || items[0]["item"] != "t-a" {
		t.Errorf("line %v", items[0])
	}
	id := items[0]["id"].(string)
	if r.header.Get("Location") != "/v1/orders/"+id || r.header.Get("Content-Type") != "application/json; charset=utf-8" || r.header.Get("Cache-Control") != "no-store" || r.header.Get("X-Request-Id") == "" {
		t.Errorf("headers %v", r.header)
	}
	tk := r.token()
	if len(tk) != 43 {
		t.Fatalf("token %q", tk)
	}
	var hash []byte
	if err := f.pool.QueryRow(context.Background(), "SELECT edit_token_hash FROM meetup_people WHERE meetup_id = $1 AND name = 'Khanh'", m1).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if sum := sha256.Sum256([]byte(tk)); !bytes.Equal(hash, sum[:]) {
		t.Error("the stored hash is not sha256 of the token")
	}
	if n := f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1 AND name_key = 'khanh'", m1); n != 1 {
		t.Errorf("%d people named Khanh", n)
	}
	if n := f.count(t, "SELECT count(*) FROM orders WHERE meetup_id = $1 AND source = 'app'", m1); n != 2 {
		t.Errorf("%d lines stored", n)
	}

	// The same name again is taken, with or without the token: the person has lines.
	for _, hdr := range [][]string{nil, tok(tk)} {
		if again := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "khanh", cup("t-b", "M", 50, "regular", 1)), hdr...); again.code != http.StatusConflict || !again.detail("NAME_TAKEN") {
			t.Errorf("second cart %v: %d %v", hdr, again.code, again.body)
		}
	}

	// A menu change never touches stored lines; a replacement prices again.
	f.exec(t, "UPDATE menu_items SET price = 45000 WHERE id = 't-a'")
	if n := f.count(t, "SELECT count(*) FROM orders WHERE menu_item_id = 't-a' AND price = 50000"); n != 1 {
		t.Error("a stored line was re-priced by a menu change")
	}
	put := f.put(t, m1, "Khanh", lines(cup("t-a", "L", 30, "less", 1)), tok(tk)...)
	want(t, put, http.StatusOK)
	if put.items()[0]["price"] != float64(55000) || put.token() != "" {
		t.Errorf("replacement %v", put.body)
	}
}

func TestValidationRefusesAndStoresNothing(t *testing.T) {
	f := newFixture(t)
	long := strings.Repeat("n", 51)
	cases := []struct {
		name, field, code string
		body              map[string]any
	}{
		{"sugar", "lines[0].sugar", "NOT_ALLOWED", cartOf(m1, "A", cup("t-a", "M", 45, "regular", 1))},
		{"ice", "lines[0].ice", "NOT_ALLOWED", cartOf(m1, "A", cup("t-a", "M", 50, "crushed", 1))},
		{"size", "lines[0].size", "NOT_ALLOWED", cartOf(m1, "A", cup("t-a", "XL", 50, "regular", 1))},
		{"L without an extra", "lines[0].size", "NOT_ALLOWED", cartOf(m1, "A", cup("t-b", "L", 50, "regular", 1))},
		{"another venue's item", "lines[0].item", "UNKNOWN_REFERENCE", cartOf(m1, "A", cup("t-other", "M", 50, "regular", 1))},
		{"unknown item", "lines[1].item", "UNKNOWN_REFERENCE", cartOf(m1, "A", cup("t-a", "M", 50, "regular", 1), cup("nope", "M", 50, "regular", 1))},
		{"qty 21", "lines[0].qty", "OUT_OF_RANGE", cartOf(m1, "A", cup("t-a", "M", 50, "regular", 21))},
		{"qty 0", "lines[0].qty", "OUT_OF_RANGE", cartOf(m1, "A", cup("t-a", "M", 50, "regular", 0))},
		{"merged to 21", "lines[1].qty", "OUT_OF_RANGE", cartOf(m1, "A", cup("t-a", "M", 50, "regular", 11), cup("t-a", "M", 50, "regular", 10))},
		{"person 31", "person", "TOO_LONG", cartOf(m1, strings.Repeat("p", 31), cup("t-a", "M", 50, "regular", 1))},
		{"person blank", "person", "REQUIRED", cartOf(m1, "  ", cup("t-a", "M", 50, "regular", 1))},
		{"no meetup", "meetup", "REQUIRED", cartOf("", "A", cup("t-a", "M", 50, "regular", 1))},
		{"unknown meetup", "meetup", "UNKNOWN_REFERENCE", cartOf("nope", "A", cup("t-a", "M", 50, "regular", 1))},
		{"no lines", "lines", "REQUIRED", map[string]any{"meetup": m1, "person": "A", "lines": []any{}}},
		{"flat body", "lines", "REQUIRED", map[string]any{"meetup": m1, "person": "A", "item": "t-a", "size": "M", "sugar": 50, "ice": "regular", "qty": 1}},
	}
	for _, c := range cases {
		r := f.do(t, http.MethodPost, "/v1/orders", c.body)
		if r.code != http.StatusUnprocessableEntity || !r.problem(c.field, c.code) {
			t.Errorf("%s: %d %v", c.name, r.code, r.body)
		}
	}
	note := cup("t-a", "M", 50, "regular", 1)
	note["note"] = long
	if r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "A", note)); r.code != 422 || !r.problem("lines[0].note", "TOO_LONG") {
		t.Errorf("note 51: %d %v", r.code, r.body)
	}

	// Every problem of one request is returned together.
	r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "", cup("t-a", "M", 45, "crushed", 21)))
	if r.code != 422 || !r.problem("person", "REQUIRED") || !r.problem("lines[0].sugar", "NOT_ALLOWED") || !r.problem("lines[0].ice", "NOT_ALLOWED") || !r.problem("lines[0].qty", "OUT_OF_RANGE") {
		t.Errorf("together: %d %v", r.code, r.body)
	}

	// 21 distinct lines is refused before anything is stored; 20 are taken.
	many := make([]map[string]any, 0, 21)
	for i := 0; i < 21; i++ {
		many = append(many, cup("t-a", "M", 50, "regular", 1))
		many[i]["note"] = fmt.Sprintf("n%d", i)
	}
	if r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "A", many...)); r.code != 422 || !r.problem("lines", "TOO_MANY") {
		t.Errorf("21 lines: %d %v", r.code, r.body)
	}
	if f.count(t, "SELECT count(*) FROM orders WHERE source = 'app'") != 0 || f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1", m1) != 1 {
		t.Error("a refused cart left something behind")
	}

	// Boundaries: a note of 50, a name of 30, 20 lines.
	note["note"] = long[:50]
	if r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, strings.Repeat("p", 30), note)); r.code != http.StatusCreated {
		t.Errorf("boundary: %d %v", r.code, r.body)
	}
	if r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Twenty", many[:20]...)); r.code != http.StatusCreated || len(r.items()) != 20 {
		t.Errorf("20 lines: %d %v", r.code, r.body)
	}

	// A wrong JSON type or a field the contract does not define is a 400.
	for name, body := range map[string]any{
		"qty text":      `{"meetup":"m-ord","person":"A","lines":[{"item":"t-a","size":"M","sugar":50,"ice":"regular","qty":"2"}]}`,
		"sugar decimal": `{"meetup":"m-ord","person":"A","lines":[{"item":"t-a","size":"M","sugar":45.5,"ice":"regular","qty":2}]}`,
		"top unknown":   `{"meetup":"m-ord","person":"A","flavour":"x","lines":[{"item":"t-a","size":"M","sugar":50,"ice":"regular","qty":2}]}`,
		"line unknown":  `{"meetup":"m-ord","person":"A","lines":[{"item":"t-a","size":"M","sugar":50,"ice":"regular","qty":2,"flavour":"x"}]}`,
		"not an object": `[1]`,
	} {
		if r := f.do(t, http.MethodPost, "/v1/orders", body); r.code != http.StatusBadRequest || r.errCode() != "MALFORMED_REQUEST" {
			t.Errorf("%s: %d %v", name, r.code, r.body)
		}
	}
	if r := f.do(t, http.MethodPost, "/v1/orders", `{"meetup":"m-ord","person":"A","flavour":"x","lines":[{"item":"t-a","size":"M","sugar":50,"ice":"regular","qty":2,"flavour":"x"}]}`); !r.problem("flavour", "UNKNOWN_FIELD") || !r.problem("lines[0].flavour", "UNKNOWN_FIELD") {
		t.Errorf("unknown fields not named: %v", r.body)
	}
}

func TestStateGateBindsEveryCaller(t *testing.T) {
	f := newFixture(t)
	f.meetup(t, "m-poll", "polling")
	ok := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Khanh", cup("t-a", "M", 50, "regular", 1)))
	want(t, ok, http.StatusCreated)
	tk := ok.token()

	// Not yet: no venue, so every item would be unknown, yet the answer is the 409.
	cart := cartOf("m-poll", "Khanh", cup("t-a", "M", 50, "regular", 1))
	if r := f.do(t, http.MethodPost, "/v1/orders", cart); r.code != 409 || !r.detail("NOT_LOCKED_YET") {
		t.Errorf("polling: %d %v", r.code, r.body)
	}
	if f.count(t, "SELECT count(*) FROM orders WHERE meetup_id = 'm-poll'") != 0 {
		t.Error("an order was stored for a meetup with no venue")
	}

	for _, status := range []string{"orders-locked", "settled"} {
		f.exec(t, "UPDATE meetups SET status = $2 WHERE id = $1", m1, status)
		before := f.stored(t, m1)
		bad := cartOf(m1, "Late", cup("nope", "M", 50, "regular", 1))
		for name, r := range map[string]reply{
			"post":         f.do(t, http.MethodPost, "/v1/orders", bad),
			"post admin":   f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Late", cup("t-a", "M", 50, "regular", 1)), "X-Test-Admin", "1"),
			"post owner":   f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Linh", cup("t-a", "M", 50, "regular", 1)), "X-Test-Account", acctA),
			"put":          f.put(t, m1, "Khanh", lines(cup("t-a", "M", 50, "regular", 2)), tok(tk)...),
			"put admin":    f.put(t, m1, "Khanh", lines(cup("t-a", "M", 50, "regular", 2)), "X-Test-Admin", "1"),
			"delete":       f.do(t, http.MethodDelete, "/v1/meetups/"+m1+"/orders/Khanh", nil, tok(tk)...),
			"delete admin": f.do(t, http.MethodDelete, "/v1/meetups/"+m1+"/orders/Khanh", nil, "X-Test-Admin", "1"),
		} {
			if r.code != http.StatusConflict || !r.detail("ORDERS_LOCKED") {
				t.Errorf("%s on %s: %d %v", name, status, r.code, r.body)
			}
		}
		if f.stored(t, m1) != before || f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1", m1) != 2 {
			t.Errorf("%s: orders or people changed", status)
		}
	}
	f.meetup(t, "m-poll2", "polling")
	if r := f.put(t, "m-poll2", "Linh", lines(cup("t-a", "M", 50, "regular", 1))); r.code != http.StatusForbidden {
		t.Errorf("put on a polling meetup by a stranger: %d", r.code)
	}
}

func TestOnlyTheOwnerChangesAnOrder(t *testing.T) {
	f := newFixture(t)
	khanh := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Khanh", cup("t-a", "M", 50, "regular", 1)))
	want(t, khanh, http.StatusCreated)
	tk := khanh.token()
	lan := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Lan", cup("t-b", "M", 50, "regular", 1)))
	want(t, lan, http.StatusCreated)
	// A person who has not ordered: still a name on the meetup.
	f.exec(t, "INSERT INTO meetup_people (meetup_id, name, position) VALUES ($1, 'Quiet', 9)", m1)
	before := f.stored(t, m1)

	for name, hdr := range map[string][]string{
		"none":      nil,
		"wrong":     tok(strings.Repeat("A", 43)),
		"malformed": tok("short"),
		"another":   tok(lan.token()),
		"organizer": {"X-Test-Account", acctA},
	} {
		r := f.put(t, m1, "Khanh", lines(cup("t-a", "M", 50, "regular", 5)), hdr...)
		if r.code != http.StatusForbidden || r.errCode() != "PERMISSION_DENIED" {
			t.Errorf("put %s: %d %v", name, r.code, r.body)
		}
		if d := f.do(t, http.MethodDelete, "/v1/meetups/"+m1+"/orders/Khanh", nil, hdr...); d.code != http.StatusForbidden {
			t.Errorf("delete %s: %d", name, d.code)
		}
		// Whether or not the person has lines, a stranger learns the same.
		if q := f.put(t, m1, "Quiet", lines(cup("t-a", "M", 50, "regular", 5)), hdr...); q.code != http.StatusForbidden {
			t.Errorf("put on a name without lines, %s: %d", name, q.code)
		}
	}
	if f.stored(t, m1) != before {
		t.Fatal("a refused request changed the lines")
	}

	if r := f.put(t, m1, "Nobody", lines(cup("t-a", "M", 50, "regular", 1))); r.code != http.StatusNotFound {
		t.Errorf("a name not on the meetup: %d", r.code)
	}
	if r := f.put(t, "nope", "Khanh", lines(cup("t-a", "M", 50, "regular", 1)), tok(tk)...); r.code != http.StatusNotFound {
		t.Errorf("an unknown meetup: %d", r.code)
	}

	r := f.put(t, m1, "KHANH ", lines(cup("t-b", "M", 70, "hot", 2), cup("t-a", "L", 0, "none", 1)), tok(tk)...)
	want(t, r, http.StatusOK)
	if got := r.items(); len(got) != 2 || got[0]["item"] != "t-b" || got[1]["price"] != float64(50000) || got[0]["person"] != "Khanh" {
		t.Errorf("replacement %v", got)
	}
	if f.count(t, "SELECT count(*) FROM orders WHERE meetup_id = $1", m1) != 3 || f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1 AND name_key = 'khanh'", m1) != 1 {
		t.Error("replacement left old lines or a second person")
	}
	if r := f.put(t, m1, "Khanh", map[string]any{"lines": []any{}}, tok(tk)...); r.code != 422 || !r.problem("lines", "REQUIRED") {
		t.Errorf("an empty replacement: %d %v", r.code, r.body)
	}
	if r := f.put(t, m1, "Khanh", map[string]any{"lines": []any{cup("t-a", "M", 50, "regular", 1)}, "price": 1}, tok(tk)...); r.code != 400 || !r.problem("price", "UNKNOWN_FIELD") {
		t.Errorf("a price on a replacement: %d %v", r.code, r.body)
	}
	if r := f.put(t, m1, strings.Repeat("n", 31), lines(cup("t-a", "M", 50, "regular", 1))); r.code != 422 || !r.problem("name", "TOO_LONG") {
		t.Errorf("a 31-character name: %d %v", r.code, r.body)
	}
	// The owner of a name with no lines sends the POST, not the PUT.
	if r := f.put(t, m1, "Quiet", lines(cup("t-a", "M", 50, "regular", 1)), "X-Test-Admin", "1"); r.code != http.StatusNotFound {
		t.Errorf("a replacement with nothing to replace: %d", r.code)
	}

	del := f.do(t, http.MethodDelete, "/v1/meetups/"+m1+"/orders/Khanh", nil, tok(tk)...)
	if del.code != http.StatusNoContent {
		t.Fatalf("delete: %d %v", del.code, del.body)
	}
	if f.count(t, "SELECT count(*) FROM orders o JOIN meetup_people p ON p.id = o.person_id WHERE p.name = 'Khanh'") != 0 ||
		f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1 AND name = 'Khanh'", m1) != 1 {
		t.Error("delete left lines or removed the person")
	}
	if r := f.do(t, http.MethodDelete, "/v1/meetups/"+m1+"/orders/Khanh", map[string]any{"x": 1}, tok(tk)...); r.code != http.StatusBadRequest {
		t.Errorf("a delete with a body: %d", r.code)
	}
	// With the lines gone the same person sends a fresh cart with the token they hold.
	if r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Khanh", cup("t-b", "M", 50, "regular", 1)), tok(tk)...); r.code != http.StatusCreated || r.token() != "" {
		t.Errorf("a fresh cart by the owner: %d %v", r.code, r.body)
	}
}

func TestReplacementIsAtomic(t *testing.T) {
	f := newFixture(t)
	r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Khanh", cup("t-a", "M", 50, "regular", 1), cup("t-b", "M", 30, "less", 2)))
	want(t, r, http.StatusCreated)
	tk := r.token()
	before := f.stored(t, m1)

	// The third line is wrong: nothing is replaced.
	bad := f.put(t, m1, "Khanh", lines(cup("t-a", "M", 50, "regular", 1), cup("t-b", "M", 50, "regular", 1), cup("t-b", "L", 50, "regular", 1)), tok(tk)...)
	if bad.code != 422 || !bad.problem("lines[2].size", "NOT_ALLOWED") || f.stored(t, m1) != before {
		t.Errorf("a bad third line: %d %v", bad.code, bad.body)
	}

	// A failure after the delete and before the insert rolls everything back.
	f.fault = func() error { return errors.New("boom") }
	crash := f.put(t, m1, "Khanh", lines(cup("t-a", "M", 70, "hot", 4)), tok(tk)...)
	f.fault = nil
	if crash.code != http.StatusInternalServerError || crash.errCode() != "INTERNAL" || f.stored(t, m1) != before {
		t.Errorf("a failure between the delete and the insert: %d %v", crash.code, crash.body)
	}
	for i := 0; i < 3; i++ {
		want(t, f.put(t, m1, "Khanh", lines(cup("t-a", "M", 50, "regular", i+1)), tok(tk)...), http.StatusOK)
	}
	if f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1 AND name_key = 'khanh'", m1) != 1 {
		t.Error("the name is on the meetup more than once")
	}
}

func TestAGuestReadsOnlyTheirOwnLines(t *testing.T) {
	f := newFixture(t)
	a := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Khanh", cup("t-a", "M", 50, "regular", 1), cup("t-b", "M", 50, "regular", 1)))
	b := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Lan", cup("t-a", "L", 50, "regular", 1)))
	want(t, a, http.StatusCreated)
	want(t, b, http.StatusCreated)

	read := func(hdr ...string) reply {
		return f.do(t, http.MethodGet, "/v1/orders?meetup="+m1+"&limit=100", nil, hdr...)
	}
	if r := read(tok(a.token())...); r.body["total"] != float64(2) || len(r.items()) != 2 || r.items()[0]["item"] != "t-a" || r.items()[0]["person"] != "Khanh" {
		t.Errorf("Khanh reads %v", r.body)
	}
	if r := read(tok(b.token())...); r.body["total"] != float64(1) || r.items()[0]["person"] != "Lan" {
		t.Errorf("Lan reads %v", r.body)
	}
	for _, hdr := range [][]string{nil, tok(strings.Repeat("B", 43)), tok("bad")} {
		if r := read(hdr...); r.code != http.StatusOK || r.body["total"] != float64(0) {
			t.Errorf("%v reads %d %v", hdr, r.code, r.body)
		}
	}
	other := b.items()[0]["id"].(string)
	if r := f.do(t, http.MethodGet, "/v1/orders/"+other, nil, tok(a.token())...); r.code != http.StatusNotFound {
		t.Errorf("another's line by id: %d", r.code)
	}
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		for _, hdr := range [][]string{nil, tok(a.token())} {
			if r := f.do(t, method, "/v1/orders/"+a.items()[0]["id"].(string), map[string]any{"qty": 3}, hdr...); r.code != http.StatusUnauthorized {
				t.Errorf("generic %s %v: %d", method, hdr, r.code)
			}
		}
	}
	// The lock does not hide a guest's own lines.
	f.exec(t, "UPDATE meetups SET status = 'orders-locked' WHERE id = $1", m1)
	if r := read(tok(a.token())...); r.body["total"] != float64(2) {
		t.Errorf("after the lock %v", r.body)
	}
}

func TestOneAddPerCartAndReplacementsAreFree(t *testing.T) {
	f := newFixture(t)
	var first string
	for i := 0; i < 19; i++ {
		r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, fmt.Sprintf("Guest %d", i), cup("t-a", "M", 50, "regular", 1)))
		want(t, r, http.StatusCreated)
		if i == 0 {
			first = r.token()
		}
	}
	// Refusals before the transaction use no allowance.
	for i := 0; i < 3; i++ {
		if r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Bad", cup("t-a", "M", 45, "regular", 1))); r.code != 422 {
			t.Fatalf("validation: %d", r.code)
		}
	}
	// Replacements, deletes and 403s are not adds.
	want(t, f.put(t, m1, "Guest 0", lines(cup("t-b", "M", 50, "regular", 1)), tok(first)...), http.StatusOK)
	if r := f.put(t, m1, "Guest 0", lines(cup("t-b", "M", 50, "regular", 1))); r.code != 403 {
		t.Fatalf("put without a token: %d", r.code)
	}
	// The 20th add is a cart of three lines.
	r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Twentieth", cup("t-a", "M", 50, "regular", 1), cup("t-b", "M", 50, "regular", 1), cup("t-a", "L", 50, "regular", 1)))
	want(t, r, http.StatusCreated)
	if len(r.items()) != 3 {
		t.Errorf("3 lines expected: %v", r.body)
	}
	over := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Twenty one", cup("t-a", "M", 50, "regular", 1)))
	e, _ := over.body["error"].(map[string]any)
	if over.code != http.StatusTooManyRequests || over.errCode() != "RATE_LIMITED" || over.header.Get("Retry-After") == "" || e["request_id"] == nil || e["request_id"] == "" {
		t.Errorf("21st add: %d %v %v", over.code, over.body, over.header)
	}
	// A replacement still goes through, and so does the admin.
	want(t, f.put(t, m1, "Guest 0", lines(cup("t-a", "M", 50, "regular", 2)), tok(first)...), http.StatusOK)
	adm := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Owner added", cup("t-a", "M", 50, "regular", 1)), "X-Test-Admin", "1")
	if adm.code != http.StatusCreated || adm.token() != "" {
		t.Errorf("admin add: %d %v", adm.code, adm.body)
	}
	if f.count(t, "SELECT count(*) FROM meetup_people WHERE name = 'Owner added' AND edit_token_hash IS NULL") != 1 {
		t.Error("the admin's person was given a token")
	}
}

func TestTwoDevicesClaimingOneNameAtOnce(t *testing.T) {
	f := newFixture(t)
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			b, _ := json.Marshal(cartOf(m1, "Same", cup("t-a", "M", 50, "regular", 1)))
			req := httptest.NewRequest(http.MethodPost, "/v1/orders", bytes.NewReader(b))
			req.Header.Set("Content-Type", "application/json")
			f.h.ServeHTTP(rec, req)
			codes[i] = rec.Code
		}()
	}
	wg.Wait()
	if !(codes[0] == 201 && codes[1] == 409) && !(codes[0] == 409 && codes[1] == 201) {
		t.Errorf("codes %v", codes)
	}
	if f.count(t, "SELECT count(*) FROM meetup_people WHERE name = 'Same'") != 1 || f.count(t, "SELECT count(*) FROM orders WHERE meetup_id = $1", m1) != 1 {
		t.Error("two sets of lines or two people")
	}
}

func TestALockInFlightLeavesNoLateLine(t *testing.T) {
	f := newFixture(t)
	var wg sync.WaitGroup
	codes := make([]int, 12)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			b, _ := json.Marshal(cartOf(m1, fmt.Sprintf("G%d", i), cup("t-a", "M", 50, "regular", 1)))
			req := httptest.NewRequest(http.MethodPost, "/v1/orders", bytes.NewReader(b))
			req.Header.Set("Content-Type", "application/json")
			f.h.ServeHTTP(rec, req)
			codes[i] = rec.Code
		}()
	}
	lockDone := make(chan error, 1)
	go func() {
		err := pgx.BeginFunc(context.Background(), f.pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(context.Background(), "SELECT 1 FROM meetups WHERE id = $1 FOR UPDATE", m1); err != nil {
				return err
			}
			_, err := tx.Exec(context.Background(), "UPDATE meetups SET status = 'orders-locked' WHERE id = $1", m1)
			return err
		})
		lockDone <- err
	}()
	wg.Wait()
	if err := <-lockDone; err != nil {
		t.Fatal(err)
	}
	created := 0
	for _, c := range codes {
		switch c {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
		default:
			t.Errorf("code %d", c)
		}
	}
	if n := f.count(t, "SELECT count(*) FROM orders WHERE meetup_id = $1", m1); n != created {
		t.Errorf("%d lines stored for %d created", n, created)
	}
	if r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "After", cup("t-a", "M", 50, "regular", 1))); r.code != http.StatusConflict {
		t.Errorf("after the lock: %d", r.code)
	}
}

func TestTheOrganizerOrdersAsAGuest(t *testing.T) {
	f := newFixture(t)
	org := []string{"X-Test-Account", acctA}
	check := func(hdr ...string) string {
		r := f.do(t, http.MethodGet, "/v1/meetups/"+m1+"/name-checks?code="+m1+"-code&name=Linh", nil, hdr...)
		s, _ := r.body["name_state"].(string)
		return s
	}
	if check(org...) != "YOURS" || check() != "TAKEN" {
		t.Errorf("name checks: organizer %s, visitor %s", check(org...), check())
	}
	if r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Linh", cup("t-a", "M", 50, "regular", 1))); r.code != 409 {
		t.Errorf("a visitor under the organizer's name: %d", r.code)
	}
	if r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Linh", cup("t-a", "M", 50, "regular", 1)), "X-Test-Account", acctB); r.code != 409 {
		t.Errorf("another organizer under the organizer's name: %d", r.code)
	}
	r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Linh", cup("t-a", "M", 50, "regular", 1)), org...)
	want(t, r, http.StatusCreated)
	if len(r.token()) != 43 {
		t.Fatalf("the organizer's token: %v", r.body)
	}
	if check(org...) != "TAKEN" || check(tok(r.token())...) != "YOURS" {
		t.Errorf("after ordering: organizer %s, token %s", check(org...), check(tok(r.token())...))
	}
	want(t, f.put(t, m1, "Linh", lines(cup("t-b", "M", 50, "regular", 1)), tok(r.token())...), http.StatusOK)
}

func TestSixtyPeopleIsTheCap(t *testing.T) {
	f := newFixture(t)
	f.exec(t, `INSERT INTO meetup_people (meetup_id, name, position) SELECT $1, 'P' || g, g + 1 FROM generate_series(1, 59) g`, m1)
	r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Sixty one", cup("t-a", "M", 50, "regular", 1)))
	if r.code != 422 || !r.problem("person", "TOO_MANY") {
		t.Errorf("61st: %d %v", r.code, r.body)
	}
	if f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1", m1) != 60 {
		t.Error("a person was added past the cap")
	}
}

func TestNamesRoundTripThroughThePath(t *testing.T) {
	f := newFixture(t)
	for _, name := range []string{"Khánh Ly", "50% off", "a b"} {
		r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, name, cup("t-a", "M", 50, "regular", 1)))
		want(t, r, http.StatusCreated)
		put := f.put(t, m1, name, lines(cup("t-b", "M", 50, "regular", 1)), tok(r.token())...)
		if put.code != http.StatusOK || put.items()[0]["person"] != name {
			t.Errorf("%q: %d %v", name, put.code, put.body)
		}
		if d := f.do(t, http.MethodDelete, "/v1/meetups/"+m1+"/orders/"+url.PathEscape(name), nil, tok(r.token())...); d.code != http.StatusNoContent {
			t.Errorf("%q delete: %d", name, d.code)
		}
	}
	if r := f.do(t, http.MethodPut, "/api/v1/meetups/"+m1+"/orders/Khanh", lines(cup("t-a", "M", 50, "regular", 1))); r.code != http.StatusNotFound {
		t.Errorf("a route under /api answered %d", r.code)
	}
}

func TestADatabaseThatIsGoneIs503AndAnUnforeseenFailureIs500(t *testing.T) {
	f := newFixture(t)
	f.exec(t, "ALTER TABLE orders RENAME TO orders_gone")
	r := f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Khanh", cup("t-a", "M", 50, "regular", 1)))
	if r.code != http.StatusInternalServerError || r.errCode() != "INTERNAL" {
		t.Errorf("a broken table: %d %v", r.code, r.body)
	}
	f.pool.Close()
	r = f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Khanh", cup("t-a", "M", 50, "regular", 1)))
	if r.code != http.StatusServiceUnavailable || r.errCode() != "UNAVAILABLE" {
		t.Errorf("a closed pool: %d %v", r.code, r.body)
	}
}
