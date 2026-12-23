package data

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

// MaxOrderLines is the most lines one order request carries.
const MaxOrderLines = 20

func invalid(field, code, msg string) error {
	return apikit.Invalid(apikit.Detail{Field: field, Code: code, Message: msg})
}

// lockMeetup holds the meetup's row for the transaction, so two adds to one
// meetup take their positions one after the other.
func lockMeetup(ctx context.Context, q queryer, id string) error {
	var one int
	err := q.QueryRow(ctx, "SELECT 1 FROM meetups WHERE id = $1 FOR UPDATE", id).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return invalid("meetup", "UNKNOWN_REFERENCE", "There is no such meetup.")
	}
	return err
}

// ensurePerson is the meetup_people row of a name on a meetup, made when the
// meetup has none.
func ensurePerson(ctx context.Context, q queryer, meetup, name string) (string, error) {
	var id string
	err := q.QueryRow(ctx, "SELECT id::text FROM meetup_people WHERE meetup_id = $1 AND name_key = lower(btrim($2))", meetup, name).Scan(&id)
	if err == nil || !errors.Is(err, pgx.ErrNoRows) {
		return id, err
	}
	err = q.QueryRow(ctx, `INSERT INTO meetup_people (meetup_id, name, position)
		VALUES ($1, btrim($2), (SELECT COALESCE(MAX(position), 0) + 1 FROM meetup_people WHERE meetup_id = $1))
		RETURNING id::text`, meetup, name).Scan(&id)
	return id, err
}

func renamePerson(ctx context.Context, q queryer, person, name string) error {
	_, err := q.Exec(ctx, "UPDATE meetup_people SET name = btrim($2) WHERE id::text = $1 AND name <> btrim($2)", person, name)
	return err
}

// ---- responses ----

func (s *Store) saveResponse(ctx context.Context, tx pgx.Tx, c *collection, id string, create bool, ck *checked, now time.Time) error {
	v := ck.vals
	meetup, name := v["meetup"].(string), v["name"].(string)
	if err := lockMeetup(ctx, tx, meetup); err != nil {
		return err
	}
	var ticks []time.Time
	for _, raw := range v["free_slots"].([]string) {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return invalid("free_slots", "INVALID_FORMAT", "Give moments like 2026-12-26T15:00:00+07:00.")
		}
		var ok bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM meetup_slots WHERE meetup_id = $1 AND starts_at = $2)", meetup, t).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return invalid("free_slots", "NOT_IN_MEETUP", raw+" is not one of the meetup's times.")
		}
		if slices.ContainsFunc(ticks, t.Equal) {
			return invalid("free_slots", "NOT_UNIQUE", "Each time once.")
		}
		ticks = append(ticks, t)
	}

	if create {
		person, err := ensurePerson(ctx, tx, meetup, name)
		if err != nil {
			return err
		}
		source := "app"
		if ck.source != nil {
			source = *ck.source
		}
		if err := insertRow(ctx, tx, c, id, v, map[string]any{"person_id": person}, source, now); err != nil {
			return err
		}
	} else {
		var curMeetup, person string
		if err := tx.QueryRow(ctx, "SELECT meetup_id, person_id::text FROM responses WHERE id = $1 FOR UPDATE", id).Scan(&curMeetup, &person); err != nil {
			return err
		}
		if curMeetup != meetup {
			return invalid("meetup", "NOT_ALLOWED", "An answer cannot move to another meetup.")
		}
		if err := renamePerson(ctx, tx, person, name); err != nil {
			return err
		}
		if _, err := updateRow(ctx, tx, c, id, v, nil, ck.source, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM response_free_slots WHERE response_id = $1", id); err != nil {
			return err
		}
	}
	for _, t := range ticks {
		if _, err := tx.Exec(ctx, "INSERT INTO response_free_slots (response_id, meetup_id, starts_at) VALUES ($1, $2, $3)", id, meetup, t); err != nil {
			return err
		}
	}
	return nil
}

