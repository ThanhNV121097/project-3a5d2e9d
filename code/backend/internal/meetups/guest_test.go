package meetups_test

import (
	"crypto/sha256"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/meetups"
)

// guestMeetup opens a polling meetup of acctA with two far-off slots.
func (f *fixture) guestMeetup(t *testing.T) string {
	t.Helper()
	r := f.post(t, acctA, valid("Saturday catch-up"))
	want(t, r, http.StatusCreated)
	return r.body["id"].(string)
}

func (f *fixture) setStatus(t *testing.T, id, status string) {
	t.Helper()
	at, err := time.Parse(time.RFC3339, farA)
	if err != nil {
		t.Fatal(err)
	}
	f.exec(t, `UPDATE meetups SET status = $2, final_slot = $3, venue_id = 'hem-24' WHERE id = $1`, id, status, at)
}

func (f *fixture) answer(t *testing.T, meetup, name string, extra map[string]any, hdr ...string) reply {
	t.Helper()
	body := map[string]any{"meetup": meetup, "name": name, "free_slots": []string{farA}}
	for k, v := range extra {
		body[k] = v
	}
	return f.do(t, http.MethodPost, "/v1/responses", "application/json", body, hdr...)
}

func (f *fixture) change(t *testing.T, meetup, name, token string, area string) reply {
	t.Helper()
	body := map[string]any{"free_slots": []string{farB}, "area": area, "budget": "", "favourite": "", "dietary": ""}
	hdr := []string{}
	if token != "" {
		hdr = []string{"X-Edit-Token", token}
	}
	return f.do(t, http.MethodPut, "/v1/meetups/"+meetup+"/answers/"+name, "application/json", body, hdr...)
}

func (f *fixture) rsvp(t *testing.T, meetup, name, value string, hdr ...string) reply {
	t.Helper()
	return f.do(t, http.MethodPut, "/v1/meetups/"+meetup+"/rsvps/"+name, "application/json", map[string]any{"rsvp": value}, hdr...)
}

func (f *fixture) mine(t *testing.T, meetup, token string) reply {
	t.Helper()
	hdr := []string{}
	if token != "" {
		hdr = []string{"X-Edit-Token", token}
	}
	return f.do(t, http.MethodGet, "/v1/responses?meetup="+meetup, "", nil, hdr...)
}

func token(r reply) string {
	s, _ := r.body["edit_token"].(string)
	return s
}

func TestGuestAnswerIsStoredOnceAndKeptHashed(t *testing.T) {
	f := newFixture(t)
	m := f.guestMeetup(t)

	r := f.answer(t, m, " Khanh ", map[string]any{"area": "District 1", "rsvp": "going", "source": "owner", "id": "x"})
	want(t, r, http.StatusCreated)
	tok := token(r)
	id, _ := r.body["id"].(string)
	if len(tok) != 43 || r.body["rsvp"] != "pending" || r.body["name"] != "Khanh" || r.body["dietary"] != "" {
		t.Fatalf("body %v", r.body)
	}
	if r.header.Get("Location") != "/v1/responses/"+id || r.header.Get("Content-Type") != "application/json; charset=utf-8" {
		t.Errorf("headers %v", r.header)
	}
	if got := r.body["free_slots"].([]any); len(got) != 1 || got[0] != farA {
		t.Errorf("free_slots %v", got)
	}
	var stored []byte
	if err := f.pool.QueryRow(t.Context(), "SELECT edit_token_hash FROM meetup_people WHERE meetup_id = $1 AND name = 'Khanh'", m).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(tok))
	if string(stored) != string(sum[:]) {
		t.Error("the stored hash is not sha256 of the token")
	}
	if f.count(t, "SELECT count(*) FROM responses WHERE id = $1 AND source = 'app' AND rsvp = 'pending'", id) != 1 {
		t.Error("source and rsvp are the server's")
	}

	for _, area := range []string{"Anywhere", "District 3"} {
		put := f.change(t, m, "Khanh", tok, area)
		want(t, put, http.StatusOK)
		if put.body["area"] != area || put.body["free_slots"].([]any)[0] != farB || put.body["edit_token"] != nil {
			t.Errorf("put %v", put.body)
		}
	}
	if n := f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1 AND name_key = 'khanh'", m); n != 1 {
		t.Errorf("%d people named Khanh", n)
	}
	people := f.do(t, http.MethodGet, "/v1/meetups/"+m, "", nil, "X-Test-Account", acctA).body["people"].([]any)
	if len(people) != 2 {
		t.Errorf("people %v", people)
	}
}

