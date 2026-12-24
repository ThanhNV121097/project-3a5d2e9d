package habits

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/auth"
)

// ans is one person's survey answer on a meetup.
type ans struct {
	budget string
	ticks  []string
}

// build makes a meetup the account is on, with one other person per answer. Slots
// and answers go in while it is still collecting; status is applied last.
func (e *env) build(id, status, venue, lan string, answers ...ans) {
	e.t.Helper()
	e.exec(`INSERT INTO meetups (id, code, title, payer, bill_total, position) VALUES ($1, $1, $2, $3, 0, 1)`, id, "T "+id, lan)
	e.person(id, lan, true, 0)
	for i, a := range answers {
		person := e.person(id, fmt.Sprintf("%s-%d", id, i), true, 0)
		var response string
		if err := e.pool.QueryRow(ctxBG, `INSERT INTO responses (meetup_id, person_id, budget, position)
			VALUES ($1, $2::text::uuid, $3, $4) RETURNING id`, id, person, a.budget, i+1).Scan(&response); err != nil {
			e.t.Fatal(err)
		}
		for _, at := range a.ticks {
			e.slot(id, at)
			e.exec(`INSERT INTO response_free_slots (response_id, starts_at, meetup_id) VALUES ($1, $2, $3)`, response, at, id)
		}
	}
	if status != "polling" {
		e.slot(id, sat)
		e.exec(`UPDATE meetups SET status = $2, final_slot = $3, venue_id = $4 WHERE id = $1`, id, status, sat, venue)
	}
}

// pair is the two settled meetups the panel needs, the first carrying the answers.
func (e *env) pair(venue string, answers ...ans) {
	e.t.Helper()
	e.build("m-1", "settled", venue, "Lan", answers...)
	e.build("m-2", "settled", venue, "Lan")
}

func (e *env) price(id, venue string, price int) {
	e.t.Helper()
	e.exec(`INSERT INTO menu_items (id, venue_id, name, position, price) VALUES ($1, $2, $1, 1, $3)`, id, venue, price)
}

func (e *env) suggestion(cookie *http.Cookie) (int, map[string]any, Suggestion) {
	e.t.Helper()
	r := e.get("/v1/habits/suggestion", cookie)
	var raw map[string]any
	var s Suggestion
	if r.Code == http.StatusOK {
		if err := json.Unmarshal(r.Body.Bytes(), &raw); err != nil {
			e.t.Fatal(err)
		}
		if err := json.Unmarshal(r.Body.Bytes(), &s); err != nil {
			e.t.Fatal(err)
		}
	}
	return r.Code, raw, s
}

func times(at string, n int) []ans {
	out := make([]ans, n)
	for i := range out {
		out[i] = ans{ticks: []string{at}}
	}
	return out
}

func timeOf(t *testing.T, s Suggestion) string {
	t.Helper()
	if s.Day == nil || s.Part == nil {
		return "none"
	}
	return fmt.Sprintf("%d %s", *s.Day, *s.Part)
}

func TestTheSuggestedTimeIsTheCellWithTheMostAnswersFree(t *testing.T) {
	const sixteen = "2026-12-26T16:59:00+07:00"
	for _, k := range []struct {
		name    string
		answers []ans
		want    string
		free    int
	}{
		{"saturday afternoon wins", append(times(sat, 3), ans{ticks: []string{fri}}), "5 AFTERNOON", 3},
		{"a tie goes to the earlier day", append(times(sat, 2), times(fri, 2)...), "4 EVENING", 2},
		{"a tie on one day goes to the earlier part", append(times("2026-12-26T09:00:00+07:00", 2), times(sat, 2)...), "5 MORNING", 2},
		{"11:59 is morning", times("2026-12-26T11:59:00+07:00", 3), "5 MORNING", 3},
		{"12:00 is afternoon", times("2026-12-26T12:00:00+07:00", 3), "5 AFTERNOON", 3},
		{"16:59 is still afternoon", times(sixteen, 3), "5 AFTERNOON", 3},
		{"17:00 is evening", times("2026-12-26T17:00:00+07:00", 3), "5 EVENING", 3},
		{"23:30 Saturday stays Saturday on a connection in UTC", times(late, 3), "5 EVENING", 3},
		{"two ticks of one answer in one cell count once", []ans{{ticks: []string{sat, sixteen}}, {ticks: []string{fri}}}, "5 AFTERNOON", 1},
	} {
		t.Run(k.name, func(t *testing.T) {
			e := newEnv(t)
			c := e.account("Lan")
			e.venue("hem-24", "Hem 24")
			e.pair("hem-24", k.answers...)
			status, _, s := e.suggestion(c)
			if status != 200 {
				t.Fatalf("status %d", status)
			}
			if got := timeOf(t, s); got != k.want || s.AnswersFree != k.free || s.AnswersTotal != len(k.answers) {
				t.Fatalf("got %s free %d of %d, want %s free %d of %d", got, s.AnswersFree, s.AnswersTotal, k.want, k.free, len(k.answers))
			}
		})
	}
}