// ---- orders ----

// priceOf is what a cup of item costs in size: the menu's price, plus the
// extra for L. field names the field to blame.
func priceOf(ctx context.Context, q queryer, item, size, itemField, sizeField string) (int64, error) {
	var price, up int64
	err := q.QueryRow(ctx, "SELECT price, size_up FROM menu_items WHERE id = $1", item).Scan(&price, &up)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, invalid(itemField, "UNKNOWN_REFERENCE", "There is no such drink.")
	}
	if err != nil {
		return 0, err
	}
	if size == "L" {
		if up <= 0 {
			return 0, invalid(sizeField, "NOT_ALLOWED", "This drink has no size L.")
		}
		price += up
	}
	return price, nil
}

func (s *Store) saveOrder(ctx context.Context, tx pgx.Tx, c *collection, id string, create bool, ck *checked, now time.Time) error {
	v := ck.vals
	meetup, name := v["meetup"].(string), v["person"].(string)
	item, size := v["item"].(string), v["size"].(string)
	if err := lockMeetup(ctx, tx, meetup); err != nil {
		return err
	}
	if create {
		price, err := priceOf(ctx, tx, item, size, "item", "size")
		if err != nil {
			return err
		}
		person, err := ensurePerson(ctx, tx, meetup, name)
		if err != nil {
			return err
		}
		source := "app"
		if ck.source != nil {
			source = *ck.source
		}
		return insertRow(ctx, tx, c, id, v, map[string]any{"person_id": person, "price": price}, source, now)
	}
	var curMeetup, person, curItem, curSize string
	var price int64
	err := tx.QueryRow(ctx, "SELECT meetup_id, person_id::text, menu_item_id, size, price FROM orders WHERE id = $1 FOR UPDATE", id).
		Scan(&curMeetup, &person, &curItem, &curSize, &price)
	if err != nil {
		return err
	}
	if curMeetup != meetup {
		return invalid("meetup", "NOT_ALLOWED", "An order cannot move to another meetup.")
	}
	// A menu change never re-prices a line already stored; changing the drink
	// or the size does.
	if item != curItem || size != curSize {
		if price, err = priceOf(ctx, tx, item, size, "item", "size"); err != nil {
			return err
		}
	}
	if err := renamePerson(ctx, tx, person, name); err != nil {
		return err
	}
	_, err = updateRow(ctx, tx, c, id, v, map[string]any{"price": price}, ck.source, now)
	return err
}

// ---- the public adds ----

var (
	responseAllowed = []string{"meetup", "name", "free_slots", "area", "budget", "favourite", "dietary"}
	serverSet       = []string{"id", "price", "rsvp", "source", "_source", "created_at", "updated_at"}
	lineAllowed     = []string{"item", "size", "sugar", "ice", "note", "qty"}
)

// strip removes the fields the server sets itself and refuses, as 400, any
// other that is not allowed.
func strip(b map[string]any, prefix string, allowed []string) error {
	var details []apikit.Detail
	for k := range b {
		switch {
		case slices.Contains(serverSet, k):
			delete(b, k)
		case !slices.Contains(allowed, k):
			details = append(details, apikit.Detail{Field: prefix + k, Code: "UNKNOWN_FIELD", Message: "This request does not take that field."})
		}
	}
	if len(details) == 0 {
		return nil
	}
	sort.Slice(details, func(i, j int) bool { return details[i].Field < details[j].Field })
	return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request carries a field this API does not take.", details...)
}

// parseAddResponse checks a visitor's survey answer without touching the database.
func parseAddResponse(b body) (*checked, error) {
	if err := strip(b, "", responseAllowed); err != nil {
		return nil, err
	}
	ck, bad := validate(collections["responses"], b)
	return ck, bad.err()
}

