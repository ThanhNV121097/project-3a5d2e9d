package data

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

const (
	defaultLimit = 12
	maxLimit     = 100
	maxQuery     = 80
)

// queryer is what both the pool and a transaction offer.
type queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Caller is who is asking, resolved once per request. PersonIDs are the
// meetup_people ids the request's edit token owns.
type Caller struct {
	Admin     bool
	AccountID string
	PersonIDs []string
}

// Page is the answer of a list.
type Page struct {
	Items []map[string]any `json:"items"`
	Total int64            `json:"total"`
	Page  int              `json:"page"`
	Limit int              `json:"limit"`
}

type args []any

func (a *args) add(v any) string {
	*a = append(*a, v)
	return "$" + strconv.Itoa(len(*a))
}

type problems []apikit.Detail

func (p *problems) add(field, code, msg string) {
	*p = append(*p, apikit.Detail{Field: field, Code: code, Message: msg})
}

func (p problems) err() error {
	if len(p) == 0 {
		return nil
	}
	return apikit.Invalid(p...)
}

// stamp is a moment as the API sends it: RFC 3339 on the business's clock.
func stamp(t time.Time) string { return t.In(bizclock.Zone()).Format(time.RFC3339) }

// parseMoment reads an RFC 3339 moment, or a bare day as its start at the business.
func parseMoment(s string) (t time.Time, dayOnly bool, err error) {
	if t, err = time.Parse(time.RFC3339, s); err == nil {
		return t, false, nil
	}
	t, err = time.ParseInLocation(time.DateOnly, s, bizclock.Zone())
	return t, true, err
}

// visibility is the read rule of DATA-003 pt 4 as a predicate; "" is everything.
func visibility(c *collection, caller Caller, codes []string, a *args) string {
	if caller.Admin {
		return ""
	}
	var parts []string
	switch c.Name {
	case "meetups":
		parts = append(parts, "t.source = 'assumed'")
		if caller.AccountID != "" {
			parts = append(parts, "t.account_id::text = "+a.add(caller.AccountID))
		}
		if len(codes) > 0 {
			parts = append(parts, "t.code = ANY("+a.add(codes)+"::text[])")
		}
	case "responses", "orders":
		parts = append(parts, "t.source = 'assumed'")
		if caller.AccountID != "" {
			parts = append(parts, "m.account_id::text = "+a.add(caller.AccountID))
		}
		if len(caller.PersonIDs) > 0 {
			parts = append(parts, "t.person_id::text = ANY("+a.add(caller.PersonIDs)+"::text[])")
		}
	default:
		return ""
	}
	return "(" + strings.Join(parts, " OR ") + ")"
}

type listPlan struct {
	where       []string
	args        args
	order       string
	page, limit int
}

var reserved = map[string]bool{"page": true, "limit": true, "q": true, "search": true, "sort": true}

func positive(q url.Values, name string, def int) (int, *apikit.Detail) {
	vs, ok := q[name]
	if !ok {
		return def, nil
	}
	if len(vs) == 1 {
		if n, err := strconv.Atoi(vs[0]); err == nil && n >= 1 && n <= 1<<24 {
			return n, nil
		}
	}
	return 0, &apikit.Detail{Field: name, Code: "INVALID_FORMAT", Message: "Give a whole number of 1 or more, once."}
}

