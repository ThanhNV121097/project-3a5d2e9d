// Package orders is drink orders: the guest's side (sending a cart under a
// name, replacing it with the edit token, removing it, all before the organizer
// locks the orders, priced from the venue's menu and never by the browser) and
// the organizer's (the totals by person and by drink, and the lock).
package orders

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/data"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/meetups"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/ratelimit"
)

const (
	addsPerHour = 20
	txTimeout   = 5 * time.Second
	maxBody     = 64 << 10
)

// Deps is what the order routes need. Adds is the one allowance of public adds
// per address that data and meetups share (nil makes a private one).
type Deps struct {
	Pool     *pgxpool.Pool
	Admin    meetups.Admin
	Sessions meetups.Sessions
	Adds     *ratelimit.Limiter

	// AfterLock runs inside the lock's transaction once it has moved scheduled
	// to orders-locked; nil leaves it out. An error rolls the lock back.
	AfterLock func(ctx context.Context, tx pgx.Tx, meetupID string, now time.Time) error

	// fault, set by a test, fails a replacement after its old lines are deleted.
	fault func() error
}

type handler struct {
	pool     *pgxpool.Pool
	admin    meetups.Admin
	sessions meetups.Sessions
	adds     *ratelimit.Limiter
	store    *data.Store
	fault    func() error

	afterLock func(ctx context.Context, tx pgx.Tx, meetupID string, now time.Time) error
}

func newHandler(d Deps) *handler {
	h := &handler{pool: d.Pool, admin: d.Admin, sessions: d.Sessions, adds: d.Adds, store: data.NewStore(d.Pool), fault: d.fault, afterLock: d.AfterLock}
	if h.adds == nil {
		h.adds = ratelimit.New(addsPerHour, time.Hour)
	}
	return h
}

// Register mounts the replacement and the removal of one's own order, and the
// organizer's totals and lock (no /api: the edge strips it). They have more
// segments than data's /v1/{collection}/{id}.
func Register(mux *http.ServeMux, d Deps) {
	h := newHandler(d)
	mux.HandleFunc("PUT /v1/meetups/{id}/orders/{name}", h.replace)
	mux.HandleFunc("DELETE /v1/meetups/{id}/orders/{name}", h.remove)
	mux.HandleFunc("GET /v1/meetups/{id}/order-totals", h.totals)
	mux.HandleFunc("POST /v1/meetups/{id}/lock-orders", h.lock)
}

// Add answers a cart posted to /v1/orders, handed to data.Deps.GuestOrder once
// data has read the body.
func Add(d Deps) func(http.ResponseWriter, *http.Request, map[string]any) {
	return newHandler(d).add
}

func noStore(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store") }

func fail(w http.ResponseWriter, r *http.Request, err error) {
	if e := apikit.Classify(err); e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "request_id", w.Header().Get(apikit.RequestIDHeader), "method", r.Method, "path", r.URL.Path, "err", err)
	}
	apikit.Fail(w, r, err)
}

func conflict(code, msg string) error {
	return apikit.E(http.StatusConflict, apikit.CodeConflict, msg, apikit.Detail{Code: code, Message: msg})
}

func nameTaken() error {
	return conflict("NAME_TAKEN", "Someone with this name has already ordered. Use a different name.")
}

func denied() error {
	return apikit.E(http.StatusForbidden, apikit.CodeDenied, "This device cannot change that order.")
}

// gate is the one rule of when orders may be written: after the time and venue
// are locked and before the organizer locks the orders.
func gate(status string) error {
	switch status {
	case "polling":
		return conflict("NOT_LOCKED_YET", "The time and venue are not locked yet, so nobody can order.")
	case "orders-locked", "settled":
		return conflict("ORDERS_LOCKED", "Orders are locked.")
	}
	return nil
}

// guestErr gives the unique violation two devices claiming one name can end in
// its contract answer.
func guestErr(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "uq_meetup_people_meetup_id_name_key" {
		return nameTaken()
	}
	return err
}

func inTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// state is the meetup row an order write holds for its transaction.
type state struct{ status, venue, account string }

// lockMeetup holds the meetup's row, so the organizer's lock and orders of one
// meetup take turns and two new names take their places one after the other.
func lockMeetup(ctx context.Context, tx pgx.Tx, id string) (*state, error) {
	var s state
	err := tx.QueryRow(ctx, `SELECT status, COALESCE(venue_id, ''), COALESCE(account_id::text, '') FROM meetups WHERE id = $1 FOR UPDATE`, id).
		Scan(&s.status, &s.venue, &s.account)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &s, err
}

type menuItem struct{ price, sizeUp int64 }

// priceOf is what a cup costs: the menu's price, plus the extra for L.
func (m menuItem) priceOf(size string) int64 {
	if size == "L" {
		return m.price + m.sizeUp
	}
	return m.price
}

