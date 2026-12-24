package billing

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/db"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/migrations"
)

const (
	acctA     = "11111111-1111-1111-1111-111111111111"
	acctB     = "22222222-2222-2222-2222-222222222222"
	m1        = "m-bill"
	khanhTok  = "khanhkhanhkhanhkhanhkhanhkhanhkhanhkhanhkha"
	otherTok  = "otherotherotherotherotherotherotherotheroth"
	pollTok   = "pollpollpollpollpollpollpollpollpollpollpol"
	bankBin   = "970436"
	bankAcct  = "0123456789"
	someAdmin = "1"
)

type fakeCreds struct{}

func (fakeCreds) Account(r *http.Request) (string, bool, error) {
	id := r.Header.Get("X-Test-Account")
	return id, id != "", nil
}

func (fakeCreds) IsAdmin(r *http.Request) (bool, error) { return r.Header.Get("X-Test-Admin") == someAdmin, nil }

type fixture struct {
	pool *pgxpool.Pool
	h    http.Handler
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
	schema := pgx.Identifier{"bill_" + hex.EncodeToString(salt[:])}.Sanitize()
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
	f.meetup(t, m1, "scheduled")
	mux := http.NewServeMux()
	Register(mux, Deps{Pool: pool, Sessions: fakeCreds{}, Admin: fakeCreds{}})
	f.h = apikit.RequestID(apikit.PathGuard(mux))
	return f
}