func TestOnlyAnswersOnTheCallersOwnSettledMeetupsCount(t *testing.T) {
	e := newEnv(t)
	lan, mai := e.account("Lan"), e.account("Mai")
	e.venue("hem-24", "Hem 24")
	e.pair("hem-24", times(sat, 3)...)
	e.build("m-mai-1", "settled", "hem-24", "Mai", times(fri, 5)...)
	e.build("m-mai-2", "settled", "hem-24", "Mai", times(fri, 5)...)
	_, _, s := e.suggestion(lan)
	if got := timeOf(t, s); got != "5 AFTERNOON" || s.AnswersTotal != 3 {
		t.Fatalf("Lan sees %s of %d answers", got, s.AnswersTotal)
	}
	_, _, s = e.suggestion(mai)
	if got := timeOf(t, s); got != "4 EVENING" || s.AnswersTotal != 10 {
		t.Fatalf("Mai sees %s of %d answers", got, s.AnswersTotal)
	}
}

func TestANameWithAnotherCaseOrSpacesStillCounts(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.venue("hem-24", "Hem 24")
	e.build("m-1", "settled", "hem-24", "lan ", times(sat, 2)...)
	e.build("m-2", "settled", "hem-24", "LAN", times(sat, 1)...)
	status, _, s := e.suggestion(c)
	if status != 200 || timeOf(t, s) != "5 AFTERNOON" || s.AnswersFree != 3 {
		t.Fatalf("status %d: %+v", status, s)
	}
}

func TestTheSuggestedVenueIsTheMostVisitedOneWithinBudget(t *testing.T) {
	budget := func(key string) []ans { return []ans{{budget: key, ticks: []string{sat}}, {budget: key}, {budget: ""}} }
	for _, k := range []struct {
		name       string
		hemVisits  int
		hemPrice   int // 0: no priced item
		cafePrice  int
		budget     string
		hemFirst   bool // Hem 24 is earlier in the owner's order
		want       string // "" when no venue passes
		wantBudget string
		visits     int
	}{
		{"the most visited within budget", 3, 50000, 45000, "40-60", true, "Hem 24", "40-60", 3},
		{"above the band's limit is skipped", 3, 80000, 50000, "40-60", true, "Cafe A", "40-60", 2},
		{"the limit itself passes", 3, 60000, 50000, "40-60", true, "Hem 24", "40-60", 3},
		{"the highest band skips nobody", 3, 80000, 50000, "over-90", true, "Hem 24", "over-90", 3},
		{"no budget answered skips the test", 3, 80000, 50000, "", true, "Hem 24", "", 3},
		{"equal visits go to the earlier venue in the owner's order", 2, 50000, 50000, "40-60", false, "Cafe A", "40-60", 2},
		{"a venue with no priced drink is not excluded", 3, 0, 50000, "under-40", true, "Hem 24", "under-40", 3},
		{"none fits", 3, 80000, 70000, "40-60", true, "", "40-60", 0},
	} {
		t.Run(k.name, func(t *testing.T) {
			e := newEnv(t)
			c := e.account("Lan")
			e.venue("hem-24", "Hem 24")
			e.venue("cafe-a", "Cafe A")
			if k.hemFirst {
				e.exec(`UPDATE venues SET position = CASE id WHEN 'hem-24' THEN 1 ELSE 2 END`)
			} else {
				e.exec(`UPDATE venues SET position = CASE id WHEN 'hem-24' THEN 2 ELSE 1 END`)
			}
			if k.hemPrice > 0 {
				e.price("hem-latte", "hem-24", k.hemPrice)
				e.price("hem-free", "hem-24", 0)
			}
			e.price("cafe-latte", "cafe-a", k.cafePrice)
			for i := 1; i <= k.hemVisits; i++ {
				e.build(fmt.Sprintf("m-h%d", i), "settled", "hem-24", "Lan", func() []ans {
					if i == 1 {
						return budget(k.budget)
					}
					return nil
				}()...)
			}
			for i := 1; i <= 2; i++ {
				e.build(fmt.Sprintf("m-c%d", i), "settled", "cafe-a", "Lan")
			}
			status, _, s := e.suggestion(c)
			if status != 200 {
				t.Fatalf("status %d", status)
			}
			if k.want == "" {
				if s.Venue != nil || s.VenueName != nil || s.Visits != 0 {
					t.Fatalf("a venue was named: %+v", s)
				}
			} else if s.VenueName == nil || *s.VenueName != k.want || s.Visits != k.visits {
				t.Fatalf("got %+v, want %s with %d visits", s, k.want, k.visits)
			}
			switch {
			case k.wantBudget == "" && s.Budget != nil:
				t.Fatalf("a budget %q applied", *s.Budget)
			case k.wantBudget != "" && (s.Budget == nil || *s.Budget != k.wantBudget):
				t.Fatalf("budget %v, want %s", s.Budget, k.wantBudget)
			}
		})
	}
}

