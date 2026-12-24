package habits

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/auth"
)

func TestBandLimit(t *testing.T) {
	for key, want := range map[string]int64{"under-40": 40000, "40-60": 60000, "60-90": 90000} {
		if got, ok := bandLimit(key); !ok || got != want {
			t.Errorf("%s: %d %v", key, got, ok)
		}
	}
	for _, key := range []string{"over-90", "", "nonsense"} {
		if _, ok := bandLimit(key); ok {
			t.Errorf("%q has a limit", key)
		}
	}
}

func TestChooseBand(t *testing.T) {
	if _, ok := chooseBand(nil); ok {
		t.Fatal("a band from nothing")
	}
	if k, ok := chooseBand(map[string]int{"60-90": 2, "40-60": 3}); !ok || k != "40-60" {
		t.Fatalf("most chosen: %q", k)
	}
	if k, _ := chooseBand(map[string]int{"60-90": 2, "40-60": 2, "over-90": 2}); k != "40-60" {
		t.Fatalf("tie goes to the lower band: %q", k)
	}
	if k, _ := chooseBand(map[string]int{"over-90": 1}); k != "over-90" {
		t.Fatalf("highest band: %q", k)
	}
}

func TestPartName(t *testing.T) {
	if partName(0) != "MORNING" || partName(1) != "AFTERNOON" || partName(2) != "EVENING" {
		t.Fatal("part names")
	}
}

// settled makes a settled meetup of Lan at the venue.
func (e *env) settled(id, venue string) {
	e.t.Helper()
	e.meetup(id, "settled", "Lan", venue, sat, 0)
	e.person(id, "Lan", true, 0)
}

// answer makes one more person on the meetup with an answer holding the budget and ticks.
func (e *env) answer(meetup, budget string, at ...string) {
	e.t.Helper()
	e.n++
	pid := e.person(meetup, fmt.Sprintf("Guest %d", e.n), true, 0)
	var id string
	err := e.pool.QueryRow(context.Background(), `INSERT INTO responses (meetup_id, person_id, budget, position)
		VALUES ($1, $2::text::uuid, $3, (SELECT count(*) + 1 FROM responses WHERE meetup_id = $1)) RETURNING id`,
		meetup, pid, budget).Scan(&id)
	if err != nil {
		e.t.Fatal(err)
	}
	for _, a := range at {
		e.slot(meetup, a)
		e.exec(`INSERT INTO response_free_slots (response_id, starts_at, meetup_id) VALUES ($1, $2, $3)`, id, a, meetup)
	}
}

func (e *env) price(venue string, cost int) {
	e.t.Helper()
	e.item("it-"+venue, venue, "Drink")
	e.exec(`UPDATE menu_items SET price = $2 WHERE id = $1`, "it-"+venue, cost)
}

func (e *env) suggest(cookie *http.Cookie) Suggestion {
	e.t.Helper()
	r := e.get("/v1/habits/suggestion", cookie)
	if r.Code != http.StatusOK {
		e.t.Fatalf("status %d: %s", r.Code, r.Body)
	}
	var s Suggestion
	if err := json.Unmarshal(r.Body.Bytes(), &s); err != nil {
		e.t.Fatal(err)
	}
	return s
}

func at(t *testing.T, s Suggestion, day int, part string) {
	t.Helper()
	if s.Day == nil || s.Part == nil || *s.Day != day || *s.Part != part {
		t.Fatalf("time %v %v, want %d %s", s.Day, s.Part, day, part)
	}
}

// twoSettled gives Lan two settled meetups m-1 and m-2 at the venue.
func twoSettled(e *env, venue string) {
	e.venue("hem-24", "Hem 24")
	e.settled("m-1", venue)
	e.settled("m-2", venue)
}

func TestTheTimeIsTheCellWithTheMostAnswersFree(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	twoSettled(e, "hem-24")
	e.answer("m-1", "", sat)
	e.answer("m-1", "", sat)
	e.answer("m-2", "", sat)
	e.answer("m-2", "", fri)
	s := e.suggest(c)
	at(t, s, 5, "AFTERNOON")
	if s.AnswersFree != 3 || s.AnswersTotal != 4 {
		t.Fatalf("counts %d of %d", s.AnswersFree, s.AnswersTotal)
	}
}

func TestTimeTiesGoToTheEarlierDayThenTheEarlierPart(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	twoSettled(e, "hem-24")
	for i := 0; i < 2; i++ {
		e.answer("m-1", "", sat)
		e.answer("m-2", "", fri)
	}
	at(t, e.suggest(c), 4, "EVENING")

	e = newEnv(t)
	c = e.account("Lan")
	twoSettled(e, "hem-24")
	for i := 0; i < 2; i++ {
		e.answer("m-1", "", sat)
		e.answer("m-2", "", "2026-12-26T09:00:00+07:00")
	}
	at(t, e.suggest(c), 5, "MORNING")
}

