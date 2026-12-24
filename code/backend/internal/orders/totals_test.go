package orders

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func org(acct string) []string { return []string{"X-Test-Account", acct} }

func order(t *testing.T, f *fixture, meetup, person string, lines ...map[string]any) string {
	t.Helper()
	r := f.do(t, http.MethodPost, "/v1/orders", cartOf(meetup, person, lines...))
	want(t, r, http.StatusCreated)
	return r.token()
}

func (f *fixture) totals(t *testing.T, meetup string, hdr ...string) reply {
	t.Helper()
	return f.do(t, http.MethodGet, "/v1/meetups/"+meetup+"/order-totals", nil, hdr...)
}

func (f *fixture) lockOrders(t *testing.T, meetup string, body any, hdr ...string) reply {
	t.Helper()
	return f.do(t, http.MethodPost, "/v1/meetups/"+meetup+"/lock-orders", body, hdr...)
}

func (f *fixture) status(t *testing.T, meetup string) string {
	t.Helper()
	var s string
	if err := f.pool.QueryRow(t.Context(), "SELECT status FROM meetups WHERE id = $1", meetup).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func list(v any) []any { l, _ := v.([]any); return l }

func names(v any) []string {
	var out []string
	for _, x := range list(v) {
		switch e := x.(type) {
		case string:
			out = append(out, e)
		case map[string]any:
			out = append(out, e["name"].(string))
		}
	}
	return out
}

func TestTotalsByPersonAndByDrink(t *testing.T) {
	f := newFixture(t)
	f.exec(t, "INSERT INTO meetup_people (meetup_id, name, position) VALUES ($1, 'Mai', 5)", m1)
	order(t, f, m1, "Lan", cup("t-b", "M", 50, "regular", 2))
	order(t, f, m1, "Ân", cup("t-a", "L", 30, "less", 1))
	order(t, f, m1, "Khanh", cup("t-b", "M", 50, "regular", 1), cup("t-a", "M", 50, "regular", 1))

	r := f.totals(t, m1, org(acctA)...)
	want(t, r, http.StatusOK)
	if r.body["cups"] != float64(5) || r.body["total"] != float64(70000+50000+35000+40000) {
		t.Fatalf("figures %v", r.body)
	}
	if r.body["title"] != "Order test" || r.body["status"] != "scheduled" {
		t.Errorf("title/status %v %v", r.body["title"], r.body["status"])
	}
	// Names sort without accents: Ân sits as "an", before Khanh and Lan.
	if got := names(r.body["by_person"]); strings.Join(got, ",") != "Ân,Khanh,Lan" {
		t.Errorf("people %v", got)
	}
	if got := names(r.body["waiting_for"]); strings.Join(got, ",") != "Linh,Mai" {
		t.Errorf("waiting %v", got)
	}
	khanh := list(r.body["by_person"])[1].(map[string]any)
	if khanh["total"] != float64(75000) || len(list(khanh["lines"])) != 2 {
		t.Errorf("Khanh %v", khanh)
	}
	line := list(khanh["lines"])[0].(map[string]any)
	for _, k := range []string{"item", "item_name", "size", "sugar", "ice", "note", "qty", "price", "line_total"} {
		if _, ok := line[k]; !ok {
			t.Errorf("line lacks %s: %v", k, line)
		}
	}
	// t-b M 50 regular: Lan 2 + Khanh 1 is one row of 3 cups for both, first.
	drinks := list(r.body["by_drink"])
	first := drinks[0].(map[string]any)
	if len(drinks) != 3 || first["item"] != "t-b" || first["cups"] != float64(3) || first["amount"] != float64(105000) || strings.Join(names(first["for"]), ",") != "Khanh,Lan" {
		t.Errorf("by_drink %v", drinks)
	}
	// Ties on cups follow the drink's name: "Test A" M before "Test A" L by item, size.
	if a, b := drinks[1].(map[string]any), drinks[2].(map[string]any); a["size"] != "L" || b["size"] != "M" {
		t.Errorf("ties %v %v", a, b)
	}
	h := r.header
	if h.Get("Cache-Control") != "no-store" || h.Get("Vary") != "Cookie" || h.Get("X-Request-Id") == "" || h.Get("Content-Type") != "application/json; charset=utf-8" {
		t.Errorf("headers %v", h)
	}
}

func TestTotalsKeepTheStoredPriceAndAnEmptyMeetup(t *testing.T) {
	f := newFixture(t)
	empty := f.totals(t, m1, org(acctA)...)
	want(t, empty, http.StatusOK)
	if empty.body["cups"] != float64(0) || empty.body["total"] != float64(0) ||
		len(list(empty.body["by_person"])) != 0 || len(list(empty.body["by_drink"])) != 0 || strings.Join(names(empty.body["waiting_for"]), ",") != "Linh" {
		t.Errorf("empty %v", empty.body)
	}
	if empty.body["by_person"] == nil || empty.body["by_drink"] == nil || empty.body["waiting_for"] == nil {
		t.Error("an empty list was answered as null")
	}

	order(t, f, m1, "Lan", cup("t-b", "M", 50, "regular", 2))
	f.exec(t, "UPDATE menu_items SET price = 60000 WHERE id = 't-b'")
	r := f.totals(t, m1, org(acctA)...)
	line := list(list(r.body["by_person"])[0].(map[string]any)["lines"])[0].(map[string]any)
	if r.body["total"] != float64(70000) || line["price"] != float64(35000) || line["line_total"] != float64(70000) {
		t.Errorf("a menu change re-priced a stored line: %v", r.body)
	}
}

func TestTotalsCredentials(t *testing.T) {
	f := newFixture(t)
	order(t, f, m1, "Lan", cup("t-b", "M", 50, "regular", 1))
	f.meetup(t, "m-poll", "polling")

	cases := []struct {
		name string
		path string
		hdr  []string
		code int
		err  string
	}{
		{"no session", m1, nil, 401, "UNAUTHENTICATED"},
		{"token alone", m1, tok(strings.Repeat("A", 43)), 403, "PERMISSION_DENIED"},
		{"another organizer", m1, org(acctB), 404, "NOT_FOUND"},
		{"unknown meetup", "nope", org(acctA), 404, "NOT_FOUND"},
		{"admin", m1, []string{"X-Test-Admin", "1"}, 200, ""},
		{"organizer with a token", m1, append(org(acctA), tok("x")...), 200, ""},
		{"polling meetup", "m-poll", org(acctA), 200, ""},
	}
	for _, c := range cases {
		r := f.totals(t, c.path, c.hdr...)
		if r.code != c.code || (c.err != "" && r.errCode() != c.err) {
			t.Errorf("%s: %d %v", c.name, r.code, r.body)
		}
		if c.code != 200 && r.body["by_person"] != nil {
			t.Errorf("%s: a refusal carried orders", c.name)
		}
	}
	// A sample meetup has no account: nobody's but the admin's.
	f.exec(t, "UPDATE meetups SET account_id = NULL WHERE id = $1", m1)
	if r := f.totals(t, m1, org(acctA)...); r.code != 404 {
		t.Errorf("sample: %d", r.code)
	}
	if r := f.do(t, http.MethodGet, "/v1/meetups/"+m1+"/order-totals?page=2", nil, org(acctA)...); r.code != 422 || !r.problem("page", "UNKNOWN_PARAMETER") {
		t.Errorf("parameter: %d %v", r.code, r.body)
	}
}

func TestLockMovesScheduledToLockedAndRefusesEveryWrite(t *testing.T) {
	f := newFixture(t)
	khanh := order(t, f, m1, "Khanh", cup("t-b", "M", 50, "regular", 2))
	order(t, f, m1, "Lan", cup("t-a", "M", 50, "regular", 1))
	before := f.stored(t, m1)

	// Nothing changes until the lock; a refused lock changes nothing.
	want(t, f.lockOrders(t, "nope", `{}`, org(acctA)...), http.StatusNotFound)
	want(t, f.lockOrders(t, m1, `[]`, org(acctA)...), http.StatusBadRequest)
	want(t, f.do(t, http.MethodPost, "/v1/meetups/"+m1+"/lock-orders", "x", append(org(acctA), "Content-Type", "text/plain")...), http.StatusBadRequest)
	want(t, f.lockOrders(t, m1, `{}`), http.StatusUnauthorized)
	want(t, f.lockOrders(t, m1, `{}`, tok(khanh)...), http.StatusForbidden)
	want(t, f.lockOrders(t, m1, `{}`, org(acctB)...), http.StatusNotFound)
	if r := f.lockOrders(t, m1, `{"status":"orders-locked"}`, org(acctA)...); r.code != 400 || r.errCode() != "MALFORMED_REQUEST" || !r.problem("status", "UNKNOWN_FIELD") {
		t.Errorf("unknown field: %d %v", r.code, r.body)
	}
	if f.status(t, m1) != "scheduled" || f.count(t, "SELECT count(*) FROM meetups WHERE id = $1 AND orders_locked_at IS NOT NULL", m1) != 0 {
		t.Fatal("a refused lock changed the meetup")
	}

	r := f.lockOrders(t, m1, `{}`, org(acctA)...)
	want(t, r, http.StatusOK)
	if r.body["status"] != "orders-locked" || r.header.Get("Cache-Control") != "no-store" {
		t.Errorf("lock %v %v", r.body["status"], r.header)
	}
	var at time.Time
	if err := f.pool.QueryRow(t.Context(), "SELECT orders_locked_at FROM meetups WHERE id = $1", m1).Scan(&at); err != nil {
		t.Fatal(err)
	}

	// Locking twice leaves it as it was, with no error and the same moment; an empty body is allowed.
	again := f.do(t, http.MethodPost, "/v1/meetups/"+m1+"/lock-orders", nil, org(acctA)...)
	want(t, again, http.StatusOK)
	var at2 time.Time
	if err := f.pool.QueryRow(t.Context(), "SELECT orders_locked_at FROM meetups WHERE id = $1", m1).Scan(&at2); err != nil {
		t.Fatal(err)
	}
	if !at.Equal(at2) || again.body["status"] != "orders-locked" {
		t.Errorf("repeat moved the lock: %v %v", at, at2)
	}
	// The answer and the meetup record both carry the lock moment, and it is the stored one.
	for name, rec := range map[string]map[string]any{"lock answer": r.body, "repeat answer": again.body, "GET meetup": f.do(t, http.MethodGet, "/v1/meetups/"+m1, nil, org(acctA)...).body} {
		got, ok := rec["orders_locked_at"].(string)
		if !ok {
			t.Errorf("%s has no orders_locked_at: %v", name, rec)
			continue
		}
		if parsed, err := time.Parse(time.RFC3339, got); err != nil || !parsed.Equal(at.Truncate(time.Second)) {
			t.Errorf("%s orders_locked_at %q, stored %v (%v)", name, got, at, err)
		}
	}

	// Every order write is now a 409, whoever sends it; the lines stay.
	for name, w := range map[string]reply{
		"guest add":    f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Hoa", cup("t-a", "M", 50, "regular", 1))),
		"owner add":    f.do(t, http.MethodPost, "/v1/orders", cartOf(m1, "Organizer", cup("t-a", "M", 50, "regular", 1)), org(acctA)...),
		"guest change": f.put(t, m1, "Khanh", lines(cup("t-a", "M", 50, "regular", 1)), tok(khanh)...),
		"guest remove": f.do(t, http.MethodDelete, "/v1/meetups/"+m1+"/orders/Khanh", nil, tok(khanh)...),
	} {
		if w.code != http.StatusConflict || !w.detail("ORDERS_LOCKED") {
			t.Errorf("%s: %d %v", name, w.code, w.body)
		}
	}
	if f.stored(t, m1) != before || f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1 AND name = 'Hoa'", m1) != 0 {
		t.Error("an order changed after the lock")
	}
	if tot := f.totals(t, m1, org(acctA)...); tot.body["cups"] != float64(3) || tot.body["status"] != "orders-locked" {
		t.Errorf("totals after the lock %v", tot.body)
	}
}