func TestGuestCannotChangeOrClaimAnotherName(t *testing.T) {
	f := newFixture(t)
	m := f.guestMeetup(t)
	khanh := f.answer(t, m, "Khanh", map[string]any{"area": "District 1", "dietary": "shellfish"})
	tok := token(khanh)

	other := strings.Repeat("A", 43)
	for _, hdr := range [][]string{nil, {"X-Edit-Token", other}, {"X-Edit-Token", "short"}} {
		var r reply
		if hdr == nil {
			r = f.change(t, m, "Khanh", "", "Anywhere")
		} else {
			r = f.change(t, m, "Khanh", hdr[1], "Anywhere")
		}
		if r.code != http.StatusForbidden || r.errCode() != "PERMISSION_DENIED" {
			t.Errorf("%v: %d %v", hdr, r.code, r.body)
		}
	}
	own := f.mine(t, m, tok).body["items"].([]any)
	if len(own) != 1 || own[0].(map[string]any)["area"] != "District 1" {
		t.Errorf("answer changed: %v", own)
	}

	taken := f.answer(t, m, " khanh ", nil, "X-Edit-Token", other)
	if taken.code != http.StatusConflict || !taken.problem("", "NAME_TAKEN") {
		t.Errorf("taken: %d %v", taken.code, taken.body)
	}
	if again := f.answer(t, m, "Khanh", nil, "X-Edit-Token", tok); again.code != http.StatusConflict {
		t.Errorf("a second answer under the same name: %d", again.code)
	}
	if f.rsvp(t, m, "Khanh", "going").code != http.StatusConflict {
		t.Error("polling meetups take no RSVP")
	}
	if r := f.do(t, http.MethodPut, "/v1/meetups/"+m+"/answers/Nobody", "application/json",
		map[string]any{"free_slots": []string{}, "area": "", "budget": "", "favourite": "", "dietary": ""}); r.code != http.StatusNotFound {
		t.Errorf("unknown name: %d %v", r.code, r.body)
	}
}

func TestGuestReadsOnlyTheirOwnAnswer(t *testing.T) {
	f := newFixture(t)
	m := f.guestMeetup(t)
	a := token(f.answer(t, m, "Khanh", map[string]any{"dietary": "shellfish"}))
	b := token(f.answer(t, m, "Linh2", map[string]any{"dietary": "no peanuts"}))

	for tok, wantName := range map[string]string{a: "Khanh", b: "Linh2"} {
		r := f.mine(t, m, tok)
		items := r.body["items"].([]any)
		if r.body["total"] != float64(1) || len(items) != 1 || items[0].(map[string]any)["name"] != wantName {
			t.Errorf("%s reads %v", wantName, r.body)
		}
		if strings.Contains(strings.ToLower(jsonOf(r)), map[string]string{"Khanh": "peanuts", "Linh2": "shellfish"}[wantName]) {
			t.Errorf("%s reads another's dietary", wantName)
		}
	}
	for _, tok := range []string{"", strings.Repeat("B", 43), "bad"} {
		if r := f.mine(t, m, tok); r.code != http.StatusOK || r.body["total"] != float64(0) {
			t.Errorf("token %q reads %d %v", tok, r.code, r.body)
		}
	}
	id := f.mine(t, m, a).body["items"].([]any)[0].(map[string]any)["id"].(string)
	for _, c := range []struct{ method, token string }{{http.MethodDelete, ""}, {http.MethodDelete, a}, {http.MethodPut, a}} {
		hdr := []string{}
		if c.token != "" {
			hdr = []string{"X-Edit-Token", c.token}
		}
		if r := f.do(t, c.method, "/v1/responses/"+id, "application/json", map[string]any{"area": "x"}, hdr...); r.code != http.StatusUnauthorized {
			t.Errorf("%s %q: %d", c.method, c.token, r.code)
		}
	}
	if r := f.do(t, http.MethodDelete, "/v1/meetups/"+m+"/answers/Khanh", "", nil, "X-Edit-Token", a); r.code < 400 {
		t.Errorf("a guest delete exists: %d", r.code)
	}
	if f.count(t, "SELECT count(*) FROM responses WHERE id = $1", id) != 1 {
		t.Error("the answer was deleted")
	}
}

