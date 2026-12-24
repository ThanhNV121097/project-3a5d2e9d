package meetups

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/data"
)

// What POST /v1/responses takes; the second list is accepted and ignored (the
// server sets those: DATA-005).
var (
	addKnown   = []string{"meetup", "name", "free_slots", "area", "budget", "favourite", "dietary"}
	addIgnored = []string{"id", "rsvp", "source", "_source", "created_at", "updated_at"}
)

// parseAdd reads a visitor's body. A field the contract does not define is a 400;
// a field of the wrong type is a 422 named by the field.
func parseAdd(b map[string]any) (meetup string, in answerIn, bad []apikit.Detail, refused error) {
	var unknown []apikit.Detail
	for k := range b {
		if !slices.Contains(addKnown, k) && !slices.Contains(addIgnored, k) {
			unknown = append(unknown, detail(k, "UNKNOWN_FIELD", "This request does not take that field."))
		}
	}
	if len(unknown) > 0 {
		sort.Slice(unknown, func(i, j int) bool { return unknown[i].Field < unknown[j].Field })
		return "", in, nil, apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request carries a field this API does not take.", unknown...)
	}
	text := func(key string) string {
		v := b[key]
		if v == nil {
			return ""
		}
		s, ok := v.(string)
		if !ok {
			bad = append(bad, detail(key, "INVALID_FORMAT", "Give text."))
		}
		return s
	}
	meetup = strings.TrimSpace(text("meetup"))
	in = answerIn{name: text("name"), area: text("area"), budget: text("budget"), favourite: text("favourite"), dietary: text("dietary")}
	switch raw := b["free_slots"].(type) {
	case nil:
	case []any:
		for _, e := range raw {
			s, _ := e.(string)
			in.free = append(in.free, s)
		}
	default:
		bad = append(bad, detail("free_slots", "INVALID_FORMAT", "Give a list."))
	}
	return meetup, in, bad, nil
}

type added struct{ person, response, token string }

// addResponse is a visitor's first answer under a name: the checks that need
// no database, the hour's allowance, then one transaction that holds the
// meetup's row shared (a lock in flight waits for it), makes the person and the
// answer, and issues the person's edit token.
func (h *handler) addResponse(w http.ResponseWriter, r *http.Request, b map[string]any) {
	noStore(w)
	meetup, in, bad, refused := parseAdd(b)
	if refused != nil {
		fail(w, r, refused)
		return
	}
	out, more := checkAnswer(in)
	bad = append(bad, more...)
	if meetup == "" {
		bad = append(bad, detail("meetup", "REQUIRED", "Say which meetup this answers."))
	}
	if len(bad) > 0 {
		apikit.Write(w, r, apikit.Invalid(bad...))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), guestTimeout)
	defer cancel()
	c, err := h.who(r)
	if err == nil {
		err = h.spend(w, r, c)
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	var res added
	err = h.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		res, err = addTx(ctx, tx, c, meetup, out)
		return err
	})
	if err != nil {
		fail(w, r, guestErr(err))
		return
	}
	rec, err := h.store.ReadResponse(ctx, res.response, data.Caller{PersonIDs: []string{res.person}})
	if err != nil {
		fail(w, r, err)
		return
	}
	if res.token != "" {
		rec["edit_token"] = res.token
	}
	w.Header().Set("Location", "/v1/responses/"+res.response)
	apikit.JSON(w, http.StatusCreated, rec)
}

func addTx(ctx context.Context, tx pgx.Tx, c caller, meetup string, a answer) (added, error) {
	var res added
	m, err := readMeetup(ctx, tx, meetup, true)
	if err != nil {
		return res, err
	}
	if m == nil {
		return res, apikit.Invalid(detail("meetup", "UNKNOWN_REFERENCE", "There is no such meetup."))
	}
	bad, err := slotProblems(ctx, tx, meetup, a.free)
	if err != nil {
		return res, err
	}
	if len(bad) > 0 {
		return res, apikit.Invalid(bad...)
	}
	if m.status != "polling" {
		return res, conflict("SURVEY_CLOSED", "The time is locked, so answers are closed.")
	}
	now := bizclock.Now()
	p, err := loadPerson(ctx, tx, meetup, a.name)
	if err != nil {
		return res, err
	}
	if p == nil {
		np, raw, err := newPerson(ctx, tx, meetup, a.name, now)
		if err != nil {
			return res, err
		}
		if np != nil {
			p, res.token = np, raw
		} else if p, err = loadPerson(ctx, tx, meetup, a.name); err != nil || p == nil {
			return res, errors.Join(err, errors.New("person vanished after a name conflict"))
		}
	}
	if res.token == "" {
		ok, issue := c.owns(m, p)
		if !ok || p.response != "" {
			return res, nameTaken()
		}
		if issue {
			if res.token, err = giveToken(ctx, tx, p.id); err != nil {
				return res, err
			}
		}
	}
	res.person = p.id
	if res.response, err = insertResponse(ctx, tx, meetup, p.id, a, "pending", now); err != nil {
		return res, err
	}
	return res, setTicks(ctx, tx, res.response, meetup, a.free)
}