// menuProblems reads the venue's menu for the lines and names, together, each
// line whose drink is not on it or whose size it does not have.
func menuProblems(ctx context.Context, tx pgx.Tx, venue string, lines []line) (map[string]menuItem, []apikit.Detail, error) {
	ids := make([]string, 0, len(lines))
	for _, l := range lines {
		ids = append(ids, l.Item)
	}
	rows, err := tx.Query(ctx, "SELECT id, price, size_up FROM menu_items WHERE venue_id = $1 AND id = ANY($2::text[])", venue, ids)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	menu := map[string]menuItem{}
	for rows.Next() {
		var id string
		var m menuItem
		if err := rows.Scan(&id, &m.price, &m.sizeUp); err != nil {
			return nil, nil, err
		}
		menu[id] = m
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	var bad []apikit.Detail
	for _, l := range lines {
		m, ok := menu[l.Item]
		switch {
		case !ok:
			bad = append(bad, d(fmt.Sprintf("lines[%d].item", l.At), "UNKNOWN_REFERENCE", "That drink is not on this venue's menu."))
		case l.Size == "L" && m.sizeUp <= 0:
			bad = append(bad, d(fmt.Sprintf("lines[%d].size", l.At), "NOT_ALLOWED", "This drink has no size L."))
		}
	}
	return menu, bad, nil
}

func hasLines(ctx context.Context, tx pgx.Tx, person string) (bool, error) {
	var yes bool
	err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM orders WHERE person_id = $1::text::uuid)", person).Scan(&yes)
	return yes, err
}

const insertLines = `
INSERT INTO orders (id, meetup_id, person_id, menu_item_id, size, sugar, ice, note, qty, price, source, position, created_at, updated_at)
SELECT u.id, $1::text, $2::text::uuid, u.item, u.size, u.sugar::smallint, u.ice, u.note, u.qty::smallint, u.price, 'app',
       ($3::bigint + u.ord - 1)::int, $4::timestamptz, $4::timestamptz
FROM unnest($5::text[], $6::text[], $7::text[], $8::int[], $9::text[], $10::text[], $11::int[], $12::bigint[])
     WITH ORDINALITY AS u(id, item, size, sugar, ice, note, qty, price, ord)`

// store writes every line of a cart in one statement, priced from the menu, and
// answers them as the API shows an order line.
func store(ctx context.Context, tx pgx.Tx, meetup string, p meetups.Person, lines []line, menu map[string]menuItem) ([]map[string]any, error) {
	var base int64
	if err := tx.QueryRow(ctx, "SELECT COALESCE(MAX(position), -1) + 1 FROM orders").Scan(&base); err != nil {
		return nil, err
	}
	now := bizclock.Now()
	n := len(lines)
	ids, items, sizes, ices, notes := make([]string, n), make([]string, n), make([]string, n), make([]string, n), make([]string, n)
	sugars, qtys := make([]int32, n), make([]int32, n)
	prices := make([]int64, n)
	out := make([]map[string]any, n)
	for i, l := range lines {
		ids[i], items[i], sizes[i], ices[i], notes[i] = data.NewID(), l.Item, l.Size, l.Ice, l.Note
		sugars[i], qtys[i], prices[i] = int32(l.Sugar), int32(l.Qty), menu[l.Item].priceOf(l.Size)
		out[i] = map[string]any{
			"id": ids[i], "meetup": meetup, "person": p.Name, "item": l.Item, "size": l.Size, "sugar": l.Sugar,
			"ice": l.Ice, "note": l.Note, "qty": l.Qty, "price": prices[i], "updated_at": now.In(bizclock.Zone()).Format(time.RFC3339),
		}
	}
	if _, err := tx.Exec(ctx, insertLines, meetup, p.ID, base, now, ids, items, sizes, sugars, ices, notes, qtys, prices); err != nil {
		return nil, err
	}
	return out, nil
}

// spend counts one add against the caller's address and answers the 429 when
// the hour's allowance is gone. The admin is never counted.
func (h *handler) spend(w http.ResponseWriter, r *http.Request, who meetups.Who) bool {
	if who.IsAdmin() {
		return true
	}
	ok, wait := h.adds.Allow(ratelimit.ClientIP(r))
	if ok {
		return true
	}
	w.Header().Set("Retry-After", strconv.Itoa(max(1, int(wait.Seconds())+1)))
	apikit.Write(w, r, apikit.E(http.StatusTooManyRequests, apikit.CodeRateLimited, "Too many requests. Try again later."))
	return false
}

