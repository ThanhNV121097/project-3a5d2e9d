package habits

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

// withMe is the two sets every statement starts from. me is the person's row on
// each meetup, matched by the same lower(btrim()) the name_key column holds, so
// Go never folds a case itself. payer is billing's rule: the person whose name
// is the meetup's payer text, else the person at position 1. $1 is the
// account's name.
const withMe = `WITH me AS (
	SELECT p.id, p.meetup_id, p.has_paid, p.share_amount
	FROM meetup_people p WHERE p.name_key = lower(btrim($1::text))
), payer AS (
	SELECT m.id AS meetup_id,
		COALESCE(
			(SELECT x.id FROM meetup_people x WHERE x.meetup_id = m.id AND x.name_key = lower(btrim(m.payer))),
			(SELECT x.id FROM meetup_people x WHERE x.meetup_id = m.id AND x.position = 1)) AS person_id
	FROM meetups m WHERE m.id IN (SELECT meetup_id FROM me)
) `

// A debt is on a meetup with a saved bill whose orders are locked or settled.
const debtWhere = ` m.bill_total > 0 AND m.status IN ('orders-locked', 'settled') AND `

const (
	oweFrom = ` FROM me JOIN meetups m ON m.id = me.meetup_id
		JOIN payer ON payer.meetup_id = m.id
		JOIN meetup_people pp ON pp.id = payer.person_id
		WHERE` + debtWhere + `me.id <> payer.person_id AND NOT me.has_paid AND me.share_amount > 0`

	owedFrom = ` FROM me JOIN meetups m ON m.id = me.meetup_id
		JOIN payer ON payer.meetup_id = m.id AND payer.person_id = me.id
		JOIN meetup_people q ON q.meetup_id = m.id AND q.id <> me.id
		WHERE` + debtWhere + `NOT q.has_paid AND q.share_amount > 0`
)

const (
	qAccount = `SELECT name, ($2::text IS NULL OR lower(btrim(name)) = lower(btrim($2::text)))
		FROM accounts WHERE id = $1::text::uuid`

	qFigures = withMe + `SELECT count(*) FILTER (WHERE m.status = 'settled'),
			count(*) FILTER (WHERE m.status = 'settled' AND payer.person_id = me.id)
		FROM me JOIN meetups m ON m.id = me.meetup_id JOIN payer ON payer.meetup_id = m.id`

	qOwe  = withMe + `SELECT m.id, m.title, pp.name, me.share_amount` + oweFrom + ` ORDER BY m.final_slot DESC, m.id LIMIT 200`
	qOwed = withMe + `SELECT m.id, m.title, q.name, q.share_amount` + owedFrom + ` ORDER BY m.final_slot DESC, m.id, q.position LIMIT 200`

	qOweSum  = withMe + `SELECT COALESCE(sum(me.share_amount), 0)::bigint` + oweFrom
	qOwedSum = withMe + `SELECT COALESCE(sum(q.share_amount), 0)::bigint` + owedFrom

	// The grid is bucketed on the business's clock, passed as $2, never the
	// connection's own zone: 23:30+07:00 stays Saturday on a server in UTC.
	qGrid = withMe + `SELECT (extract(isodow FROM l) - 1)::int AS day,
			CASE WHEN extract(hour FROM l) < 12 THEN 0 WHEN extract(hour FROM l) < 17 THEN 1 ELSE 2 END AS part,
			count(*)::int
		FROM (
			SELECT f.starts_at AT TIME ZONE $2::text AS l
			FROM me JOIN responses r ON r.person_id = me.id JOIN response_free_slots f ON f.response_id = r.id
			UNION ALL
			SELECT m.final_slot AT TIME ZONE $2::text
			FROM me JOIN meetups m ON m.id = me.meetup_id WHERE m.status = 'settled'
		) t GROUP BY 1, 2`

	// Ties by byte order, so the fifth and sixth drink never swap between loads.
	qDrinks = withMe + `SELECT mi.name, sum(o.qty)::int AS cups
		FROM me JOIN orders o ON o.person_id = me.id JOIN menu_items mi ON mi.id = o.menu_item_id
		GROUP BY mi.name ORDER BY cups DESC, lower(mi.name) COLLATE "C", mi.name COLLATE "C" LIMIT 5`

	qVenues = withMe + `SELECT v.id, v.name, count(*)::int AS visits
		FROM me JOIN meetups m ON m.id = me.meetup_id JOIN venues v ON v.id = m.venue_id
		WHERE m.status = 'settled'
		GROUP BY v.id, v.name ORDER BY visits DESC, lower(v.name) COLLATE "C", v.name COLLATE "C", v.id LIMIT 10`

	qHistory = withMe + `SELECT m.id, m.final_slot, m.title, v.id, v.name, m.bill_total,
			(SELECT count(*) FROM meetup_people x WHERE x.meetup_id = m.id)::int,
			(SELECT count(*) FROM meetup_people x WHERE x.meetup_id = m.id AND NOT x.has_paid AND x.id IS DISTINCT FROM payer.person_id)::int
		FROM me JOIN meetups m ON m.id = me.meetup_id JOIN venues v ON v.id = m.venue_id
		JOIN payer ON payer.meetup_id = m.id
		WHERE m.status = 'settled' ORDER BY m.final_slot DESC, m.id LIMIT 500`
)

