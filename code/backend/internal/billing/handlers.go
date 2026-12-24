package billing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/meetups"
)

type shareJSON struct {
	Name          string  `json:"name"`
	IsPayer       bool    `json:"is_payer"`
	OrderedAmount int64   `json:"ordered_amount"`
	CustomShare   int64   `json:"custom_share"`
	Share         int64   `json:"share"`
	IsPaid        bool    `json:"is_paid"`
	QRState       string  `json:"qr_state"`
	QRPayload     *string `json:"qr_payload"`
}

type splitJSON struct {
	Meetup      string      `json:"meetup"`
	Title       string      `json:"title"`
	Payer       string      `json:"payer"`
	Status      string      `json:"status"`
	BillTotal   int64       `json:"bill_total"`
	Ship        int64       `json:"ship"`
	Discount    int64       `json:"discount"`
	Tip         int64       `json:"tip"`
	SplitMode   string      `json:"split_mode"`
	IsBillSaved bool        `json:"is_bill_saved"`
	OrderSum    int64       `json:"order_sum"`
	ToPay       int64       `json:"to_pay"`
	SharesTotal int64       `json:"shares_total"`
	Gap         int64       `json:"gap"`
	Collected   int64       `json:"collected"`
	UnpaidCount int         `json:"unpaid_count"`
	Shares      []shareJSON `json:"shares"`
}

func buildSplit(s *snapshot, f Figures, b bank, status string) splitJSON {
	payerName := s.m.Payer
	if len(s.people) > 0 && payerName == "" {
		payerName = s.people[f.PayerIndex].Name
	}
	out := splitJSON{
		Meetup: s.m.ID, Title: s.m.Title, Payer: payerName, Status: status,
		BillTotal: s.m.Money.Bill, Ship: s.m.Money.Ship, Discount: s.m.Money.Discount, Tip: s.m.Money.Tip,
		SplitMode: s.m.Mode, IsBillSaved: s.m.Money.Bill > 0, OrderSum: s.orderSum, ToPay: f.ToPay,
		SharesTotal: f.SharesSum, Gap: f.Gap, Collected: f.Collected, UnpaidCount: f.Unpaid,
		Shares: make([]shareJSON, len(s.people)),
	}
	for i, p := range s.people {
		state, pl := qrFor(b, i == f.PayerIndex, f.Paid[i], f.Shares[i], s.m.Title)
		out.Shares[i] = shareJSON{
			Name: p.Name, IsPayer: i == f.PayerIndex, OrderedAmount: clamp(s.ordered[i]), CustomShare: p.Custom,
			Share: f.Shares[i], IsPaid: f.Paid[i], QRState: state, QRPayload: pl,
		}
	}
	return out
}

// getSplit is GET /v1/meetups/{id}/split: the organizer's page, worked out live.
func (h *handler) getSplit(w http.ResponseWriter, r *http.Request) {
	headers(w)
	who, ok := h.organizer(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), txTimeout)
	defer cancel()
	s, err := load(ctx, h.pool, r.PathValue("id"), false)
	if err == nil && !mine(who, s) {
		err = apikit.NotFound()
	}
	if err == nil {
		err = noQuery(r)
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	b, err := bankOf(ctx, h.pool, s.m.Account)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, buildSplit(s, s.figures(), b, s.m.Status))
}

var intToken = regexp.MustCompile(`^-?(0|[1-9][0-9]*)$`)

// money reads one amount of the panel. Anything but a JSON number is a 400;
// a number that is not a whole VND in 0…999.999.999.999 is a 422 on its field.
func money(raw json.RawMessage, field string, bad *[]apikit.Detail) (int64, error) {
	text := string(raw)
	if text == "" || text == "null" {
		*bad = append(*bad, detail(field, "REQUIRED", "Enter an amount."))
		return 0, nil
	}
	if c := text[0]; c != '-' && (c < '0' || c > '9') {
		return 0, apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "A field has the wrong type.", apikit.Detail{Field: field, Code: "INVALID_TYPE"})
	}
	n, err := strconv.ParseInt(text, 10, 64)
	if !intToken.MatchString(text) || err != nil || n < 0 || n > maxMoney {
		*bad = append(*bad, detail(field, "OUT_OF_RANGE", "Use a whole number of VND from 0 to 999.999.999.999."))
		return 0, nil
	}
	return n, nil
}