// orderAdd is a visitor's cart, checked.
type orderAdd struct {
	meetup, person string
	lines          []map[string]any
}

// parseAddOrder checks a cart without touching the database.
func parseAddOrder(b body) (*orderAdd, error) {
	raw, present := b["lines"]
	arr, isList := raw.([]any)
	if !present || !isList || len(arr) == 0 {
		return nil, invalid("lines", "REQUIRED", "Send 1 to 20 lines.")
	}
	if len(arr) > MaxOrderLines {
		return nil, invalid("lines", "TOO_MANY", fmt.Sprintf("At most %d lines.", MaxOrderLines))
	}
	delete(b, "lines")
	if err := strip(b, "", []string{"meetup", "person"}); err != nil {
		return nil, err
	}
	out := &orderAdd{}
	var bad problems
	for i, e := range arr {
		line, ok := e.(map[string]any)
		if !ok {
			return nil, invalid(fmt.Sprintf("lines[%d]", i), "INVALID_FORMAT", "A line is an object.")
		}
		if err := strip(line, fmt.Sprintf("lines[%d].", i), lineAllowed); err != nil {
			return nil, err
		}
		for _, k := range []string{"meetup", "person"} {
			if v, ok := b[k]; ok {
				line[k] = v
			}
		}
		ck, problem := validate(collections["orders"], line)
		for _, d := range problem {
			if d.Field == "meetup" || d.Field == "person" {
				if i == 0 {
					bad = append(bad, d)
				}
				continue
			}
			d.Field = fmt.Sprintf("lines[%d].%s", i, d.Field)
			bad = append(bad, d)
		}
		if len(problem) == 0 {
			out.meetup, _ = ck.vals["meetup"].(string)
			out.person, _ = ck.vals["person"].(string)
			out.lines = append(out.lines, ck.vals)
		}
	}
	if err := bad.err(); err != nil {
		return nil, err
	}
	return out, nil
}

// AddResponse stores a visitor's survey answer and answers its id.
func (s *Store) AddResponse(ctx context.Context, ck *checked) (string, error) {
	id := newID()
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		return s.save(ctx, tx, collections["responses"], id, true, ck, bizclock.Now())
	})
	return id, classify(err, false)
}

// AddOrder stores all the lines of a cart or none, priced from the menu, and
// answers their ids.
func (s *Store) AddOrder(ctx context.Context, in *orderAdd) ([]string, error) {
	c := collections["orders"]
	ids := make([]string, 0, len(in.lines))
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockMeetup(ctx, tx, in.meetup); err != nil {
			return err
		}
		person, err := ensurePerson(ctx, tx, in.meetup, in.person)
		if err != nil {
			return err
		}
		now := bizclock.Now()
		for i, line := range in.lines {
			item, _ := line["item"].(string)
			size, _ := line["size"].(string)
			price, err := priceOf(ctx, tx, item, size, fmt.Sprintf("lines[%d].item", i), fmt.Sprintf("lines[%d].size", i))
			if err != nil {
				return err
			}
			id := newID()
			if err := insertRow(ctx, tx, c, id, line, map[string]any{"person_id": person, "price": price}, "app", now); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return nil
	})
	if err != nil {
		return nil, classify(err, false)
	}
	return ids, nil
}

// adminLines is the owner's cart: the same lines, validated and stored the
// same way, with no allowance used.
func parseLines(b body) (*orderAdd, error) {
	return parseAddOrder(b)
}

// Created is a record a visitor just made, read back in full for them — the
// meetup's organizer would read it, and the author made it.
func (s *Store) Created(ctx context.Context, c *collection, id string) (map[string]any, error) {
	rec, err := s.One(ctx, c, Caller{Admin: true}, id, nil)
	if err != nil {
		return nil, err
	}
	delete(rec, "_source")
	return rec, nil
}

func hasLines(b body) bool {
	_, ok := b["lines"]
	return ok
}

var _ = strings.TrimSpace
