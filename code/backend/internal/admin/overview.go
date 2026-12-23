package admin

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

// overviewTimeout bounds all ten aggregates together.
const overviewTimeout = 5 * time.Second

type meetupCounts struct {
	Total      int64 `json:"total"`
	InProgress int64 `json:"in_progress"`
}

type cupCounts struct {
	Total  int64 `json:"total"`
	Orders int64 `json:"orders"`
}

type paidCounts struct {
	Count     int64 `json:"count"`
	OfSettled int64 `json:"of_settled"`
}

type monthCount struct {
	Month string `json:"month"`
	Count int64  `json:"count"`
}

type kindCount struct {
	Kind string `json:"kind"`
	Cups int64  `json:"cups"`
}

type venueCount struct {
	Venue string `json:"venue"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type statusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

type rsvpCounts struct {
	Going    int64 `json:"going"`
	NotGoing int64 `json:"not_going"`
	Pending  int64 `json:"pending"`
}

type weekCount struct {
	WeekStart string `json:"week_start"`
	Count     int64  `json:"count"`
}

// Overview is the body of GET /v1/admin/overview: aggregates only, nothing a
// guest or an organizer typed.
type Overview struct {
	Meetups          meetupCounts  `json:"meetups"`
	Organizers       int64         `json:"organizers"`
	Cups             cupCounts     `json:"cups"`
	BillsFullyPaid   paidCounts    `json:"bills_fully_paid"`
	MeetupsByMonth   []monthCount  `json:"meetups_by_month"`
	CupsByKind       []kindCount   `json:"cups_by_kind"`
	MeetupsByVenue   []venueCount  `json:"meetups_by_venue"`
	MeetupsByStatus  []statusCount `json:"meetups_by_status"`
	AnswersCollected int64         `json:"answers_collected"`
	RSVP             rsvpCounts    `json:"rsvp"`
	OutstandingVND   int64         `json:"outstanding_vnd"`
	MeetupsPerWeek   []weekCount   `json:"meetups_per_week"`
}

// statuses is the lifecycle, in the order the chart lists it.
var statuses = []string{"polling", "scheduled", "orders-locked", "settled"}

// The instant that puts a meetup in a month or a week: the locked time, else
// the first proposed one. It is turned into the Vietnam calendar BEFORE it is
// truncated, so 23:30 on the 31st stays in December.
const instantCTE = `
WITH inst AS (
	SELECT COALESCE(m.final_slot,
		(SELECT s.starts_at FROM meetup_slots s WHERE s.meetup_id = m.id AND s.position = 1)) AS at
	FROM meetups m
)`

const byMonthSQL = instantCTE + `
SELECT bucket, count(*) FROM (
	SELECT to_char(at AT TIME ZONE $1::text, 'YYYY-MM') AS bucket FROM inst WHERE at IS NOT NULL
) b GROUP BY bucket ORDER BY bucket DESC LIMIT 12`

const byWeekSQL = instantCTE + `
SELECT bucket, count(*) FROM (
	SELECT to_char(date_trunc('week', at AT TIME ZONE $1::text), 'YYYY-MM-DD') AS bucket FROM inst WHERE at IS NOT NULL
) b GROUP BY bucket ORDER BY bucket DESC LIMIT 12`

// readOverview runs the aggregates in one read-only snapshot, so the cards and
// the charts describe the same instant.
func readOverview(ctx context.Context, pool *pgxpool.Pool) (*Overview, error) {
	ctx, cancel := context.WithTimeout(ctx, overviewTimeout)
	defer cancel()
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	o := &Overview{}
	var settled int64
	if err := tx.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE status = 'settled'), count(DISTINCT account_id) FROM meetups`,
	).Scan(&o.Meetups.Total, &settled, &o.Organizers); err != nil {
		return nil, err
	}
	o.Meetups.InProgress = o.Meetups.Total - settled
	o.BillsFullyPaid.OfSettled = settled

	if err := tx.QueryRow(ctx, `
		SELECT count(*) FROM meetups m
		WHERE m.status = 'settled' AND NOT EXISTS (
			SELECT 1 FROM meetup_people p
			WHERE p.meetup_id = m.id AND NOT p.has_paid AND p.name_key <> lower(btrim(m.payer)))`,
	).Scan(&o.BillsFullyPaid.Count); err != nil {
		return nil, err
	}

	if o.MeetupsByStatus, err = byStatus(ctx, tx); err != nil {
		return nil, err
	}
	if o.MeetupsByMonth, err = buckets(ctx, tx, byMonthSQL, func(b string, n int64) monthCount { return monthCount{b, n} }); err != nil {
		return nil, err
	}
	if o.MeetupsPerWeek, err = buckets(ctx, tx, byWeekSQL, func(b string, n int64) weekCount { return weekCount{b, n} }); err != nil {
		return nil, err
	}

	if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(qty), 0)::bigint, count(*) FROM orders`).
		Scan(&o.Cups.Total, &o.Cups.Orders); err != nil {
		return nil, err
	}
	if o.CupsByKind, err = cupsByKind(ctx, tx); err != nil {
		return nil, err
	}
	if o.MeetupsByVenue, err = byVenue(ctx, tx); err != nil {
		return nil, err
	}

	if err := tx.QueryRow(ctx, `
		SELECT count(*),
			count(*) FILTER (WHERE rsvp = 'going'),
			count(*) FILTER (WHERE rsvp = 'not-going'),
			count(*) FILTER (WHERE rsvp = 'pending')
		FROM responses`,
	).Scan(&o.AnswersCollected, &o.RSVP.Going, &o.RSVP.NotGoing, &o.RSVP.Pending); err != nil {
		return nil, err
	}

	// Shares of everyone but the payer who has not paid, on every meetup with a
	// saved bill. An empty payer matches nobody, so then everyone is a non-payer.
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(sum(p.share_amount), 0)::bigint
		FROM meetup_people p JOIN meetups m ON m.id = p.meetup_id
		WHERE m.bill_total > 0 AND NOT p.has_paid AND p.name_key <> lower(btrim(m.payer))`,
	).Scan(&o.OutstandingVND); err != nil {
		return nil, err
	}
	return o, nil
}