type customIn struct {
	Name   *string         `json:"name"`
	Amount json.RawMessage `json:"amount"`
}

type splitIn struct {
	BillTotal    json.RawMessage `json:"bill_total"`
	Ship         json.RawMessage `json:"ship"`
	Discount     json.RawMessage `json:"discount"`
	Tip          json.RawMessage `json:"tip"`
	SplitMode    *string         `json:"split_mode"`
	CustomShares *[]customIn     `json:"custom_shares"`
}

type panel struct {
	money  Money
	mode   string
	custom []namedAmount
}

type namedAmount struct {
	name   string // trimmed, as typed
	key    string
	amount int64
	field  string
}

// parsePanel is the no-database half of the validation: every problem of the
// stage together, or a 400 for a field of the wrong type.
func parsePanel(in splitIn) (panel, error) {
	var bad []apikit.Detail
	var p panel
	var err error
	for _, f := range []struct {
		raw   json.RawMessage
		field string
		to    *int64
	}{
		{in.BillTotal, "bill_total", &p.money.Bill}, {in.Ship, "ship", &p.money.Ship},
		{in.Discount, "discount", &p.money.Discount}, {in.Tip, "tip", &p.money.Tip},
	} {
		if *f.to, err = money(f.raw, f.field, &bad); err != nil {
			return p, err
		}
	}
	switch {
	case in.SplitMode == nil:
		bad = append(bad, detail("split_mode", "REQUIRED", "Choose how to split the bill."))
	case *in.SplitMode != modeOrders && *in.SplitMode != modeEqual && *in.SplitMode != modeCustom:
		bad = append(bad, detail("split_mode", "NOT_ALLOWED", "Use orders, equal or custom."))
	default:
		p.mode = *in.SplitMode
	}
	if in.CustomShares == nil {
		bad = append(bad, detail("custom_shares", "REQUIRED", "Send the list of typed amounts, empty if none."))
	} else if len(*in.CustomShares) > maxCustom {
		bad = append(bad, detail("custom_shares", "TOO_MANY", fmt.Sprintf("At most %d people.", maxCustom)))
	} else {
		for i, c := range *in.CustomShares {
			na := namedAmount{field: fmt.Sprintf("custom_shares[%d]", i)}
			if na.amount, err = money(c.Amount, na.field+".amount", &bad); err != nil {
				return p, err
			}
			switch {
			case c.Name == nil || lowerTrim(*c.Name) == "":
				bad = append(bad, detail(na.field+".name", "REQUIRED", "Name the person."))
			case utf8.RuneCountInString(trim(*c.Name)) > maxName:
				bad = append(bad, detail(na.field+".name", "TOO_LONG", fmt.Sprintf("At most %d characters.", maxName)))
			default:
				na.name, na.key = trim(*c.Name), lowerTrim(*c.Name)
			}
			p.custom = append(p.custom, na)
		}
	}
	if len(bad) > 0 {
		return p, apikit.Invalid(bad...)
	}
	return p, nil
}

// peopleProblems is the stage that needs the meetup's people: each typed name
// must be on it, once.
func peopleProblems(s *snapshot, custom []namedAmount) []apikit.Detail {
	var bad []apikit.Detail
	on := map[string]bool{}
	for _, p := range s.people {
		on[p.Key] = true
	}
	seen := map[string]bool{}
	for _, c := range custom {
		switch {
		case c.key == "":
		case !on[c.key]:
			bad = append(bad, detail(c.field+".name", "NOT_IN_MEETUP", "That name is not on this meetup."))
		case seen[c.key]:
			bad = append(bad, detail(c.field+".name", "NOT_UNIQUE", "Each person once."))
		default:
			seen[c.key] = true
		}
	}
	return bad
}