// add is a guest's cart: the checks that need no database, the hour's
// allowance, then one transaction that holds the meetup, checks the gate and
// the menu, makes or finds the person and stores every line, or none.
func (h *handler) add(w http.ResponseWriter, r *http.Request, b map[string]any) {
	noStore(w)
	c, err := parseCart(b, true)
	if err != nil {
		fail(w, r, err)
		return
	}
	who, err := meetups.Identify(r, h.admin, h.sessions)
	if err != nil {
		fail(w, r, err)
		return
	}
	if !h.spend(w, r, who) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), txTimeout)
	defer cancel()
	var items []map[string]any
	var token string
	err = inTx(ctx, h.pool, func(tx pgx.Tx) error {
		m, err := lockMeetup(ctx, tx, c.meetup)
		if err != nil {
			return err
		}
		if m == nil {
			return apikit.Invalid(d("meetup", "UNKNOWN_REFERENCE", "There is no such meetup."))
		}
		if err := gate(m.status); err != nil {
			return err
		}
		menu, bad, err := menuProblems(ctx, tx, m.venue, c.lines)
		if err != nil {
			return err
		}
		if len(bad) > 0 {
			return apikit.Invalid(bad...)
		}
		p, err := meetups.ResolvePerson(ctx, tx, who, c.meetup, m.account, c.person, "person", true)
		if err != nil {
			return err
		}
		if !p.Owned {
			return nameTaken()
		}
		if !p.Created {
			if has, err := hasLines(ctx, tx, p.ID); err != nil {
				return err
			} else if has {
				return nameTaken()
			}
		}
		token = p.Token
		items, err = store(ctx, tx, c.meetup, p, c.lines, menu)
		return err
	})
	if err != nil {
		fail(w, r, guestErr(err))
		return
	}
	out := map[string]any{"items": items}
	if token != "" {
		out["edit_token"] = token
	}
	w.Header().Set("Location", "/v1/orders/"+items[0]["id"].(string))
	apikit.JSON(w, http.StatusCreated, out)
}

// readBody reads the replacement's one JSON object, its numbers kept exact.
func readBody(w http.ResponseWriter, r *http.Request) (map[string]any, error) {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return nil, malformed("Send the body as application/json.")
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.UseNumber()
	var b map[string]any
	if err := dec.Decode(&b); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return nil, malformed("The request body is too large.")
		}
		return nil, malformed("The request body is not a JSON object.")
	}
	if b == nil || dec.More() {
		return nil, malformed("The request body is not a single JSON object.")
	}
	return b, nil
}

// owned runs the shared start of a change of one's own order inside tx: the
// meetup (404), the name on it (404), the right to write as it (403) and the
// gate (409), in that order.
func (h *handler) owned(ctx context.Context, tx pgx.Tx, who meetups.Who, meetup, name string) (*state, meetups.Person, error) {
	m, err := lockMeetup(ctx, tx, meetup)
	if err != nil {
		return nil, meetups.Person{}, err
	}
	if m == nil {
		return nil, meetups.Person{}, apikit.NotFound()
	}
	p, err := meetups.ResolvePerson(ctx, tx, who, meetup, m.account, name, "name", false)
	if err != nil {
		return nil, p, err
	}
	if !p.Owned {
		return nil, p, denied()
	}
	return m, p, gate(m.status)
}

// replace swaps every line of one's own order for the lines sent, in one step.
func (h *handler) replace(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	b, err := readBody(w, r)
	if err != nil {
		fail(w, r, err)
		return
	}
	name, bad := checkPerson(r.PathValue("name"), "name")
	c, err := parseCart(b, false)
	if len(bad) > 0 {
		var e *apikit.Error
		switch {
		case errors.As(err, &e) && e.Status == http.StatusUnprocessableEntity:
			bad = append(bad, e.Details...)
		case err != nil:
			fail(w, r, err)
			return
		}
		fail(w, r, apikit.Invalid(bad...))
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	who, err := meetups.Identify(r, h.admin, h.sessions)
	if err != nil {
		fail(w, r, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), txTimeout)
	defer cancel()
	meetup := r.PathValue("id")
	var items []map[string]any
	err = inTx(ctx, h.pool, func(tx pgx.Tx) error {
		m, p, err := h.owned(ctx, tx, who, meetup, name)
		if err != nil {
			return err
		}
		if has, err := hasLines(ctx, tx, p.ID); err != nil {
			return err
		} else if !has {
			return apikit.NotFound()
		}
		menu, bad, err := menuProblems(ctx, tx, m.venue, c.lines)
		if err != nil {
			return err
		}
		if len(bad) > 0 {
			return apikit.Invalid(bad...)
		}
		if _, err := tx.Exec(ctx, "DELETE FROM orders WHERE person_id = $1::text::uuid", p.ID); err != nil {
			return err
		}
		if h.fault != nil {
			if err := h.fault(); err != nil {
				return err
			}
		}
		items, err = store(ctx, tx, meetup, p, c.lines, menu)
		return err
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, map[string]any{"items": items})
}

// remove deletes every line of one's own order; the name stays on the meetup.
func (h *handler) remove(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var first [1]byte
	if n, _ := io.ReadFull(http.MaxBytesReader(w, r.Body, 1), first[:]); n > 0 {
		fail(w, r, malformed("This route takes no body."))
		return
	}
	name, bad := checkPerson(r.PathValue("name"), "name")
	if len(bad) > 0 {
		fail(w, r, apikit.Invalid(bad...))
		return
	}
	who, err := meetups.Identify(r, h.admin, h.sessions)
	if err != nil {
		fail(w, r, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), txTimeout)
	defer cancel()
	err = inTx(ctx, h.pool, func(tx pgx.Tx) error {
		_, p, err := h.owned(ctx, tx, who, r.PathValue("id"), name)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "DELETE FROM orders WHERE person_id = $1::text::uuid", p.ID)
		return err
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
