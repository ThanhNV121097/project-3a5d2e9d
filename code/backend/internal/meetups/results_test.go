package meetups_test

import (
	"net/http"
	"sync"
	"testing"
)

func (f *fixture) get(t *testing.T, id string, hdr ...string) reply {
	t.Helper()
	return f.do(t, http.MethodGet, "/v1/my-meetups/"+id, "", nil, hdr...)
}

func (f *fixture) lock(t *testing.T, id string, body any, hdr ...string) reply {
	t.Helper()
	return f.do(t, http.MethodPost, "/v1/meetups/"+id+"/lock", "application/json", body, hdr...)
}

func (f *fixture) channel(t *testing.T, id string, body any, hdr ...string) reply {
	t.Helper()
	return f.do(t, http.MethodPut, "/v1/meetups/"+id+"/reminder-channel", "application/json", body, hdr...)
}

func (f *fixture) status(t *testing.T, id string) string {
	t.Helper()
	var s string
	if err := f.pool.QueryRow(t.Context(), "SELECT status FROM meetups WHERE id = $1", id).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func acct(a string) []string { return []string{"X-Test-Account", a} }

func TestOwnMeetupRead(t *testing.T) {
	f := newFixture(t)
	id := f.guestMeetup(t)

	r := f.get(t, id, acct(acctA)...)
	want(t, r, http.StatusOK)
	slots, _ := r.body["slots"].([]any)
	if r.body["id"] != id || r.body["status"] != "polling" || len(slots) != 2 || slots[0] != farA || r.body["reminder_channel"] != "email" {
		t.Errorf("body %v", r.body)
	}
	for _, k := range []string{"final_slot", "venue", "_source"} {
		if _, has := r.body[k]; has {
			t.Errorf("%s present while polling", k)
		}
	}
	if _, has := r.body["bill_total"]; !has {
		t.Error("the owner reads the private fields")
	}
	if r.header.Get("Cache-Control") != "no-store" || r.header.Get("Content-Type") != "application/json; charset=utf-8" {
		t.Errorf("headers %v", r.header)
	}

	for name, c := range map[string]struct {
		id  string
		hdr []string
	}{
		"another organizer": {id, acct(acctB)},
		"unknown id":        {"00000000-0000-0000-0000-000000000000", acct(acctA)},
		"a sample meetup":   {"m-sat", acct(acctA)},
	} {
		if r := f.get(t, c.id, c.hdr...); r.code != http.StatusNotFound || r.errCode() != "NOT_FOUND" || r.body["title"] != nil {
			t.Errorf("%s: %d %v", name, r.code, r.body)
		}
	}
	for name, hdr := range map[string][]string{
		"no credential": nil,
		"admin only":    {"X-Test-Admin", "1"},
		"guest token":   {"X-Edit-Token", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"},
	} {
		if r := f.get(t, id, hdr...); r.code != http.StatusUnauthorized || r.errCode() != "UNAUTHENTICATED" || r.body["title"] != nil {
			t.Errorf("%s: %d %v", name, r.code, r.body)
		}
	}
	if r := f.do(t, http.MethodGet, "/v1/my-meetups/"+id+"?expand=answers", "", nil, acct(acctA)...); r.code != http.StatusUnprocessableEntity || !r.problem("expand", "UNKNOWN_PARAMETER") {
		t.Errorf("unknown parameter: %d %v", r.code, r.body)
	}
	if r := f.do(t, http.MethodGet, "/v1/meetups/"+id+"/results", "", nil, acct(acctA)...); r.code != http.StatusNotFound {
		t.Errorf("results is withdrawn: %d", r.code)
	}
	if r := f.do(t, http.MethodGet, "/api/v1/my-meetups/"+id, "", nil, acct(acctA)...); r.code != http.StatusNotFound {
		t.Errorf("nothing is mounted under /api: %d", r.code)
	}
}

func TestLockSavesTheTimeAndVenueAndClosesTheSurvey(t *testing.T) {
	f := newFixture(t)
	id := f.guestMeetup(t)
	f.answer(t, id, "Khanh", nil)
	before := f.get(t, id, acct(acctA)...).body["updated_at"]

	// The same instant in another offset is the same time.
	r := f.lock(t, id, map[string]any{"final_slot": "2099-12-27T03:00:00Z", "venue": "hem-24"}, acct(acctA)...)
	want(t, r, http.StatusOK)
	if r.body["status"] != "scheduled" || r.body["final_slot"] != farB || r.body["venue"] != "hem-24" || r.body["updated_at"] == before {
		t.Errorf("body %v", r.body)
	}
	if r.header.Get("Cache-Control") != "no-store" || r.header.Get("Content-Type") != "application/json; charset=utf-8" {
		t.Errorf("headers %v", r.header)
	}
	if got := f.get(t, id, acct(acctA)...); got.body["status"] != "scheduled" || got.body["final_slot"] != farB || got.body["venue"] != "hem-24" {
		t.Errorf("read back %v", got.body)
	}
	code := r.body["code"].(string)
	pub := f.do(t, http.MethodGet, "/v1/meetups?code="+code, "", nil)
	items, _ := pub.body["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["final_slot"] != farB {
		t.Errorf("the guest page reads %v", pub.body)
	}
	if late := f.answer(t, id, "Dana", nil); late.code != http.StatusConflict || !late.hasCode("SURVEY_CLOSED") {
		t.Errorf("a late answer: %d %v", late.code, late.body)
	}
}

func TestLockValidationNamesEveryProblem(t *testing.T) {
	f := newFixture(t)
	id := f.guestMeetup(t)
	for _, c := range []struct {
		name  string
		body  map[string]any
		field string
		code  string
	}{
		{"not proposed", map[string]any{"final_slot": "2099-12-26T16:00:00+07:00", "venue": "hem-24"}, "final_slot", "NOT_IN_MEETUP"},
		{"fractional seconds", map[string]any{"final_slot": "2099-12-26T15:00:00.5+07:00", "venue": "hem-24"}, "final_slot", "NOT_IN_MEETUP"},
		{"not a moment", map[string]any{"final_slot": "tomorrow", "venue": "hem-24"}, "final_slot", "INVALID_FORMAT"},
		{"blank slot", map[string]any{"final_slot": "  ", "venue": "hem-24"}, "final_slot", "REQUIRED"},
		{"null slot", map[string]any{"final_slot": nil, "venue": "hem-24"}, "final_slot", "REQUIRED"},
		{"missing venue", map[string]any{"final_slot": farA}, "venue", "REQUIRED"},
		{"unknown venue", map[string]any{"final_slot": farA, "venue": "00000000-0000-0000-0000-000000000000"}, "venue", "UNKNOWN_REFERENCE"},
	} {
		r := f.lock(t, id, c.body, acct(acctA)...)
		if r.code != http.StatusUnprocessableEntity || r.errCode() != "VALIDATION_FAILED" || !r.problem(c.field, c.code) {
			t.Errorf("%s: %d %v", c.name, r.code, r.body)
		}
	}
	all := f.lock(t, id, map[string]any{"final_slot": "2099-01-01T00:00:00Z", "venue": "nope"}, acct(acctA)...)
	if !all.problem("final_slot", "NOT_IN_MEETUP") || !all.problem("venue", "UNKNOWN_REFERENCE") {
		t.Errorf("not all reported: %v", all.body)
	}
	if got := f.status(t, id); got != "polling" {
		t.Errorf("a refused lock left the meetup %q", got)
	}

	for _, field := range []string{"status", "status_override", "account_id", "code"} {
		r := f.lock(t, id, map[string]any{"final_slot": farA, "venue": "hem-24", field: "scheduled"}, acct(acctA)...)
		if r.code != http.StatusBadRequest || r.errCode() != "MALFORMED_REQUEST" || !r.problem(field, "UNKNOWN_FIELD") {
			t.Errorf("%s: %d %v", field, r.code, r.body)
		}
	}
	if r := f.lock(t, id, map[string]any{"final_slot": 5, "venue": "hem-24"}, acct(acctA)...); r.code != http.StatusBadRequest {
		t.Errorf("a number as the time: %d", r.code)
	}
	if r := f.do(t, http.MethodPost, "/v1/meetups/"+id+"/lock", "text/plain", `{"final_slot":"`+farA+`","venue":"hem-24"}`, acct(acctA)...); r.code != http.StatusBadRequest {
		t.Errorf("text/plain: %d", r.code)
	}
	if got := f.status(t, id); got != "polling" {
		t.Errorf("a refused lock left the meetup %q", got)
	}
}

func TestLockAccess(t *testing.T) {
	f := newFixture(t)
	id := f.guestMeetup(t)
	body := map[string]any{"final_slot": farA, "venue": "hem-24"}

	if r := f.lock(t, id, body); r.code != http.StatusUnauthorized || r.errCode() != "UNAUTHENTICATED" {
		t.Errorf("no session: %d %v", r.code, r.body)
	}
	if r := f.lock(t, id, body, "X-Edit-Token", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"); r.code != http.StatusUnauthorized {
		t.Errorf("a guest token: %d", r.code)
	}
	if r := f.lock(t, id, body, acct(acctB)...); r.code != http.StatusNotFound || r.errCode() != "NOT_FOUND" {
		t.Errorf("another organizer: %d %v", r.code, r.body)
	}
	if r := f.lock(t, "00000000-0000-0000-0000-000000000000", body, acct(acctA)...); r.code != http.StatusNotFound {
		t.Errorf("unknown meetup: %d", r.code)
	}
	// Unknown meetup and an invalid body is still 404: nothing is revealed.
	if r := f.lock(t, id, map[string]any{"final_slot": "x", "venue": ""}, acct(acctB)...); r.code != http.StatusNotFound {
		t.Errorf("invalid body on another's meetup: %d", r.code)
	}
	if got := f.status(t, id); got != "polling" {
		t.Errorf("refused locks left the meetup %q", got)
	}

	// The admin may lock any meetup.
	r := f.lock(t, id, body, "X-Test-Admin", "1")
	want(t, r, http.StatusOK)
	if r.body["status"] != "scheduled" {
		t.Errorf("admin lock %v", r.body)
	}
}

func TestASecondLockIsRefusedAndTwoAtOnceLockOnce(t *testing.T) {
	f := newFixture(t)
	id := f.guestMeetup(t)
	want(t, f.lock(t, id, map[string]any{"final_slot": farB, "venue": "hem-24"}, acct(acctA)...), http.StatusOK)

	r := f.lock(t, id, map[string]any{"final_slot": farA, "venue": "hem-24"}, acct(acctA)...)
	if r.code != http.StatusConflict || r.errCode() != "CONFLICT" || !r.hasCode("ALREADY_LOCKED") {
		t.Errorf("second lock: %d %v", r.code, r.body)
	}
	if got := f.get(t, id, acct(acctA)...).body["final_slot"]; got != farB {
		t.Errorf("the second lock changed the time to %v", got)
	}
	// A bad slot on a locked meetup is a 422, a good one a 409 (validation comes first).
	if r := f.lock(t, id, map[string]any{"final_slot": "2099-01-01T00:00:00Z", "venue": "hem-24"}, acct(acctA)...); r.code != http.StatusUnprocessableEntity {
		t.Errorf("bad slot on a locked meetup: %d", r.code)
	}

	other := f.guestMeetup(t)
	start := make(chan struct{})
	codes := make([]int, 2)
	var wg sync.WaitGroup
	for i, slot := range []string{farA, farB} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			codes[i] = f.lock(t, other, map[string]any{"final_slot": slot, "venue": "hem-24"}, acct(acctA)...).code
		}()
	}
	close(start)
	wg.Wait()
	ok, conflicts := 0, 0
	for _, c := range codes {
		switch c {
		case http.StatusOK:
			ok++
		case http.StatusConflict:
			conflicts++
		}
	}
	if ok != 1 || conflicts != 1 {
		t.Errorf("simultaneous locks answered %v", codes)
	}
}