func hashOf(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

// meetup makes a meetup of acctA at Hem 24 with Linh (the payer), Khanh, Lan and Minh.
func (f *fixture) meetup(t *testing.T, id, status string) {
	t.Helper()
	at := time.Date(2099, 12, 26, 15, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	token := khanhTok
	if id != m1 {
		token = pollTok
	}
	venue, final := any(nil), any(nil)
	if status != "polling" {
		venue, final = "hem-24", at
	}
	err := pgx.BeginFunc(context.Background(), f.pool, func(tx pgx.Tx) error {
		stmts := []struct {
			sql  string
			args []any
		}{
			{`INSERT INTO meetups (id, code, account_id, title, organizer, payer, status, final_slot, venue_id, position)
				VALUES ($1, $2, $3, 'Cà phê sáng thứ Bảy', 'Linh', 'Linh', $4, $5, $6, 9000)`, []any{id, id + "-code", acctA, status, final, venue}},
			{`INSERT INTO meetup_slots (meetup_id, starts_at, position) VALUES ($1, $2, 1)`, []any{id, at}},
			{`INSERT INTO meetup_people (meetup_id, name, position) VALUES ($1, 'Linh', 1)`, []any{id}},
			{`INSERT INTO meetup_people (meetup_id, name, position, edit_token_hash) VALUES ($1, 'Khanh', 2, $2)`, []any{id, hashOf(token)}},
			{`INSERT INTO meetup_people (meetup_id, name, position) VALUES ($1, 'Lan', 3)`, []any{id}},
			{`INSERT INTO meetup_people (meetup_id, name, position) VALUES ($1, 'Minh', 4)`, []any{id}},
		}
		for _, s := range stmts {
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

func (f *fixture) bank(t *testing.T) {
	t.Helper()
	f.exec(t, `UPDATE accounts SET bank_code = 'VCB', bank_account_number = $1, bank_account_holder = 'LINH' WHERE id = $2`, bankAcct, acctA)
}

type reply struct {
	code   int
	body   map[string]any
	header http.Header
	raw    string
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
	out := reply{code: rec.Code, header: rec.Header(), raw: rec.Body.String()}
	_ = json.Unmarshal(rec.Body.Bytes(), &out.body)
	return out
}

func (r reply) problem(field, code string) bool {
	e, _ := r.body["error"].(map[string]any)
	list, _ := e["details"].([]any)
	for _, x := range list {
		if m, _ := x.(map[string]any); m["field"] == field && m["code"] == code {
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

func (r reply) shares() []map[string]any {
	var out []map[string]any
	list, _ := r.body["shares"].([]any)
	for _, x := range list {
		out = append(out, x.(map[string]any))
	}
	return out
}

func org(extra ...string) []string { return append([]string{"X-Test-Account", acctA}, extra...) }

func panelOf(bill int64, mode string, custom ...map[string]any) map[string]any {
	if custom == nil {
		custom = []map[string]any{}
	}
	return map[string]any{"bill_total": bill, "ship": 0, "discount": 0, "tip": 0, "split_mode": mode, "custom_shares": custom}
}

func TestSaveBillSharesAndSettle(t *testing.T) {
	f := newFixture(t)
	r := f.do(t, "PUT", "/v1/meetups/"+m1+"/split", panelOf(850000, "equal"), org()...)
	if r.code != 200 {
		t.Fatalf("%d %s", r.code, r.raw)
	}
	if r.header.Get("Cache-Control") != "no-store" || r.header.Get("Content-Type") != "application/json; charset=utf-8" || r.header.Get("X-Request-Id") == "" {
		t.Fatalf("headers %v", r.header)
	}
	want := []float64{211000, 213000, 213000, 213000}
	for i, s := range r.shares() {
		if s["share"] != want[i] {
			t.Fatalf("share %d = %v", i, s["share"])
		}
	}
	if r.body["shares_total"] != float64(850000) || r.body["unpaid_count"] != float64(3) || r.body["collected"] != float64(211000) || r.body["is_bill_saved"] != true {
		t.Fatalf("figures %v", r.body)
	}
	if n := f.count(t, "SELECT sum(share_amount)::int FROM meetup_people WHERE meetup_id = $1", m1); n != 850000 {
		t.Fatalf("stored shares add up to %d", n)
	}
	got := f.do(t, "GET", "/v1/meetups/"+m1+"/split", nil, org()...)
	if got.code != 200 || got.body["to_pay"] != float64(850000) {
		t.Fatalf("reload %d %v", got.code, got.body)
	}

	for _, who := range []string{"Khanh", "Lan"} {
		if p := f.do(t, "PUT", "/v1/meetups/"+m1+"/payments/"+who, map[string]any{"is_paid": true}, org()...); p.code != 200 || p.body["status"] != "scheduled" {
			t.Fatalf("%s: %d %s", who, p.code, p.raw)
		}
	}
	last := f.do(t, "PUT", "/v1/meetups/"+m1+"/payments/Minh", map[string]any{"is_paid": true}, org()...)
	if last.body["status"] != "settled" || last.body["unpaid_count"] != float64(0) || last.body["collected"] != float64(850000) {
		t.Fatalf("last tick %v", last.body)
	}
	if f.count(t, "SELECT count(*) FROM meetups WHERE id = $1 AND status = 'settled'", m1) != 1 {
		t.Fatal("stored status is not settled")
	}
	back := f.do(t, "PUT", "/v1/meetups/"+m1+"/payments/Minh", map[string]any{"is_paid": false}, org()...)
	if back.body["status"] != "scheduled" {
		t.Fatalf("untick without a lock: %v", back.body["status"])
	}
	f.exec(t, "UPDATE meetups SET orders_locked_at = now() WHERE id = $1", m1)
	f.do(t, "PUT", "/v1/meetups/"+m1+"/payments/Minh", map[string]any{"is_paid": true}, org()...)
	back = f.do(t, "PUT", "/v1/meetups/"+m1+"/payments/Minh", map[string]any{"is_paid": false}, org()...)
	if back.body["status"] != "orders-locked" {
		t.Fatalf("untick after a lock: %v", back.body["status"])
	}
}

func TestOrdersModeUsesTheOrderLines(t *testing.T) {
	f := newFixture(t)
	f.exec(t, `INSERT INTO menu_items (id, venue_id, name, price, position) VALUES ('t-a', 'hem-24', 'Cà phê sữa', 35000, 9001)`)
	f.exec(t, `INSERT INTO orders (id, meetup_id, person_id, menu_item_id, size, sugar, ice, qty, price, position)
		SELECT 'o-' || name, $1, id, 't-a', 'M', 50, 'regular', CASE WHEN name = 'Khanh' THEN 1 ELSE 2 END, 35000, 9000 + position
		FROM meetup_people WHERE meetup_id = $1 AND name IN ('Khanh', 'Lan')`, m1)
	r := f.do(t, "GET", "/v1/meetups/"+m1+"/split", nil, org()...)
	if r.body["order_sum"] != float64(105000) || r.body["is_bill_saved"] != false || r.body["to_pay"] != float64(105000) {
		t.Fatalf("estimate %v", r.body)
	}
	if n := f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1 AND share_amount <> 0", m1); n != 0 {
		t.Fatalf("a read stored %d shares", n)
	}
	put := f.do(t, "PUT", "/v1/meetups/"+m1+"/split", panelOf(100000, "orders"), org()...)
	s := put.shares()
	// 33.333 and 66.667 round up to 34.000 and 67.000, which is 1.000 too much: the payer
	// takes 0 and Khanh, whose round-up was the larger, gives 1.000 back.
	if s[0]["share"] != float64(0) || s[1]["share"] != float64(33000) || s[2]["share"] != float64(67000) || s[3]["share"] != float64(0) || put.body["shares_total"] != float64(100000) {
		t.Fatalf("shares %v", put.body)
	}
}

func TestRefusals(t *testing.T) {
	f := newFixture(t)
	path := "/v1/meetups/" + m1 + "/split"
	if r := f.do(t, "GET", path, nil); r.code != 401 || r.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("no session: %d", r.code)
	}
	if r := f.do(t, "GET", path, nil, "X-Edit-Token", khanhTok); r.code != 403 {
		t.Fatalf("guest token: %d", r.code)
	}
	if r := f.do(t, "PUT", "/v1/meetups/"+m1+"/payments/Khanh", map[string]any{"is_paid": true}, "X-Edit-Token", khanhTok); r.code != 403 {
		t.Fatalf("guest tick: %d", r.code)
	}
	if r := f.do(t, "GET", path, nil, "X-Test-Account", acctB); r.code != 404 {
		t.Fatalf("another organizer: %d", r.code)
	}
	if r := f.do(t, "GET", "/v1/meetups/nope/split", nil, org()...); r.code != 404 {
		t.Fatalf("unknown meetup: %d", r.code)
	}
	if r := f.do(t, "GET", path+"?x=1", nil, org()...); r.code != 422 || !r.problem("x", "UNKNOWN_PARAMETER") {
		t.Fatalf("query: %d %s", r.code, r.raw)
	}
	if r := f.do(t, "GET", path, nil, "X-Test-Admin", someAdmin); r.code != 200 {
		t.Fatalf("admin: %d", r.code)
	}
}

func TestValidationNamesTheField(t *testing.T) {
	f := newFixture(t)
	path := "/v1/meetups/" + m1 + "/split"
	bad := func(over map[string]any) reply {
		p := panelOf(1000, "equal")
		for k, v := range over {
			p[k] = v
		}
		return f.do(t, "PUT", path, p, org()...)
	}
	if r := bad(map[string]any{"tip": -1}); r.code != 422 || !r.problem("tip", "OUT_OF_RANGE") {
		t.Fatalf("negative: %d %s", r.code, r.raw)
	}
	if r := f.do(t, "PUT", path, `{"bill_total": 12.5, "ship": 0, "discount": 0, "tip": 0, "split_mode": "equal", "custom_shares": []}`, org()...); r.code != 422 || !r.problem("bill_total", "OUT_OF_RANGE") {
		t.Fatalf("fraction: %d %s", r.code, r.raw)
	}
	if r := bad(map[string]any{"ship": 1000000000000}); r.code != 422 || !r.problem("ship", "OUT_OF_RANGE") {
		t.Fatalf("above the cap: %d", r.code)
	}
	if r := bad(map[string]any{"split_mode": "half"}); r.code != 422 || !r.problem("split_mode", "NOT_ALLOWED") {
		t.Fatalf("mode: %d", r.code)
	}
	if r := bad(map[string]any{"custom_shares": []map[string]any{{"name": "Lan", "amount": -5}}}); r.code != 422 || !r.problem("custom_shares[0].amount", "OUT_OF_RANGE") {
		t.Fatalf("custom amount: %d %s", r.code, r.raw)
	}
	if r := bad(map[string]any{"custom_shares": []map[string]any{{"name": "Stranger", "amount": 5}}}); r.code != 422 || !r.problem("custom_shares[0].name", "NOT_IN_MEETUP") {
		t.Fatalf("custom name: %d %s", r.code, r.raw)
	}
	if r := bad(map[string]any{"custom_shares": []map[string]any{{"name": "Lan", "amount": 5}, {"name": " lan ", "amount": 6}}}); r.code != 422 || !r.problem("custom_shares[1].name", "NOT_UNIQUE") {
		t.Fatalf("repeated: %d %s", r.code, r.raw)
	}
	if r := bad(map[string]any{"bill_total": 999999999999, "ship": 999999999999}); r.code != 422 || !r.problem("bill_total", "OUT_OF_RANGE") {
		t.Fatalf("to_pay bound: %d %s", r.code, r.raw)
	}
	if r := bad(map[string]any{"colour": "red"}); r.code != 400 || r.errCode() != "MALFORMED_REQUEST" {
		t.Fatalf("unknown field: %d %s", r.code, r.raw)
	}
	if r := f.do(t, "PUT", path, `{"bill_total": "5", "ship": 0, "discount": 0, "tip": 0, "split_mode": "equal", "custom_shares": []}`, org()...); r.code != 400 {
		t.Fatalf("string amount: %d %s", r.code, r.raw)
	}
	if r := f.do(t, "PUT", "/v1/meetups/"+m1+"/payments/Nobody", map[string]any{"is_paid": true}, org()...); r.code != 422 || !r.problem("paid", "NOT_IN_MEETUP") {
		t.Fatalf("tick of a stranger: %d %s", r.code, r.raw)
	}
	if r := f.do(t, "PUT", "/v1/meetups/"+m1+"/payments/Lan", map[string]any{"is_paid": nil}, org()...); r.code != 422 || !r.problem("is_paid", "REQUIRED") {
		t.Fatalf("missing is_paid: %d %s", r.code, r.raw)
	}
	if n := f.count(t, "SELECT count(*) FROM meetups WHERE id = $1 AND bill_total <> 0", m1); n != 0 {
		t.Fatal("a refused panel was stored")
	}
}

func TestPollingMeetupRefusesTheMoney(t *testing.T) {
	f := newFixture(t)
	f.meetup(t, "m-poll", "polling")
	if r := f.do(t, "PUT", "/v1/meetups/m-poll/split", panelOf(1000, "equal"), org()...); r.code != 409 || r.errCode() != "CONFLICT" {
		t.Fatalf("bill: %d %s", r.code, r.raw)
	}
	if r := f.do(t, "PUT", "/v1/meetups/m-poll/payments/Lan", map[string]any{"is_paid": true}, org()...); r.code != 409 {
		t.Fatalf("tick: %d", r.code)
	}
	if r := f.do(t, "GET", "/v1/meetups/m-poll/shares/Khanh", nil, "X-Edit-Token", pollTok); r.code != 409 {
		t.Fatalf("share: %d", r.code)
	}
	if r := f.do(t, "GET", "/v1/meetups/m-poll/split", nil, org()...); r.code != 200 {
		t.Fatalf("the page itself is readable: %d", r.code)
	}
}

func TestCustomGapStopsSettling(t *testing.T) {
	f := newFixture(t)
	custom := []map[string]any{{"name": "Linh", "amount": 300000}, {"name": "Khanh", "amount": 200000}}
	r := f.do(t, "PUT", "/v1/meetups/"+m1+"/split", panelOf(600000, "custom", custom...), org()...)
	if r.code != 200 || r.body["gap"] != float64(100000) {
		t.Fatalf("gap: %d %s", r.code, r.raw)
	}
	for _, n := range []string{"Khanh", "Lan", "Minh"} {
		r = f.do(t, "PUT", "/v1/meetups/"+m1+"/payments/"+n, map[string]any{"is_paid": true}, org()...)
	}
	if r.body["status"] != "scheduled" {
		t.Fatalf("settled with a gap: %v", r.body["status"])
	}
	custom = append(custom, map[string]any{"name": "Lan", "amount": 100000})
	r = f.do(t, "PUT", "/v1/meetups/"+m1+"/split", panelOf(600000, "custom", custom...), org()...)
	if r.body["gap"] != float64(0) || r.body["status"] != "settled" {
		t.Fatalf("closed gap: %v %v", r.body["gap"], r.body["status"])
	}
	if r := f.do(t, "GET", "/v1/meetups/"+m1+"/split", nil, org()...); r.shares()[1]["custom_share"] != float64(200000) {
		t.Fatalf("typed amount lost: %v", r.shares()[1])
	}
}

func TestGuestShareAndQr(t *testing.T) {
	f := newFixture(t)
	f.do(t, "PUT", "/v1/meetups/"+m1+"/split", panelOf(850000, "equal"), org()...)
	share := "/v1/meetups/" + m1 + "/shares/Khanh"

	if r := f.do(t, "GET", share, nil); r.code != 403 {
		t.Fatalf("no token: %d", r.code)
	}
	if r := f.do(t, "GET", share, nil, "X-Edit-Token", otherTok); r.code != 403 {
		t.Fatalf("wrong token: %d", r.code)
	}
	if r := f.do(t, "GET", "/v1/meetups/"+m1+"/shares/Lan", nil, "X-Edit-Token", khanhTok); r.code != 403 {
		t.Fatalf("another person's share: %d", r.code)
	}
	if r := f.do(t, "GET", "/v1/meetups/"+m1+"/shares/Ghost", nil, "X-Edit-Token", khanhTok); r.code != 404 {
		t.Fatalf("a name not on the meetup: %d", r.code)
	}

	r := f.do(t, "GET", share, nil, "X-Edit-Token", khanhTok)
	if r.code != 200 || r.body["amount"] != float64(213000) || r.body["qr_state"] != "MISSING_ACCOUNT" || r.body["qr_payload"] != nil {
		t.Fatalf("no bank saved: %d %s", r.code, r.raw)
	}
	f.bank(t)
	r = f.do(t, "GET", share, nil, "X-Edit-Token", khanhTok)
	pl, _ := r.body["qr_payload"].(string)
	if r.body["qr_state"] != "READY" || !strings.Contains(pl, bankBin) || !strings.Contains(pl, bankAcct) || !strings.Contains(pl, "6213000") || !strings.Contains(pl, "Ca phe sang thu Bay") {
		t.Fatalf("ready: %s", r.raw)
	}
	if strings.Contains(r.raw, "LINH") {
		t.Fatalf("answer carries the holder: %s", r.raw)
	}
	for key := range r.body {
		if strings.Contains(key, "bank") || strings.Contains(key, "account") || strings.Contains(key, "holder") {
			t.Fatalf("answer has a %q field", key)
		}
	}
	if lines, ok := r.body["lines"].([]any); !ok || len(lines) != 0 {
		t.Fatalf("lines %v", r.body["lines"])
	}

	f.do(t, "PUT", "/v1/meetups/"+m1+"/payments/Khanh", map[string]any{"is_paid": true}, org()...)
	r = f.do(t, "GET", share, nil, "X-Edit-Token", khanhTok)
	if r.body["is_paid"] != true || r.body["qr_state"] != "NOTHING_TO_TRANSFER" || r.body["qr_payload"] != nil {
		t.Fatalf("paid: %s", r.raw)
	}
	r = f.do(t, "GET", "/v1/meetups/"+m1+"/shares/Linh", nil, org()...)
	if r.code != 200 || r.body["is_payer"] != true || r.body["is_paid"] != true || r.body["qr_state"] != "NOTHING_TO_TRANSFER" {
		t.Fatalf("payer's own card: %d %s", r.code, r.raw)
	}
	if r := f.do(t, "GET", "/v1/meetups/"+m1+"/shares/Lan", nil, org()...); r.code != 403 {
		t.Fatalf("the organizer reads a guest's card: %d", r.code)
	}
}

func TestOrganizerPageCarriesAPayloadForEveryUnpaidShare(t *testing.T) {
	f := newFixture(t)
	f.bank(t)
	r := f.do(t, "PUT", "/v1/meetups/"+m1+"/split", panelOf(850000, "equal"), org()...)
	s := r.shares()
	if s[0]["qr_state"] != "NOTHING_TO_TRANSFER" || s[1]["qr_state"] != "READY" || s[1]["qr_payload"] == nil {
		t.Fatalf("shares %v", s)
	}
	for _, k := range []string{"bank", "bank_code", "bank_account_number", "bank_account_holder", "account_number"} {
		if _, has := r.body[k]; has {
			t.Fatalf("organizer body has %q", k)
		}
	}
	zero := f.do(t, "PUT", "/v1/meetups/"+m1+"/split", panelOf(0, "equal"), org()...)
	for _, x := range zero.shares() {
		if x["share"] != float64(0) || x["qr_payload"] != nil {
			t.Fatalf("nothing to pay: %v", x)
		}
	}
}

func TestTwoLastTicksSettleOnce(t *testing.T) {
	f := newFixture(t)
	f.do(t, "PUT", "/v1/meetups/"+m1+"/split", panelOf(850000, "equal"), org()...)
	f.do(t, "PUT", "/v1/meetups/"+m1+"/payments/Khanh", map[string]any{"is_paid": true}, org()...)
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i, n := range []string{"Lan", "Minh"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = f.do(t, "PUT", "/v1/meetups/"+m1+"/payments/"+n, map[string]any{"is_paid": true}, org()...).code
		}()
	}
	wg.Wait()
	if codes[0] != 200 || codes[1] != 200 {
		t.Fatalf("codes %v", codes)
	}
	if f.count(t, "SELECT count(*) FROM meetups WHERE id = $1 AND status = 'settled'", m1) != 1 || f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1 AND has_paid", m1) != 3 {
		t.Fatal("the meetup did not settle with all three ticks")
	}
	if n := f.count(t, "SELECT sum(share_amount)::int FROM meetup_people WHERE meetup_id = $1", m1); n != 850000 {
		t.Fatalf("stored shares add up to %d", n)
	}
}

func TestRefreshStoresSharesOnlyWithABill(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := pgx.BeginFunc(ctx, f.pool, func(tx pgx.Tx) error { return Refresh(ctx, tx, m1, time.Now()) }); err != nil {
		t.Fatal(err)
	}
	if f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1 AND share_amount <> 0", m1) != 0 {
		t.Fatal("refresh stored shares with no bill")
	}
	f.exec(t, "UPDATE meetups SET bill_total = 400000 WHERE id = $1", m1)
	if err := pgx.BeginFunc(ctx, f.pool, func(tx pgx.Tx) error { return Refresh(ctx, tx, m1, time.Now()) }); err != nil {
		t.Fatal(err)
	}
	if n := f.count(t, "SELECT sum(share_amount)::int FROM meetup_people WHERE meetup_id = $1", m1); n != 400000 {
		t.Fatalf("stored %d", n)
	}
}

func TestADownDatabaseIs503NotAFault(t *testing.T) {
	f := newFixture(t)
	f.pool.Close()
	if r := f.do(t, "GET", "/v1/meetups/"+m1+"/split", nil, org()...); r.code != 503 || r.errCode() != "UNAVAILABLE" {
		t.Fatalf("%d %s", r.code, r.raw)
	}
}