func byStatus(ctx context.Context, tx pgx.Tx) ([]statusCount, error) {
	rows, err := tx.Query(ctx, `SELECT status, count(*) FROM meetups GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[string]int64{}
	for rows.Next() {
		var s string
		var n int64
		if err := rows.Scan(&s, &n); err != nil {
			return nil, err
		}
		seen[s] = n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]statusCount, len(statuses))
	for i, s := range statuses {
		out[i] = statusCount{Status: s, Count: seen[s]}
	}
	return out, nil
}

// buckets reads the latest twelve month or week buckets and answers them
// oldest first. A bucket with no meetup is absent, not zero.
func buckets[T any](ctx context.Context, tx pgx.Tx, query string, make1 func(string, int64) T) ([]T, error) {
	rows, err := tx.Query(ctx, query, bizclock.Name())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		var b string
		var n int64
		if err := rows.Scan(&b, &n); err != nil {
			return nil, err
		}
		out = append(out, make1(b, n))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	slices.Reverse(out)
	return out, nil
}

func cupsByKind(ctx context.Context, tx pgx.Tx) ([]kindCount, error) {
	rows, err := tx.Query(ctx, `
		SELECT mi.kind, sum(o.qty)::bigint AS cups
		FROM orders o JOIN menu_items mi ON mi.id = o.menu_item_id
		WHERE mi.kind <> ''
		GROUP BY mi.kind ORDER BY cups DESC, mi.kind LIMIT 10`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []kindCount{}
	for rows.Next() {
		var k kindCount
		if err := rows.Scan(&k.Kind, &k.Cups); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

func byVenue(ctx context.Context, tx pgx.Tx) ([]venueCount, error) {
	rows, err := tx.Query(ctx, `
		SELECT v.id, v.name, count(*) AS n
		FROM meetups m JOIN venues v ON v.id = m.venue_id
		GROUP BY v.id, v.name ORDER BY n DESC, v.name, v.id LIMIT 10`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []venueCount{}
	for rows.Next() {
		var v venueCount
		if err := rows.Scan(&v.Venue, &v.Name, &v.Count); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