func TestLockStateRules(t *testing.T) {
	f := newFixture(t)
	f.meetup(t, "m-poll", "polling")
	if r := f.lockOrders(t, "m-poll", `{}`, org(acctA)...); r.code != 409 || !r.detail("NOT_LOCKED_YET") {
		t.Errorf("polling: %d %v", r.code, r.body)
	}
	if f.status(t, "m-poll") != "polling" {
		t.Error("polling moved")
	}

	// Settled is answered as it is; an admin-set lock gets its moment, once.
	f.exec(t, "UPDATE meetups SET status = 'settled', orders_locked_at = NULL WHERE id = $1", m1)
	if r := f.lockOrders(t, m1, `{}`, org(acctA)...); r.code != 200 || r.body["status"] != "settled" {
		t.Errorf("settled: %d %v", r.code, r.body)
	}
	if f.count(t, "SELECT count(*) FROM meetups WHERE id = $1 AND orders_locked_at IS NULL", m1) != 1 {
		t.Error("settled meetup was written")
	}
	f.exec(t, "UPDATE meetups SET status = 'orders-locked' WHERE id = $1", m1)
	want(t, f.lockOrders(t, m1, `{}`, "X-Test-Admin", "1"), http.StatusOK)
	if f.count(t, "SELECT count(*) FROM meetups WHERE id = $1 AND orders_locked_at IS NOT NULL", m1) != 1 {
		t.Error("the repeat did not fill the lock moment")
	}
}