func TestTheMostChosenBandWinsAndTheLowerOneTakesATie(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.venue("hem-24", "Hem 24")
	e.pair("hem-24", ans{budget: "60-90"}, ans{budget: "60-90"}, ans{budget: "40-60"}, ans{budget: "40-60"}, ans{budget: "over-90"})
	_, _, s := e.suggestion(c)
	if s.Budget == nil || *s.Budget != "40-60" {
		t.Fatalf("budget %v", s.Budget)
	}
}

func TestTheNullVariantsStillAnswer200(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.venue("hem-24", "Hem 24")
	e.price("hem-latte", "hem-24", 80000)
	e.pair("hem-24", ans{budget: "under-40"}, ans{budget: "under-40"})
	status, raw, s := e.suggestion(c)
	if status != 200 || s.Day != nil || s.Part != nil || s.AnswersFree != 0 || s.AnswersTotal != 2 || s.Venue != nil || s.Visits != 0 {
		t.Fatalf("status %d: %v", status, raw)
	}
	for _, key := range []string{"day", "part", "venue", "venue_name"} {
		if v, ok := raw[key]; !ok || v != nil {
			t.Fatalf("%s must be null on the wire: %v", key, raw)
		}
	}
}

func TestFewerThanTwoSettledMeetupsIs404AndNotACountedOne(t *testing.T) {
	for _, k := range []struct {
		name  string
		build func(e *env)
	}{
		{"none", func(*env) {}},
		{"one", func(e *env) { e.build("m-1", "settled", "hem-24", "Lan", times(sat, 4)...) }},
		{"one settled and one collecting answers", func(e *env) {
			e.build("m-1", "settled", "hem-24", "Lan", times(sat, 4)...)
			e.build("m-2", "polling", "", "Lan", times(sat, 4)...)
		}},
		{"one settled and one with orders locked", func(e *env) {
			e.build("m-1", "settled", "hem-24", "Lan")
			e.build("m-2", "orders-locked", "hem-24", "Lan")
		}},
	} {
		t.Run(k.name, func(t *testing.T) {
			e := newEnv(t)
			c := e.account("Lan")
			e.venue("hem-24", "Hem 24")
			k.build(e)
			r := e.get("/v1/habits/suggestion", c)
			if code, _, _ := r.errorCode(); r.Code != 404 || code != apikit.CodeNotFound {
				t.Fatalf("status %d: %s", r.Code, r.Body)
			}
		})
	}
}

func TestTheAnswerIsExactlyEightKeysAndHoldsNothingOfAnyoneElse(t *testing.T) {
	e := newEnv(t)
	lan := e.account("Lan")
	e.account("Khanh")
	e.venue("hem-24", "Hem 24")
	e.pair("hem-24", ans{budget: "40-60", ticks: []string{sat}})
	e.exec(`UPDATE responses SET dietary = 'peanut-allergy-HAB', area = 'Binh Thanh-HAB', favourite = 'oat-latte-HAB'`)
	e.exec(`UPDATE meetup_people SET share_amount = 35000 WHERE meetup_id = 'm-1'`)
	r := e.get("/v1/habits/suggestion", lan)
	if r.Code != 200 {
		t.Fatalf("status %d: %s", r.Code, r.Body)
	}
	if ct := r.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("content type %q", ct)
	}
	if r.Header().Get("Cache-Control") != "no-store" || r.Header().Get("Vary") != "Cookie" || r.Header().Get(apikit.RequestIDHeader) == "" {
		t.Fatalf("headers %v", r.Header())
	}
	var raw map[string]any
	if err := json.Unmarshal(r.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if got := strings.Join(keys, ","); got != "answers_free,answers_total,budget,day,part,venue,venue_name,visits" {
		t.Fatalf("keys %s", got)
	}
	for _, banned := range []string{"peanut", "Binh Thanh", "oat-latte", "35000", "Khanh", "0123456789", "m-1-0"} {
		if strings.Contains(r.Body.String(), banned) {
			t.Fatalf("the body holds %q: %s", banned, r.Body)
		}
	}
}