func jsonOf(r reply) string {
	var sb strings.Builder
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			for k, e := range x {
				sb.WriteString(k + " ")
				walk(e)
			}
		case []any:
			for _, e := range x {
				walk(e)
			}
		case string:
			sb.WriteString(x + " ")
		}
	}
	walk(r.body)
	return sb.String()
}

func TestGuestValidation(t *testing.T) {
	f := newFixture(t)
	m := f.guestMeetup(t)
	for _, c := range []struct {
		name  string
		extra map[string]any
		field string
		code  string
	}{
		{"empty name", map[string]any{"name": ""}, "name", "REQUIRED"},
		{"blank name", map[string]any{"name": "   "}, "name", "REQUIRED"},
		{"31 characters", map[string]any{"name": strings.Repeat("K", 31)}, "name", "TOO_LONG"},
		{"favourite 81", map[string]any{"favourite": strings.Repeat("c", 81)}, "favourite", "TOO_LONG"},
		{"dietary 121", map[string]any{"dietary": strings.Repeat("c", 121)}, "dietary", "TOO_LONG"},
		{"unknown area", map[string]any{"area": "Mars"}, "area", "NOT_ALLOWED"},
		{"unknown budget", map[string]any{"budget": "100-200"}, "budget", "NOT_ALLOWED"},
		{"not a slot", map[string]any{"free_slots": []string{"2099-12-26T12:00:00+07:00"}}, "free_slots[0]", "NOT_IN_MEETUP"},
		{"bad moment", map[string]any{"free_slots": []string{"soon"}}, "free_slots[0]", "INVALID_FORMAT"},
		{"repeated", map[string]any{"free_slots": []string{farA, "2099-12-26T08:00:00Z"}}, "free_slots[1]", "NOT_UNIQUE"},
		{"unknown meetup", map[string]any{"meetup": "nope"}, "meetup", "UNKNOWN_REFERENCE"},
	} {
		body := map[string]any{"meetup": m, "name": "Khanh", "free_slots": []string{farA}}
		for k, v := range c.extra {
			body[k] = v
		}
		r := f.do(t, http.MethodPost, "/v1/responses", "application/json", body)
		if r.code != http.StatusUnprocessableEntity || r.errCode() != "VALIDATION_FAILED" || !r.problem(c.field, c.code) {
			t.Errorf("%s: %d %v", c.name, r.code, r.body)
		}
	}
	long := f.answer(t, m, strings.Repeat("K", 30), map[string]any{"favourite": strings.Repeat("c", 80), "dietary": strings.Repeat("c", 120)})
	want(t, long, http.StatusCreated)

	all := f.answer(t, m, "", map[string]any{"area": "Mars", "favourite": strings.Repeat("c", 81)})
	if !all.problem("name", "REQUIRED") || !all.problem("area", "NOT_ALLOWED") || !all.problem("favourite", "TOO_LONG") {
		t.Errorf("not all reported: %v", all.body)
	}
	if f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1", m) != 2 {
		t.Error("a refused request stored a person")
	}

	if r := f.answer(t, m, "Dana", map[string]any{"contact": "d@example.com"}); r.code != http.StatusBadRequest || !r.problem("contact", "UNKNOWN_FIELD") {
		t.Errorf("contact: %d %v", r.code, r.body)
	}
	if r := f.do(t, http.MethodPost, "/v1/responses", "text/plain", `{"meetup":"`+m+`","name":"Dana"}`); r.code != http.StatusBadRequest || r.errCode() != "MALFORMED_REQUEST" {
		t.Errorf("text/plain: %d %v", r.code, r.body)
	}
	put := f.do(t, http.MethodPut, "/v1/meetups/"+m+"/answers/Khanh", "application/json", map[string]any{"area": "x", "name": "Z"})
	if put.code != http.StatusBadRequest || !put.problem("name", "UNKNOWN_FIELD") {
		t.Errorf("name in a PUT body: %d %v", put.code, put.body)
	}
	missing := f.do(t, http.MethodPut, "/v1/meetups/"+m+"/answers/Khanh", "application/json", map[string]any{"area": ""})
	if missing.code != http.StatusUnprocessableEntity || !missing.problem("free_slots", "REQUIRED") || !missing.problem("dietary", "REQUIRED") {
		t.Errorf("missing keys: %d %v", missing.code, missing.body)
	}
}