// rowsOf runs one statement and reads every row; the statement's number goes
// into the error so a log line names the one that failed.
func rowsOf[T any](ctx context.Context, tx pgx.Tx, n int, sql string, args []any, scan func(pgx.Rows) (T, error)) ([]T, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("habits statement %d: %w", n, err)
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("habits statement %d: %w", n, err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("habits statement %d: %w", n, err)
	}
	return out, nil
}

func one(ctx context.Context, tx pgx.Tx, n int, sql string, args []any, dest ...any) error {
	if err := tx.QueryRow(ctx, sql, args...).Scan(dest...); err != nil {
		return fmt.Errorf("habits statement %d: %w", n, err)
	}
	return nil
}

// read works the statistics of one account out in a single read-only snapshot,
// so a card always equals the sum of its list. person, when given, only
// confirms the caller: it never chooses whose data is read.
func read(ctx context.Context, pool *pgxpool.Pool, account string, person *string) (*Stats, error) {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var name string
	var same bool
	err = tx.QueryRow(ctx, qAccount, account, person).Scan(&name, &same)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apikit.Unauthenticated()
	}
	if err != nil {
		return nil, fmt.Errorf("habits statement 0: %w", err)
	}
	if !same {
		return nil, denied()
	}

	s := &Stats{Person: name}
	by := []any{name}
	if err := one(ctx, tx, 2, qFigures, by, &s.Figures.Meetups, &s.Figures.TimesPaid); err != nil {
		return nil, err
	}
	if err := one(ctx, tx, 5, qOweSum, by, &s.Figures.YouOwe); err != nil {
		return nil, err
	}
	if err := one(ctx, tx, 5, qOwedSum, by, &s.Figures.OwedToYou); err != nil {
		return nil, err
	}
	if s.YouOwe, err = rowsOf(ctx, tx, 3, qOwe, by, func(r pgx.Rows) (o owed, err error) {
		err = r.Scan(&o.Meetup, &o.Title, &o.Payer, &o.Amount)
		return
	}); err != nil {
		return nil, err
	}
	if s.OwedToYou, err = rowsOf(ctx, tx, 4, qOwed, by, func(r pgx.Rows) (o owedBy, err error) {
		err = r.Scan(&o.Meetup, &o.Title, &o.Person, &o.Amount)
		return
	}); err != nil {
		return nil, err
	}
	type bucket struct{ day, part, count int }
	buckets, err := rowsOf(ctx, tx, 6, qGrid, []any{name, bizclock.Name()}, func(r pgx.Rows) (b bucket, err error) {
		err = r.Scan(&b.day, &b.part, &b.count)
		return
	})
	if err != nil {
		return nil, err
	}
	counts := map[int]int{}
	for _, b := range buckets {
		counts[b.day*3+b.part] = b.count
	}
	s.FreeGrid = fillGrid(counts)
	if s.TopDrinks, err = rowsOf(ctx, tx, 7, qDrinks, by, func(r pgx.Rows) (d drink, err error) {
		err = r.Scan(&d.Name, &d.Cups)
		return
	}); err != nil {
		return nil, err
	}
	if s.TopVenues, err = rowsOf(ctx, tx, 8, qVenues, by, func(r pgx.Rows) (v venue, err error) {
		err = r.Scan(&v.Venue, &v.Name, &v.Visits)
		return
	}); err != nil {
		return nil, err
	}
	if s.History, err = rowsOf(ctx, tx, 9, qHistory, by, func(r pgx.Rows) (p past, err error) {
		var at time.Time
		if err = r.Scan(&p.Meetup, &at, &p.Title, &p.Venue, &p.VenueName, &p.BillTotal, &p.PeopleCount, &p.StillOweCount); err != nil {
			return
		}
		p.Date = moment(at)
		return
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s, nil
}