// plan reads a list's parameters into a WHERE, an ORDER BY and a page, or the
// 422 that names every parameter at fault.
func plan(c *collection, caller Caller, q url.Values) (*listPlan, error) {
	p := &listPlan{page: 1, limit: defaultLimit, order: "t.position, t.id"}
	var bad problems
	if n, d := positive(q, "page", 1); d != nil {
		bad = append(bad, *d)
	} else {
		p.page = n
	}
	if n, d := positive(q, "limit", defaultLimit); d != nil {
		bad = append(bad, *d)
	} else {
		p.limit = min(n, maxLimit)
	}

	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if reserved[key] {
			continue
		}
		f, op := c.field(key), "="
		if f == nil {
			if base, ok := strings.CutSuffix(key, "_from"); ok {
				f, op = c.field(base), ">="
			} else if base, ok := strings.CutSuffix(key, "_to"); ok {
				f, op = c.field(base), "<="
			}
		}
		switch {
		case f == nil || f.Computed:
			bad.add(key, "UNKNOWN_PARAMETER", "There is no such filter.")
		case f.Type == tList:
			bad.add(key, "NOT_ALLOWED", "A list cannot be filtered.")
		case f.Private && !caller.Admin:
			bad.add(key, "NOT_ALLOWED", "This field cannot be filtered.")
		default:
			cond, d := filterCond(f, key, op, q[key], &p.args)
			if d != nil {
				bad = append(bad, *d)
			} else if cond != "" {
				p.where = append(p.where, cond)
			}
		}
	}

	words := strings.Fields(q.Get("q"))
	if utf8.RuneCountInString(q.Get("q")) > maxQuery {
		bad.add("q", "TOO_LONG", "At most 80 characters.")
		words = nil
	}
	if len(words) > 0 {
		if cols := searchCols(c, caller, q.Get("search"), &bad); len(cols) > 0 {
			for _, w := range words {
				pat := p.args.add(likeEscape(stripMarks(w)))
				ors := make([]string, 0, len(cols))
				for _, col := range cols {
					ors = append(ors, "chot_unaccent("+col+") LIKE '%' || chot_unaccent("+pat+") || '%' ESCAPE '\\'")
				}
				p.where = append(p.where, "("+strings.Join(ors, " OR ")+")")
			}
		}
	}

	if s := q.Get("sort"); s != "" {
		name, desc := strings.CutPrefix(s, "-")
		switch f := c.field(name); {
		case f == nil || f.Computed:
			bad.add("sort", "UNKNOWN_PARAMETER", "There is no field "+strconv.Quote(name)+" to sort by.")
		case f.Type == tList || (f.Private && !caller.Admin):
			bad.add("sort", "NOT_ALLOWED", "This field cannot be sorted by.")
		default:
			p.order = f.Col
			if desc {
				p.order += " DESC"
			}
			p.order += ", t.id"
		}
	}
	if err := bad.err(); err != nil {
		return nil, err
	}
	var codes []string
	if c.Name == "meetups" {
		for _, v := range q["code"] {
			if v != "" {
				codes = append(codes, v)
			}
		}
	}
	if v := visibility(c, caller, codes, &p.args); v != "" {
		p.where = append(p.where, v)
	}
	return p, nil
}

func filterCond(f *field, key, op string, raw []string, a *args) (string, *apikit.Detail) {
	vals := make([]string, 0, len(raw))
	for _, v := range raw {
		if v != "" {
			vals = append(vals, v)
		}
	}
	if len(vals) == 0 {
		return "", nil
	}
	detail := func(code, msg string) (string, *apikit.Detail) {
		return "", &apikit.Detail{Field: key, Code: code, Message: msg}
	}
	if op != "=" {
		switch f.Type {
		case tInt:
			n, err := strconv.ParseInt(vals[0], 10, 64)
			if err != nil {
				return detail("INVALID_FORMAT", "Give a whole number.")
			}
			return f.Col + " " + op + " " + a.add(n) + "::bigint", nil
		case tTime:
			t, dayOnly, err := parseMoment(vals[0])
			if err != nil {
				return detail("INVALID_FORMAT", "Give a moment like 2026-12-26T15:00:00+07:00 or a day.")
			}
			if dayOnly && op == "<=" {
				return f.Col + " < " + a.add(t.AddDate(0, 0, 1)) + "::timestamptz", nil
			}
			return f.Col + " " + op + " " + a.add(t) + "::timestamptz", nil
		}
		return detail("NOT_ALLOWED", "A range needs a number or a date.")
	}
	switch f.Type {
	case tInt:
		ns := make([]int64, 0, len(vals))
		for _, v := range vals {
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return detail("INVALID_FORMAT", "Give a whole number.")
			}
			ns = append(ns, n)
		}
		return f.Col + " = ANY(" + a.add(ns) + "::bigint[])", nil
	case tTime:
		ts := make([]time.Time, 0, len(vals))
		for _, v := range vals {
			t, _, err := parseMoment(v)
			if err != nil {
				return detail("INVALID_FORMAT", "Give a moment like 2026-12-26T15:00:00+07:00.")
			}
			ts = append(ts, t)
		}
		return f.Col + " = ANY(" + a.add(ts) + "::timestamptz[])", nil
	}
	return f.Col + " = ANY(" + a.add(vals) + "::text[])", nil
}