func TestGuestWritesStopWhenTheTimeIsLocked(t *testing.T) {
	f := newFixture(t)
	m := f.guestMeetup(t)
	tok := token(f.answer(t, m, "Khanh", nil))
	f.setStatus(t, m, "scheduled")

	if r := f.answer(t, m, "Dana", nil); r.code != http.StatusConflict || !r.problem("", "SURVEY_CLOSED") {
		t.Errorf("post: %d %v", r.code, r.body)
	}
	if r := f.change(t, m, "Khanh", tok, "Anywhere"); r.code != http.StatusConflict || !r.problem("", "SURVEY_CLOSED") {
		t.Errorf("put: %d %v", r.code, r.body)
	}
	if f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1 AND name = 'Dana'", m) != 0 {
		t.Error("a refused answer left a person")
	}
}

func TestRsvp(t *testing.T) {
	f := newFixture(t)
	m := f.guestMeetup(t)
	khanh := token(f.answer(t, m, "Khanh", nil))
	hanh := token(f.answer(t, m, "Hanh", nil))
	f.exec(t, `INSERT INTO meetup_people (meetup_id, name, position) VALUES ($1, 'Minh2', 9)`, m)
	f.setStatus(t, m, "scheduled")

	going := f.rsvp(t, m, "Khanh", "going", "X-Edit-Token", khanh)
	want(t, going, http.StatusOK)
	if going.body["name"] != "Khanh" || going.body["rsvp"] != "going" || going.body["edit_token"] != nil {
		t.Errorf("going %v", going.body)
	}
	want(t, f.rsvp(t, m, "Khanh", "not-going", "X-Edit-Token", khanh), http.StatusOK)
	if got := f.mine(t, m, khanh).body["items"].([]any)[0].(map[string]any)["rsvp"]; got != "not-going" {
		t.Errorf("rsvp %v", got)
	}

	for _, hdr := range [][]string{nil, {"X-Edit-Token", khanh}} {
		if r := f.rsvp(t, m, "Hanh", "going", hdr...); r.code != http.StatusForbidden || r.errCode() != "PERMISSION_DENIED" {
			t.Errorf("another's rsvp %v: %d %v", hdr, r.code, r.body)
		}
	}
	if got := f.mine(t, m, hanh).body["items"].([]any)[0].(map[string]any)["rsvp"]; got != "pending" {
		t.Errorf("hanh's rsvp moved: %v", got)
	}
	if r := f.rsvp(t, m, "Khanh", "pending", "X-Edit-Token", khanh); r.code != http.StatusUnprocessableEntity || !r.problem("rsvp", "NOT_ALLOWED") {
		t.Errorf("pending: %d %v", r.code, r.body)
	}

	// A name nobody holds becomes a person with a name-only answer.
	made := f.rsvp(t, m, "Dana", "going")
	want(t, made, http.StatusCreated)
	if len(token(made)) != 43 || made.body["name"] != "Dana" {
		t.Errorf("created %v", made.body)
	}
	own := f.mine(t, m, token(made))
	if own.body["total"] != float64(1) || len(own.body["items"].([]any)[0].(map[string]any)["free_slots"].([]any)) != 0 {
		t.Errorf("name-only answer %v", own.body)
	}
	// A listed name nobody answered under is claimed by the first device; the organizer's own row is not.
	claimed := f.rsvp(t, m, "Minh2", "not-going")
	want(t, claimed, http.StatusCreated)
	if len(token(claimed)) != 43 {
		t.Errorf("claim %v", claimed.body)
	}
	if r := f.rsvp(t, m, "Minh2", "going"); r.code != http.StatusForbidden {
		t.Errorf("second claim: %d", r.code)
	}
	if r := f.rsvp(t, m, "Linh", "going"); r.code != http.StatusForbidden {
		t.Errorf("organizer's name claimed without the session: %d", r.code)
	}
	org := f.rsvp(t, m, "Linh", "going", "X-Test-Account", acctA)
	want(t, org, http.StatusCreated)
	if len(token(org)) != 43 {
		t.Errorf("organizer token %v", org.body)
	}

	f.setStatus(t, m, "settled")
	if r := f.rsvp(t, m, "Khanh", "going", "X-Edit-Token", khanh); r.code != http.StatusConflict || !r.problem("", "MEETUP_SETTLED") {
		t.Errorf("settled: %d %v", r.code, r.body)
	}
	if r := f.rsvp(t, "nope", "Khanh", "going"); r.code != http.StatusNotFound {
		t.Errorf("unknown meetup: %d", r.code)
	}
}