func TestPartsBreakAt1159And1200And1700AndLateNightStaysSaturday(t *testing.T) {
	for _, k := range []struct {
		time, part string
		day        int
	}{
		{"2026-12-26T11:59:00+07:00", "MORNING", 5},
		{"2026-12-26T12:00:00+07:00", "AFTERNOON", 5},
		{"2026-12-26T16:59:00+07:00", "AFTERNOON", 5},
		{"2026-12-26T17:00:00+07:00", "EVENING", 5},
		{late, "EVENING", 5},
	} {
		t.Run(k.time, func(t *testing.T) {
			e := newEnv(t)
			c := e.account("Lan")
			twoSettled(e, "hem-24")
			for i := 0; i < 3; i++ {
				e.answer("m-1", "", k.time)
			}
			at(t, e.suggest(c), k.day, k.part)
		})
	}
}

func TestOnlyAnswersOnTheCallersOwnSettledMeetupsCountAndNamesMatchByKey(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.venue("hem-24", "Hem 24")
	e.meetup("m-1", "settled", "lan ", "hem-24", sat, 0)
	e.person("m-1", "lan ", true, 0)
	e.meetup("m-2", "settled", "LAN", "hem-24", sat, 0)
	e.person("m-2", "LAN", true, 0)
	for i := 0; i < 3; i++ {
		e.answer("m-1", "", sat)
	}
	e.account("Mai")
	e.meetup("m-mai", "settled", "Mai", "hem-24", fri, 0)
	e.person("m-mai", "Mai", true, 0)
	for i := 0; i < 5; i++ {
		e.answer("m-mai", "", fri)
	}
	e.meetup("m-poll", "polling", "Lan", "", "", 0)
	e.person("m-poll", "Lan", false, 0)
	for i := 0; i < 5; i++ {
		e.answer("m-poll", "", fri)
	}
	s := e.suggest(c)
	at(t, s, 5, "AFTERNOON")
	if s.AnswersTotal != 3 {
		t.Fatalf("answers_total %d counts answers of meetups that are not hers", s.AnswersTotal)
	}
}

func TestTwoTicksOfOneAnswerInOneCellCountOnce(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	twoSettled(e, "hem-24")
	e.answer("m-1", "", sat, "2026-12-26T16:00:00+07:00")
	e.answer("m-1", "")
	s := e.suggest(c)
	if s.AnswersFree != 1 || s.AnswersTotal != 2 {
		t.Fatalf("counts %d of %d", s.AnswersFree, s.AnswersTotal)
	}
}

func TestNoFreeTimeAnswersLeavesTheTimeNullAndTheVenueStanding(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	twoSettled(e, "hem-24")
	e.answer("m-1", "40-60")
	s := e.suggest(c)
	if s.Day != nil || s.Part != nil || s.AnswersFree != 0 || s.AnswersTotal != 1 {
		t.Fatalf("time part %+v", s)
	}
	if s.VenueName == nil || *s.VenueName != "Hem 24" || s.Visits != 2 {
		t.Fatalf("venue part %+v", s)
	}
}

// venues: Hem 24 visited 3 times, Cafe A twice.
func venueFixture(e *env, hemPrice, cafePrice int) {
	e.venue("hem-24", "Hem 24")
	e.venue("cafe-a", "Cafe A")
	e.exec(`UPDATE venues SET position = 2 WHERE id = 'cafe-a'`)
	e.price("hem-24", hemPrice)
	e.price("cafe-a", cafePrice)
	for i := 1; i <= 3; i++ {
		e.settled(fmt.Sprintf("m-h%d", i), "hem-24")
	}
	for i := 1; i <= 2; i++ {
		e.settled(fmt.Sprintf("m-c%d", i), "cafe-a")
	}
}

func venueOf(t *testing.T, s Suggestion) string {
	t.Helper()
	if s.VenueName == nil {
		return ""
	}
	return *s.VenueName
}

func TestTheMostVisitedVenueWithinBudgetWinsAndAboveTheLimitIsSkipped(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	venueFixture(e, 50000, 45000)
	e.answer("m-h1", "40-60")
	s := e.suggest(c)
	if venueOf(t, s) != "Hem 24" || s.Visits != 3 || s.Budget == nil || *s.Budget != "40-60" {
		t.Fatalf("%+v", s)
	}

	e = newEnv(t)
	c = e.account("Lan")
	venueFixture(e, 80000, 50000)
	e.answer("m-h1", "40-60")
	s = e.suggest(c)
	if venueOf(t, s) != "Cafe A" || s.Visits != 2 {
		t.Fatalf("a venue above the limit was not skipped: %+v", s)
	}
}