func TestSuggestionCredentialsAndQuery(t *testing.T) {
	e := newEnv(t)
	lan := e.account("Lan")
	e.account("Khanh")
	e.venue("hem-24", "Hem 24")
	e.pair("hem-24", times(sat, 2)...)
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
		{"sixty-one characters", "/v1/habits/suggestion?person=" + strings.Repeat("a", 61), lan, nil, 422, apikit.CodeValidation, "TOO_LONG", "person"},
		{"an undefined parameter", "/v1/habits/suggestion?sort=asc", lan, nil, 422, apikit.CodeValidation, "UNKNOWN_PARAMETER", "sort"},
		{"person twice", "/v1/habits/suggestion?person=Lan&person=Lan", lan, nil, 422, apikit.CodeValidation, "INVALID_FORMAT", "person"},
		{"her own name by its key", "/v1/habits/suggestion?person=%20LAN%20", lan, nil, 200, "", "", ""},
		{"no person", "/v1/habits/suggestion", lan, nil, 200, "", "", ""},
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
			if strings.Contains(r.Body.String(), `"answers_total"`) {
				t.Fatalf("a suggestion in a refusal: %s", r.Body)
			}
		})
	}
}

func TestSuggestionDatabaseGoneIs503AndAFailedQueryIs500(t *testing.T) {
	e := newEnv(t)
	c := e.account("Lan")
	e.exec(`ALTER TABLE meetup_people RENAME TO meetup_people_gone`)
	r := e.get("/v1/habits/suggestion", c)
	if code, _, _ := r.errorCode(); r.Code != 500 || code != apikit.CodeInternal {
		t.Fatalf("status %d %s", r.Code, r.Body)
	}
	for _, leak := range []string{"meetup_people", "SQLSTATE", "relation"} {
		if strings.Contains(r.Body.String(), leak) {
			t.Fatalf("the answer leaks %q: %s", leak, r.Body)
		}
	}
	e.pool.Close()
	r = e.get("/v1/habits/suggestion", c)
	if code, _, _ := r.errorCode(); r.Code != 503 || code != apikit.CodeUnavailable {
		t.Fatalf("status %d %s", r.Code, r.Body)
	}
}

func TestTheSuggestionOnlyReads(t *testing.T) {
	for _, q := range []string{qMineCount, qBudgets, qCell, qVenue} {
		up := strings.ToUpper(q)
		for _, w := range []string{"INSERT ", "UPDATE ", "DELETE ", "FOR UPDATE"} {
			if strings.Contains(up, w) {
				t.Fatalf("a statement writes or locks (%s): %s", w, q)
			}
		}
		if strings.Contains(strings.ToLower(q), "now()") || strings.Contains(strings.ToLower(q), "current_date") {
			t.Fatalf("a statement reads the server's clock: %s", q)
		}
	}
}

func TestBands(t *testing.T) {
	for key, want := range map[string]int64{"under-40": 40000, "40-60": 60000, "60-90": 90000} {
		if got, ok := bandLimit(key); !ok || got != want {
			t.Fatalf("%s: %d %v", key, got, ok)
		}
	}
	for _, key := range []string{"over-90", "", "nonsense"} {
		if _, ok := bandLimit(key); ok {
			t.Fatalf("%q has a limit", key)
		}
	}
	for _, k := range []struct {
		counts map[string]int
		want   string
		ok     bool
	}{
		{map[string]int{}, "", false},
		{map[string]int{"": 9}, "", false},
		{map[string]int{"": 9, "60-90": 1}, "60-90", true},
		{map[string]int{"40-60": 2, "60-90": 2}, "40-60", true},
		{map[string]int{"under-40": 1, "over-90": 3}, "over-90", true},
	} {
		if got, ok := chooseBand(k.counts); got != k.want || ok != k.ok {
			t.Fatalf("%v: %q %v", k.counts, got, ok)
		}
	}
	if partName(0) != "MORNING" || partName(1) != "AFTERNOON" || partName(2) != "EVENING" || partName(3) != "" {
		t.Fatal("part names")
	}
}