func TestAddsShareTheHourlyAllowance(t *testing.T) {
	f := newFixture(t)
	m := f.guestMeetup(t)
	var tok string
	for i := range 20 {
		r := f.answer(t, m, "Test"+string(rune('A'+i)), nil)
		want(t, r, http.StatusCreated)
		if i == 0 {
			tok = token(r)
		}
	}
	want(t, f.change(t, m, "TestA", tok, "Anywhere"), http.StatusOK)
	over := f.answer(t, m, "Test21", nil)
	if over.code != http.StatusTooManyRequests || over.errCode() != "RATE_LIMITED" || over.header.Get("Retry-After") == "" {
		t.Errorf("21st: %d %v %v", over.code, over.body, over.header)
	}
	if f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1 AND name = 'Test21'", m) != 0 {
		t.Error("the refused add stored a person")
	}
}

func TestTwoDevicesClaimOneName(t *testing.T) {
	f := newFixture(t)
	m := f.guestMeetup(t)
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = f.answer(t, m, "Khanh", nil).code
		}()
	}
	wg.Wait()
	created, taken := 0, 0
	for _, c := range codes {
		switch c {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			taken++
		}
	}
	if created != 1 || taken != 1 {
		t.Errorf("statuses %v", codes)
	}
	if f.count(t, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1 AND name_key = 'khanh'", m) != 1 {
		t.Error("two people hold one name")
	}
}

func TestNameCheck(t *testing.T) {
	f := newFixture(t)
	m := f.guestMeetup(t)
	code := f.do(t, http.MethodGet, "/v1/meetups/"+m, "", nil, "X-Test-Account", acctA).body["code"].(string)
	tok := token(f.answer(t, m, "Khanh", nil))
	check := func(name string, hdr ...string) reply {
		return f.do(t, http.MethodGet, "/v1/meetups/"+m+"/name-checks?code="+code+"&name="+name, "", nil, hdr...)
	}
	for _, c := range []struct {
		name, state string
		hdr         []string
	}{{"Dana", "FREE", nil}, {"khanh", "TAKEN", nil}, {"Khanh", "YOURS", []string{"X-Edit-Token", tok}}, {"Linh", "YOURS", []string{"X-Test-Account", acctA}}} {
		if r := check(c.name, c.hdr...); r.code != http.StatusOK || r.body["name_state"] != c.state {
			t.Errorf("%s: %d %v", c.name, r.code, r.body)
		}
	}
	if r := f.do(t, http.MethodGet, "/v1/meetups/"+m+"/name-checks?code=wrong&name=Dana", "", nil); r.code != http.StatusNotFound {
		t.Errorf("wrong code: %d", r.code)
	}
	if r := f.do(t, http.MethodGet, "/v1/meetups/"+m+"/name-checks?code="+code+"&name=Dana&x=1", "", nil); r.code != http.StatusUnprocessableEntity {
		t.Errorf("unknown parameter: %d", r.code)
	}
	if r := f.do(t, http.MethodGet, "/v1/meetups?code=nope", "", nil); r.code != http.StatusOK || len(r.body["items"].([]any)) != 0 {
		t.Errorf("unknown invite: %d %v", r.code, r.body)
	}
}

func TestIssuedTokenShape(t *testing.T) {
	raw, hash := meetups.IssueToken()
	sum := sha256.Sum256([]byte(raw))
	if len(raw) != 43 || string(hash) != string(sum[:]) {
		t.Errorf("token %q", raw)
	}
}

// hasCode says whether the error names a detail with this code and no field.
func (r reply) hasCode(code string) bool {
	e, _ := r.body["error"].(map[string]any)
	list, _ := e["details"].([]any)
	for _, d := range list {
		if m, _ := d.(map[string]any); m["code"] == code {
			return true
		}
	}
	return false
}