func TestTheHighestBandSkipsNoVenueAndNoBudgetSkipsTheTest(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	venueFixture(e, 80000, 50000)
	e.answer("m-h1", "over-90")
	s := e.suggest(c)
	if venueOf(t, s) != "Hem 24" || s.Budget == nil || *s.Budget != "over-90" {
		t.Fatalf("%+v", s)
	}

	e = newEnv(t)
	c = e.account("Lan")
	venueFixture(e, 80000, 50000)
	e.answer("m-h1", "", sat)
	s = e.suggest(c)
	if venueOf(t, s) != "Hem 24" || s.Budget != nil {
		t.Fatalf("%+v", s)
	}
}

func TestEqualVisitsGoToTheEarlierVenueInTheOwnersOrder(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.venue("hem-24", "Hem 24")
	e.venue("cafe-a", "Cafe A")
	e.exec(`UPDATE venues SET position = 2 WHERE id = 'hem-24'`)
	e.exec(`UPDATE venues SET position = 1 WHERE id = 'cafe-a'`)
	e.settled("m-1", "hem-24")
	e.settled("m-2", "hem-24")
	e.settled("m-3", "cafe-a")
	e.settled("m-4", "cafe-a")
	if got := venueOf(t, e.suggest(c)); got != "Cafe A" {
		t.Fatalf("got %q", got)
	}
}

func TestNoVenuePassingTheBudgetLeavesTheVenueNullAndTheTimeStanding(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	venueFixture(e, 80000, 90000)
	e.answer("m-h1", "40-60", sat)
	s := e.suggest(c)
	if s.Venue != nil || s.VenueName != nil || s.Visits != 0 || s.Budget == nil || *s.Budget != "40-60" {
		t.Fatalf("venue part %+v", s)
	}
	at(t, s, 5, "AFTERNOON")
}

func TestAVenueWithNoPricedDrinkIsNotExcluded(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.venue("hem-24", "Hem 24")
	e.settled("m-1", "hem-24")
	e.settled("m-2", "hem-24")
	e.answer("m-1", "under-40")
	if got := venueOf(t, e.suggest(c)); got != "Hem 24" {
		t.Fatalf("got %q", got)
	}
}

func TestFewerThanTwoSettledMeetupsIs404WithNoDetail(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.venue("hem-24", "Hem 24")
	check := func(why string) {
		t.Helper()
		r := e.get("/v1/habits/suggestion", c)
		if code, detail, _ := r.errorCode(); r.Code != 404 || code != apikit.CodeNotFound || detail != "" {
			t.Fatalf("%s: %d %s", why, r.Code, r.Body)
		}
	}
	check("none")
	e.settled("m-1", "hem-24")
	e.answer("m-1", "", sat)
	check("one settled")
	e.meetup("m-poll", "polling", "Lan", "", "", 0)
	e.person("m-poll", "Lan", false, 0)
	check("one settled and one collecting")
	e.settled("m-2", "hem-24")
	e.suggest(c)
}

func TestEachOrganizerSeesOnlyTheirOwnSuggestion(t *testing.T) {
	e := newEnv(t)
	lan, mai := e.account("Lan"), e.account("Mai")
	e.venue("hem-24", "Hem 24")
	for _, who := range []string{"Lan", "Mai"} {
		for i := 1; i <= 2; i++ {
			id := fmt.Sprintf("m-%s-%d", strings.ToLower(who), i)
			when := sat
			if who == "Mai" {
				when = fri
			}
			e.meetup(id, "settled", who, "hem-24", when, 0)
			e.person(id, who, true, 0)
			for k := 0; k < 3; k++ {
				e.answer(id, "", when)
			}
		}
	}
	at(t, e.suggest(lan), 5, "AFTERNOON")
	at(t, e.suggest(mai), 4, "EVENING")
}