func TestReminderChannel(t *testing.T) {
	f := newFixture(t)
	id := f.guestMeetup(t)

	r := f.channel(t, id, map[string]any{"reminder_channel": "zalo"}, acct(acctA)...)
	want(t, r, http.StatusOK)
	if r.body["reminder_channel"] != "zalo" || f.get(t, id, acct(acctA)...).body["reminder_channel"] != "zalo" {
		t.Errorf("zalo not saved: %v", r.body)
	}
	want(t, f.channel(t, id, map[string]any{"reminder_channel": "zalo"}, acct(acctA)...), http.StatusOK)
	want(t, f.channel(t, id, map[string]any{"reminder_channel": "email"}, acct(acctA)...), http.StatusOK)
	f.setStatus(t, id, "scheduled")
	want(t, f.channel(t, id, map[string]any{"reminder_channel": "zalo"}, acct(acctA)...), http.StatusOK)
	f.setStatus(t, id, "settled")
	want(t, f.channel(t, id, map[string]any{"reminder_channel": "email"}, acct(acctA)...), http.StatusOK)

	for name, body := range map[string]map[string]any{
		"sms": {"reminder_channel": "sms"}, "empty": {"reminder_channel": ""}, "absent": {}, "null": {"reminder_channel": nil},
		"upper case": {"reminder_channel": "Zalo"}, "padded": {"reminder_channel": " zalo"},
	} {
		code := "NOT_ALLOWED"
		if name == "empty" || name == "absent" || name == "null" {
			code = "REQUIRED"
		}
		if r := f.channel(t, id, body, acct(acctA)...); r.code != http.StatusUnprocessableEntity || !r.problem("reminder_channel", code) {
			t.Errorf("%s: %d %v", name, r.code, r.body)
		}
	}
	if got := f.get(t, id, acct(acctA)...).body["reminder_channel"]; got != "email" {
		t.Errorf("a refused change moved the channel to %v", got)
	}
	if r := f.channel(t, id, map[string]any{"reminder_channel": 5}, acct(acctA)...); r.code != http.StatusBadRequest {
		t.Errorf("a number: %d", r.code)
	}
	if r := f.channel(t, id, map[string]any{"reminder_channel": "zalo", "send_test": true}, acct(acctA)...); r.code != http.StatusBadRequest || !r.problem("send_test", "UNKNOWN_FIELD") {
		t.Errorf("send_test: %d %v", r.code, r.body)
	}
	if r := f.channel(t, id, map[string]any{"reminder_channel": "zalo"}, acct(acctB)...); r.code != http.StatusNotFound {
		t.Errorf("another organizer: %d", r.code)
	}
	if r := f.channel(t, id, map[string]any{"reminder_channel": "zalo"}); r.code != http.StatusUnauthorized {
		t.Errorf("no session: %d", r.code)
	}
	if got := f.get(t, id, acct(acctA)...).body["reminder_channel"]; got != "email" {
		t.Errorf("refusals moved the channel to %v", got)
	}
}

func TestAnUnreachableDatabaseIs503(t *testing.T) {
	f := newFixture(t)
	id := f.guestMeetup(t)
	f.pool.Close()
	for name, r := range map[string]reply{
		"read":    f.get(t, id, acct(acctA)...),
		"lock":    f.lock(t, id, map[string]any{"final_slot": farA, "venue": "hem-24"}, acct(acctA)...),
		"channel": f.channel(t, id, map[string]any{"reminder_channel": "zalo"}, acct(acctA)...),
	} {
		if r.code != http.StatusServiceUnavailable || r.errCode() != "UNAVAILABLE" {
			t.Errorf("%s: %d %v", name, r.code, r.body)
		}
	}
}