func TestFailedAfterLockRollsTheLockBack(t *testing.T) {
	f := newFixture(t)
	f.afterLock = func() error { return errors.New("billing refresh failed") }
	r := f.lockOrders(t, m1, `{}`, org(acctA)...)
	if r.code != http.StatusInternalServerError || r.errCode() != "INTERNAL" {
		t.Fatalf("hook failure: %d %v", r.code, r.body)
	}
	if f.status(t, m1) != "scheduled" || f.count(t, "SELECT count(*) FROM meetups WHERE id = $1 AND orders_locked_at IS NOT NULL", m1) != 0 {
		t.Error("a failed lock was kept")
	}
	f.afterLock = nil
	want(t, f.lockOrders(t, m1, `{}`, org(acctA)...), http.StatusOK)
}

func TestLockAnswersUnavailableWhenTheDatabaseIsGone(t *testing.T) {
	f := newFixture(t)
	f.pool.Close()
	for name, r := range map[string]reply{
		"lock":   f.lockOrders(t, m1, `{}`, "X-Test-Admin", "1"),
		"totals": f.totals(t, m1, "X-Test-Admin", "1"),
	} {
		if r.code != http.StatusServiceUnavailable || r.errCode() != "UNAVAILABLE" {
			t.Errorf("%s: %d %v", name, r.code, r.body)
		}
	}
}