// putAnswer is the whole answer; every field is required, so a missing key is
// told apart from an empty one.
type putAnswer struct {
	FreeSlots *[]string `json:"free_slots"`
	Area      *string   `json:"area"`
	Budget    *string   `json:"budget"`
	Favourite *string   `json:"favourite"`
	Dietary   *string   `json:"dietary"`
}

func (p putAnswer) answerIn(name string) (answerIn, []apikit.Detail) {
	var bad []apikit.Detail
	in := answerIn{name: name}
	text := func(field string, v *string) string {
		if v == nil {
			bad = append(bad, detail(field, "REQUIRED", "Send this field, empty if there is nothing."))
			return ""
		}
		return *v
	}
	in.area, in.budget = text("area", p.Area), text("budget", p.Budget)
	in.favourite, in.dietary = text("favourite", p.Favourite), text("dietary", p.Dietary)
	if p.FreeSlots == nil {
		bad = append(bad, detail("free_slots", "REQUIRED", "Send this field, empty if there is nothing."))
	} else {
		in.free = *p.FreeSlots
	}
	return in, bad
}

// changeAnswer replaces one's own answer. The person row is never touched, so
// the name is on the meetup's people once however often the answer is edited.
func (h *handler) changeAnswer(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	if e := jsonOnly(r); e != nil {
		apikit.Write(w, r, e)
		return
	}
	var body putAnswer
	if e := apikit.Decode(w, r, &body); e != nil {
		apikit.Write(w, r, e)
		return
	}
	in, bad := body.answerIn(r.PathValue("name"))
	a, more := checkAnswer(in)
	if bad = append(bad, more...); len(bad) > 0 {
		apikit.Write(w, r, apikit.Invalid(bad...))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), guestTimeout)
	defer cancel()
	c, err := h.who(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	meetup := r.PathValue("id")
	var personID string
	err = h.inTx(ctx, func(tx pgx.Tx) error {
		m, err := readMeetup(ctx, tx, meetup, true)
		if err != nil {
			return err
		}
		if m == nil {
			return apikit.NotFound()
		}
		p, err := loadPerson(ctx, tx, meetup, a.name)
		if err != nil {
			return err
		}
		if p == nil || p.response == "" {
			return apikit.NotFound()
		}
		if ok, _ := c.owns(m, p); !ok {
			return denied()
		}
		if m.status != "polling" {
			return conflict("SURVEY_CLOSED", "The time is locked, so answers are closed.")
		}
		bad, err := slotProblems(ctx, tx, meetup, a.free)
		if err != nil {
			return err
		}
		if len(bad) > 0 {
			return apikit.Invalid(bad...)
		}
		personID = p.id
		if _, err := tx.Exec(ctx, `UPDATE responses SET area = $2, budget = $3, favourite = $4, dietary = $5, updated_at = $6 WHERE id = $1`,
			p.response, a.area, a.budget, a.favourite, a.dietary, bizclock.Now()); err != nil {
			return err
		}
		return setTicks(ctx, tx, p.response, meetup, a.free)
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	reader := data.Caller{PersonIDs: []string{personID}}
	if c.admin {
		reader = data.Caller{Admin: true}
	}
	rec, err := h.responseOf(ctx, meetup, personID, reader)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, rec)
}

// responseOf reads a person's answer as reader may see it.
func (h *handler) responseOf(ctx context.Context, meetup, personID string, reader data.Caller) (map[string]any, error) {
	var id string
	if err := h.pool.QueryRow(ctx, "SELECT id FROM responses WHERE meetup_id = $1 AND person_id = $2::text::uuid", meetup, personID).Scan(&id); err != nil {
		return nil, err
	}
	return h.store.ReadResponse(ctx, id, reader)
}

type putRsvp struct {
	Rsvp *string `json:"rsvp"`
}

type rsvpDone struct {
	name, token string
	created     bool
}

// rsvp sets one's own going / not going once the time is locked. A name nobody
// holds yet becomes a person with a name-only answer, which counts as an add.
func (h *handler) rsvp(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	if e := jsonOnly(r); e != nil {
		apikit.Write(w, r, e)
		return
	}
	var body putRsvp
	if e := apikit.Decode(w, r, &body); e != nil {
		apikit.Write(w, r, e)
		return
	}
	name, bad := checkName(r.PathValue("name"))
	switch {
	case body.Rsvp == nil:
		bad = append(bad, detail("rsvp", "REQUIRED", "Say going or not-going."))
	case *body.Rsvp != "going" && *body.Rsvp != "not-going":
		bad = append(bad, detail("rsvp", "NOT_ALLOWED", "Say going or not-going."))
	}
	if len(bad) > 0 {
		apikit.Write(w, r, apikit.Invalid(bad...))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), guestTimeout)
	defer cancel()
	c, err := h.who(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	var done rsvpDone
	err = h.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		done, err = h.rsvpTx(ctx, tx, w, r, c, r.PathValue("id"), name, *body.Rsvp)
		return err
	})
	if err != nil {
		fail(w, r, guestErr(err))
		return
	}
	out := map[string]any{"name": done.name, "rsvp": *body.Rsvp}
	status := http.StatusOK
	if done.created {
		status = http.StatusCreated
	}
	if done.token != "" {
		out["edit_token"] = done.token
	}
	apikit.JSON(w, status, out)
}