// searchCols are the columns `q` looks in: the fields named by `search`, or
// every text field the caller may read.
func searchCols(c *collection, caller Caller, search string, bad *problems) []string {
	var cols []string
	if strings.TrimSpace(search) != "" {
		for _, name := range strings.Split(search, ",") {
			name = strings.TrimSpace(name)
			f := c.field(name)
			switch {
			case f == nil || f.Type != tText || f.Computed || name == "id":
				bad.add("search", "UNKNOWN_PARAMETER", strconv.Quote(name)+" is not a field that can be searched.")
			case f.Private && !caller.Admin:
				bad.add("search", "NOT_ALLOWED", strconv.Quote(name)+" cannot be searched.")
			default:
				cols = append(cols, f.Col)
			}
		}
		return cols
	}
	for _, f := range c.Fields {
		if f.Type == tText && !f.Readonly && !f.NoSearch && (!f.Private || caller.Admin) {
			cols = append(cols, f.Col)
		}
	}
	return cols
}

// stripMarks drops combining marks, so a word typed with decomposed accents
// meets the same letters the database folds.
func stripMarks(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 0x300 && r <= 0x36f {
			return -1
		}
		return r
	}, s)
}

func likeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// rowInfo is what decides how much of a row the caller reads.
type rowInfo struct {
	id, source, acct, person string
	owner, author            bool
}

type built struct {
	rec  map[string]any
	info rowInfo
}

func (b *built) canRead(c *collection, f *field, caller Caller) bool {
	if !f.Private || caller.Admin {
		return true
	}
	if c.Name == "meetups" {
		return b.info.owner
	}
	return c.Name == "responses" && f.Name == "dietary" && (b.info.owner || b.info.author)
}

func selectList(c *collection) string {
	exprs := []string{}
	for _, f := range c.scalars() {
		exprs = append(exprs, f.selectExpr())
	}
	return strings.Join(exprs, ", ") + ", " + c.Meta
}

func build(c *collection, vals []any, caller Caller) *built {
	fields := c.scalars()
	meta := make([]string, 4)
	for i := range meta {
		meta[i], _ = vals[len(fields)+i].(string)
	}
	b := &built{rec: map[string]any{}}
	b.info = rowInfo{source: meta[0], acct: meta[2], person: meta[3]}
	b.info.owner = caller.AccountID != "" && b.info.acct == caller.AccountID
	b.info.author = b.info.person != "" && slices.Contains(caller.PersonIDs, b.info.person)
	for i := range fields {
		f := &fields[i]
		if f.Name == "id" {
			b.info.id, _ = vals[i].(string)
		}
		if !b.canRead(c, f, caller) {
			continue
		}
		switch v := vals[i].(type) {
		case nil:
		case time.Time:
			b.rec[f.Name] = stamp(v)
		case []any:
			out := make([]string, 0, len(v))
			for _, e := range v {
				out = append(out, fmt.Sprint(e))
			}
			b.rec[f.Name] = out
		default:
			b.rec[f.Name] = v
		}
	}
	if caller.Admin {
		b.rec["_source"] = meta[0]
	}
	return b
}

// Store reads and writes the collections.
type Store struct {
	db   queryer
	pool *pgxpool.Pool
}

// List answers one page of a collection to caller.
func (s *Store) List(ctx context.Context, c *collection, caller Caller, q url.Values) (*Page, error) {
	p, err := plan(c, caller, q)
	if err != nil {
		return nil, err
	}
	where := ""
	if len(p.where) > 0 {
		where = " WHERE " + strings.Join(p.where, " AND ")
	}
	var total int64
	countSQL := strings.Join([]string{"SELECT count(*) FROM", c.From, where}, " ")
	if err := s.db.QueryRow(ctx, countSQL, p.args...).Scan(&total); err != nil {
		return nil, err
	}
	a := slices.Clone(p.args)
	lim := a.add(p.limit)
	off := a.add((p.page - 1) * p.limit)
	listSQL := strings.Join([]string{"SELECT", selectList(c), "FROM", c.From, where, "ORDER BY", p.order, "LIMIT", lim, "OFFSET", off}, " ")
	recs, err := s.rows(ctx, c, caller, listSQL, a)
	if err != nil {
		return nil, err
	}
	out := &Page{Items: make([]map[string]any, 0, len(recs)), Total: total, Page: p.page, Limit: p.limit}
	for _, b := range recs {
		out.Items = append(out.Items, b.rec)
	}
	return out, nil
}