// putSplit is PUT /v1/meetups/{id}/split: the whole panel is replaced, every
// share is stored, and the meetup moves to or from settled, in one transaction.
func (h *handler) putSplit(w http.ResponseWriter, r *http.Request) {
	headers(w)
	who, ok := h.organizer(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), txTimeout)
	defer cancel()
	pre, err := load(ctx, h.pool, id, false)
	if err == nil && !mine(who, pre) {
		err = apikit.NotFound()
	}
	var in splitIn
	if err == nil {
		err = readJSON(w, r, &in)
	}
	var p panel
	if err == nil {
		p, err = parsePanel(in)
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	b, err := bankOf(ctx, h.pool, pre.m.Account)
	if err != nil {
		fail(w, r, err)
		return
	}
	var out splitJSON
	err = inTx(ctx, h.pool, func(tx pgx.Tx) error {
		s, err := load(ctx, tx, id, true)
		if err != nil {
			return err
		}
		if !mine(who, s) {
			return apikit.NotFound()
		}
		if s.m.Status == "polling" {
			return notLockedYet()
		}
		if bad := peopleProblems(s, p.custom); len(bad) > 0 {
			return apikit.Invalid(bad...)
		}
		if ToPay(p.money, s.orderSum) > maxMoney {
			return apikit.Invalid(detail("bill_total", "OUT_OF_RANGE", "What is to pay must not be more than 999.999.999.999 ₫."))
		}
		typed := map[string]int64{}
		for _, c := range p.custom {
			typed[c.key] = c.amount
		}
		for i := range s.people {
			s.people[i].Custom = typed[s.people[i].Key]
		}
		s.m.Money, s.m.Mode = p.money, p.mode
		f := s.figures()
		now := bizclock.Now()
		if _, err := tx.Exec(ctx, `UPDATE meetups SET bill_total = $2, ship = $3, discount = $4, tip = $5, split_mode = $6, updated_at = $7
			WHERE id = $1`, id, p.money.Bill, p.money.Ship, p.money.Discount, p.money.Tip, p.mode, now); err != nil {
			return err
		}
		if err := storeShares(ctx, tx, s, f); err != nil {
			return err
		}
		status, err := settle(ctx, tx, s, f, now)
		if err != nil {
			return err
		}
		out = buildSplit(s, f, b, status)
		return nil
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, out)
}

// putPaid is PUT /v1/meetups/{id}/payments/{name}: one tick, stored with the
// refreshed shares and the settle decision.
func (h *handler) putPaid(w http.ResponseWriter, r *http.Request) {
	headers(w)
	who, ok := h.organizer(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), txTimeout)
	defer cancel()
	pre, err := load(ctx, h.pool, id, false)
	if err == nil && !mine(who, pre) {
		err = apikit.NotFound()
	}
	var in struct {
		IsPaid *bool `json:"is_paid"`
	}
	if err == nil {
		err = readJSON(w, r, &in)
	}
	if err == nil && in.IsPaid == nil {
		err = apikit.Invalid(detail("is_paid", "REQUIRED", "Say whether they have paid."))
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	b, err := bankOf(ctx, h.pool, pre.m.Account)
	if err != nil {
		fail(w, r, err)
		return
	}
	name := lowerTrim(r.PathValue("name"))
	var out splitJSON
	err = inTx(ctx, h.pool, func(tx pgx.Tx) error {
		s, err := load(ctx, tx, id, true)
		if err != nil {
			return err
		}
		if !mine(who, s) {
			return apikit.NotFound()
		}
		if s.m.Status == "polling" {
			return notLockedYet()
		}
		tag, err := tx.Exec(ctx, `UPDATE meetup_people SET has_paid = $3 WHERE meetup_id = $1 AND name_key = $2`, id, name, *in.IsPaid)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return apikit.Invalid(detail("paid", "NOT_IN_MEETUP", "That name is not on this meetup."))
		}
		for i := range s.people {
			if s.people[i].Key == name {
				s.people[i].Paid = *in.IsPaid
			}
		}
		f := s.figures()
		now := bizclock.Now()
		if err := storeShares(ctx, tx, s, f); err != nil {
			return err
		}
		status, err := settle(ctx, tx, s, f, now)
		if err != nil {
			return err
		}
		out = buildSplit(s, f, b, status)
		return nil
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, out)
}

type lineJSON struct {
	ItemName string `json:"item_name"`
	Size     string `json:"size"`
	Sugar    int    `json:"sugar"`
	Ice      string `json:"ice"`
	Note     string `json:"note"`
	Qty      int    `json:"qty"`
	Price    int64  `json:"price"`
}

type myShareJSON struct {
	Meetup      string     `json:"meetup"`
	Title       string     `json:"title"`
	Payer       string     `json:"payer"`
	Name        string     `json:"name"`
	Amount      int64      `json:"amount"`
	IsPaid      bool       `json:"is_paid"`
	IsPayer     bool       `json:"is_payer"`
	IsBillSaved bool       `json:"is_bill_saved"`
	Lines       []lineJSON `json:"lines"`
	QRState     string     `json:"qr_state"`
	QRPayload   *string    `json:"qr_payload"`
}

// ownsShare is who may read one name's share: the admin, the organizer for the
// payer's own card, or the holder of that name's edit token.
func (h *handler) ownsShare(ctx context.Context, who meetups.Who, s *snapshot, at int, payer int) (bool, error) {
	if who.IsAdmin() || (who.Account() != "" && who.Account() == s.m.Account && at == payer) {
		return true, nil
	}
	if who.TokenHash() == nil {
		return false, nil
	}
	var stored []byte
	err := h.pool.QueryRow(ctx, "SELECT edit_token_hash FROM meetup_people WHERE id = $1::text::uuid", s.people[at].ID).Scan(&stored)
	if err != nil {
		return false, err
	}
	return meetups.SameHash(who.TokenHash(), stored), nil
}

func (h *handler) lines(ctx context.Context, person string) ([]lineJSON, error) {
	rows, err := h.pool.Query(ctx, `SELECT mi.name, o.size, o.sugar, o.ice, o.note, o.qty, o.price
		FROM orders o JOIN menu_items mi ON mi.id = o.menu_item_id
		WHERE o.person_id = $1::text::uuid ORDER BY o.position, o.id`, person)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []lineJSON{}
	for rows.Next() {
		var l lineJSON
		if err := rows.Scan(&l.ItemName, &l.Size, &l.Sugar, &l.Ice, &l.Note, &l.Qty, &l.Price); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// getShare is GET /v1/meetups/{id}/shares/{name}: one person's own amount,
// drinks and code. A caller who does not own the name learns nothing but 403.
func (h *handler) getShare(w http.ResponseWriter, r *http.Request) {
	headers(w)
	who, err := meetups.Identify(r, h.admin, h.sessions)
	if err != nil {
		fail(w, r, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), txTimeout)
	defer cancel()
	s, err := load(ctx, h.pool, r.PathValue("id"), false)
	if err == nil && s == nil {
		err = apikit.NotFound()
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	key, at := lowerTrim(r.PathValue("name")), -1
	for i, p := range s.people {
		if p.Key == key {
			at = i
		}
	}
	if at < 0 {
		fail(w, r, apikit.NotFound())
		return
	}
	payer := s.payerIndex()
	owned, err := h.ownsShare(ctx, who, s, at, payer)
	switch {
	case err != nil:
		fail(w, r, err)
		return
	case !owned:
		apikit.Write(w, r, apikit.E(http.StatusForbidden, apikit.CodeDenied, "This device cannot see that share."))
		return
	case s.m.Status == "polling":
		fail(w, r, notLockedYet())
		return
	}
	if err := noQuery(r); err != nil {
		fail(w, r, err)
		return
	}
	b, err := bankOf(ctx, h.pool, s.m.Account)
	if err != nil {
		fail(w, r, err)
		return
	}
	lines, err := h.lines(ctx, s.people[at].ID)
	if err != nil {
		fail(w, r, err)
		return
	}
	f := s.figures()
	state, pl := qrFor(b, at == payer, f.Paid[at], f.Shares[at], s.m.Title)
	name := s.m.Payer
	if name == "" {
		name = s.people[payer].Name
	}
	apikit.JSON(w, http.StatusOK, myShareJSON{
		Meetup: s.m.ID, Title: s.m.Title, Payer: name, Name: s.people[at].Name, Amount: f.Shares[at],
		IsPaid: f.Paid[at], IsPayer: at == payer, IsBillSaved: s.m.Money.Bill > 0, Lines: lines,
		QRState: state, QRPayload: pl,
	})
}

var _ = errors.Is