func (h *handler) rsvpTx(ctx context.Context, tx pgx.Tx, w http.ResponseWriter, r *http.Request, c caller, meetup, name, rsvp string) (rsvpDone, error) {
	var res rsvpDone
	m, err := readMeetup(ctx, tx, meetup, true)
	if err != nil {
		return res, err
	}
	if m == nil {
		return res, apikit.NotFound()
	}
	switch m.status {
	case "polling":
		return res, conflict("NOT_LOCKED_YET", "The time is not locked yet.")
	case "settled":
		return res, conflict("MEETUP_SETTLED", "This meetup is settled, so the answer is read-only.")
	}
	now := bizclock.Now()
	p, err := loadPerson(ctx, tx, meetup, name)
	if err != nil {
		return res, err
	}
	if p == nil {
		if err := h.spend(w, r, c); err != nil {
			return res, err
		}
		np, raw, err := newPerson(ctx, tx, meetup, name, now)
		if err != nil {
			return res, err
		}
		if np != nil {
			res = rsvpDone{name: np.name, token: raw, created: true}
			_, err = insertResponse(ctx, tx, meetup, np.id, answer{}, rsvp, now)
			return res, err
		}
		if p, err = loadPerson(ctx, tx, meetup, name); err != nil || p == nil {
			return res, errors.Join(err, errors.New("person vanished after a name conflict"))
		}
	}
	res.name = p.name
	ok, issue := c.owns(m, p)
	// A listed name that nobody holds a token for and has not answered under is
	// claimed by the first device to press: it is how a person the organizer
	// listed answers. The organizer's own row is never claimed this way.
	claim := !ok && p.hash == nil && p.response == "" && p.position > 1
	if !ok && !claim {
		return res, denied()
	}
	if p.response != "" {
		_, err = tx.Exec(ctx, "UPDATE responses SET rsvp = $2, updated_at = $3 WHERE id = $1", p.response, rsvp, now)
		return res, err
	}
	if err := h.spend(w, r, c); err != nil {
		return res, err
	}
	if issue || claim {
		if res.token, err = giveToken(ctx, tx, p.id); err != nil {
			return res, err
		}
	}
	res.created = true
	_, err = insertResponse(ctx, tx, meetup, p.id, answer{}, rsvp, now)
	return res, err
}

// nameCheck says whether a name is free, taken or the caller's own, so the form
// can warn before it is sent. It is a hint: the write's 409 is the authority.
func (h *handler) nameCheck(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var bad []apikit.Detail
	for k := range r.URL.Query() {
		if k != "name" && k != "code" {
			bad = append(bad, detail(k, "UNKNOWN_PARAMETER", "This route takes no such parameter."))
		}
	}
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if n := utf8.RuneCountInString(name); n == 0 || n > maxName {
		bad = append(bad, detail("name", "INVALID_FORMAT", "Give a name of 1 to 30 characters."))
	}
	if len(bad) > 0 {
		sort.Slice(bad, func(i, j int) bool { return bad[i].Field < bad[j].Field })
		apikit.Write(w, r, apikit.Invalid(bad...))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), guestTimeout)
	defer cancel()
	c, err := h.who(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	meetup := r.PathValue("id")
	m, err := readMeetup(ctx, h.pool, meetup, false)
	if err != nil {
		fail(w, r, err)
		return
	}
	code := r.URL.Query().Get("code")
	if m == nil || !((code != "" && code == m.code) || c.admin || (c.account != "" && c.account == m.account)) {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	state := "FREE"
	p, err := loadPerson(ctx, h.pool, meetup, name)
	if err != nil {
		fail(w, r, err)
		return
	}
	if p != nil {
		state = "TAKEN"
		if ok, _ := c.owns(m, p); ok && !c.admin {
			state = "YOURS"
		}
	}
	apikit.JSON(w, http.StatusOK, map[string]string{"name": name, "name_state": state})
}