// One answers a record by id, or 404 when there is none or caller may not read it.
// code, when not nil, is the invite code presented with a meetup.
func (s *Store) One(ctx context.Context, c *collection, caller Caller, id string, code *string) (map[string]any, error) {
	var a args
	where := []string{"t.id = " + a.add(id)}
	var codes []string
	if code != nil {
		codes = []string{*code}
		where = append(where, "t.code = "+a.add(*code))
	}
	if v := visibility(c, caller, codes, &a); v != "" {
		where = append(where, v)
	}
	stmt := strings.Join([]string{"SELECT", selectList(c), "FROM", c.From, "WHERE", strings.Join(where, " AND "), "LIMIT 1"}, " ")
	recs, err := s.rows(ctx, c, caller, stmt, a)
	if err != nil {
		return nil, err
	}
	if len(recs) == 0 {
		return nil, apikit.NotFound()
	}
	return recs[0].rec, nil
}

// rows runs a record statement and fills in the list fields kept in child tables.
func (s *Store) rows(ctx context.Context, c *collection, caller Caller, stmt string, a args) ([]*built, error) {
	rows, err := s.db.Query(ctx, stmt, a...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var recs []*built
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return nil, err
		}
		recs = append(recs, build(c, vals, caller))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.children(ctx, c, caller, recs); err != nil {
		return nil, err
	}
	return recs, nil
}

func (s *Store) each(ctx context.Context, stmt string, ids []string, fn func(vals []any)) error {
	rows, err := s.db.Query(ctx, stmt, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return err
		}
		fn(vals)
	}
	return rows.Err()
}

func text0(v any) string {
	if t, ok := v.(time.Time); ok {
		return stamp(t)
	}
	s, _ := v.(string)
	return s
}

func (s *Store) children(ctx context.Context, c *collection, caller Caller, recs []*built) error {
	if len(recs) == 0 || (c.Name != "meetups" && c.Name != "responses") {
		return nil
	}
	ids := make([]string, 0, len(recs))
	for _, b := range recs {
		ids = append(ids, b.info.id)
	}
	grouped := func(stmt string) (map[string][]string, error) {
		m := map[string][]string{}
		err := s.each(ctx, stmt, ids, func(v []any) { m[text0(v[0])] = append(m[text0(v[0])], text0(v[1])) })
		return m, err
	}
	if c.Name == "responses" {
		free, err := grouped(`SELECT f.response_id, f.starts_at FROM response_free_slots f
			JOIN meetup_slots s ON s.meetup_id = f.meetup_id AND s.starts_at = f.starts_at
			WHERE f.response_id = ANY($1) ORDER BY f.response_id, s.position`)
		if err != nil {
			return err
		}
		for _, b := range recs {
			b.rec["free_slots"] = orEmpty(free[b.info.id])
		}
		return nil
	}
	slots, err := grouped("SELECT meetup_id, starts_at FROM meetup_slots WHERE meetup_id = ANY($1) ORDER BY meetup_id, position")
	if err != nil {
		return err
	}
	cands, err := grouped("SELECT meetup_id, venue_id FROM meetup_candidate_venues WHERE meetup_id = ANY($1) ORDER BY meetup_id, position")
	if err != nil {
		return err
	}
	people, paid := map[string][]string{}, map[string][]string{}
	err = s.each(ctx, "SELECT meetup_id, name, has_paid FROM meetup_people WHERE meetup_id = ANY($1) ORDER BY meetup_id, position", ids, func(v []any) {
		id, name := text0(v[0]), text0(v[1])
		people[id] = append(people[id], name)
		if on, _ := v[2].(bool); on {
			paid[id] = append(paid[id], name)
		}
	})
	if err != nil {
		return err
	}
	for _, b := range recs {
		b.rec["slots"] = orEmpty(slots[b.info.id])
		b.rec["candidate_venues"] = orEmpty(cands[b.info.id])
		b.rec["people"] = orEmpty(people[b.info.id])
		if b.canRead(c, c.field("paid"), caller) {
			b.rec["paid"] = orEmpty(paid[b.info.id])
		}
	}
	return nil
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