func TestSuggestionCredentialsAndQuery(t *testing.T) {
	e := newEnv(t)
	lan := e.account("Lan")
	e.account("Khanh")
	twoSettled(e, "hem-24")
	e.person("m-1", "Khanh", false, 35000)
	e.answer("m-1", "40-60", sat)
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
		{"no session", "/v1/habits/suggestion", nil, nil, 401, apikit.CodeUnauth, "", ""},
		{"a dead cookie", "/v1/habits/suggestion", &http.Cookie{Name: auth.CookieName, Value: strings.Repeat("B", 43)}, nil, 401, apikit.CodeUnauth, "", ""},
		{"a guest token", "/v1/habits/suggestion", nil, []string{"X-Edit-Token", guest}, 403, apikit.CodeDenied, "", ""},
		{"another person", "/v1/habits/suggestion?person=Khanh", lan, nil, 403, apikit.CodeDenied, "", ""},
		{"an empty person", "/v1/habits/suggestion?person=", lan, nil, 403, apikit.CodeDenied, "", ""},
		{"too long", "/v1/habits/suggestion?person=" + strings.Repeat("a", 61), lan, nil, 422, apikit.CodeValidation, "TOO_LONG", "person"},
		{"an undefined parameter", "/v1/habits/suggestion?sort=asc", lan, nil, 422, apikit.CodeValidation, "UNKNOWN_PARAMETER", "sort"},
		{"person twice", "/v1/habits/suggestion?person=Lan&person=Lan", lan, nil, 422, apikit.CodeValidation, "INVALID_FORMAT", "person"},
		{"her own name by its key", "/v1/habits/suggestion?person=%20LAN%20", lan, nil, 200, "", "", ""},
	} {
		t.Run(k.name, func(t *testing.T) {
			r := e.get(k.path, k.cookie, k.headers...)
			if r.Code != k.status {
				t.Fatalf("status %d, want %d: %s", r.Code, k.status, r.Body)
			}
			if k.code == "" {
				return
			}
			if code, detail, field := r.errorCode(); code != k.code || detail != k.detail || field != k.field {
				t.Fatalf("error %s/%s/%s: %s", code, detail, field, r.Body)
			}
			if strings.Contains(r.Body.String(), `"day"`) || strings.Contains(r.Body.String(), "Khanh") {
				t.Fatalf("a suggestion or a name in a refusal: %s", r.Body)
			}
		})
	}
}

func TestTheSuggestionHoldsNothingButItsEightFields(t *testing.T) {
	e := newEnv(t)
	lan := e.account("Lan")
	twoSettled(e, "hem-24")
	khanh := e.person("m-1", "Khanh", false, 35000)
	e.free("m-1", khanh, "peanut-allergy-HAB", sat)
	r := e.get("/v1/habits/suggestion", lan)
	if r.Code != 200 {
		t.Fatalf("status %d: %s", r.Code, r.Body)
	}
	if ct := r.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("content type %q", ct)
	}
	if r.Header().Get("Cache-Control") != "no-store" || r.Header().Get(apikit.RequestIDHeader) == "" {
		t.Fatalf("headers %v", r.Header())
	}
	var body map[string]any
	if err := json.Unmarshal(r.Body.Bytes(), &body); err != nil || len(body) != 8 {
		t.Fatalf("body %s (%v)", r.Body, err)
	}
	for _, banned := range []string{"peanut-allergy-HAB", "Khanh", "35000", "0123456789", "dietary", "bank"} {
		if strings.Contains(r.Body.String(), banned) {
			t.Fatalf("the body holds %q: %s", banned, r.Body)
		}
	}
}

func TestViewingTheSuggestionChangesNothing(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	twoSettled(e, "hem-24")
	e.answer("m-1", "40-60", sat)
	count := func() string {
		var n string
		err := e.pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM meetups) || '/' || (SELECT count(*) FROM responses) || '/' || (SELECT count(*) FROM orders)
			|| '/' || (SELECT count(*) FROM meetup_people)`).Scan(&n)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := count()
	e.suggest(c)
	e.suggest(c)
	if after := count(); after != before {
		t.Fatalf("rows moved: %s -> %s", before, after)
	}
	for _, q := range []string{qSettledCount, qAnswerBudgets, qTimeCell, qVenue} {
		up := strings.ToUpper(q)
		for _, w := range []string{"INSERT ", "UPDATE ", "DELETE ", "FOR UPDATE"} {
			if strings.Contains(up, w) {
				t.Fatalf("a statement writes or locks (%s): %s", w, q)
			}
		}
	}
}

func TestSuggestionDatabaseGoneIs503AndAFailedQueryIs500(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.exec(`ALTER TABLE responses RENAME TO responses_gone`)
	twoSettled(e, "hem-24")
	r := e.get("/v1/habits/suggestion", c)
	if code, _, _ := r.errorCode(); r.Code != 500 || code != apikit.CodeInternal || strings.Contains(r.Body.String(), "responses") {
		t.Fatalf("status %d %s", r.Code, r.Body)
	}
	e.pool.Close()
	r = e.get("/v1/habits/suggestion", c)
	if code, _, _ := r.errorCode(); r.Code != 503 || code != apikit.CodeUnavailable {
		t.Fatalf("status %d %s", r.Code, r.Body)
	}
}
