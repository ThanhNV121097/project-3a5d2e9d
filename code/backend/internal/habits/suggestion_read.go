package habits

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

// minSettled is how many settled meetups a person needs before a suggestion
// is drawn.
const minSettled = 2

// withMine is the caller's own settled meetups, matched on the name_key column
// so "lan " counts. $1 is the account's name.
const withMine = `WITH mine AS (
	SELECT DISTINCT p.meetup_id
	FROM meetup_people p JOIN meetups m ON m.id = p.meetup_id
	WHERE p.name_key = lower(btrim($1::text)) AND m.status = 'settled'
) `

const (
	qSettledCount = withMine + `SELECT count(*)::int FROM mine`

	qAnswerBudgets = withMine + `SELECT budget, count(*)::int FROM responses
		WHERE meetup_id IN (SELECT meetup_id FROM mine) GROUP BY budget`

	// One answer ticking two times of one cell counts once. The cell is bucketed
	// on the business's clock, passed as $2, never the connection's zone.
	qTimeCell = withMine + `SELECT (extract(isodow FROM l) - 1)::int AS day,
			CASE WHEN extract(hour FROM l) < 12 THEN 0 WHEN extract(hour FROM l) < 17 THEN 1 ELSE 2 END AS part,
			count(DISTINCT response_id)::int AS answers
		FROM (
			SELECT f.response_id, f.starts_at AT TIME ZONE $2::text AS l
			FROM response_free_slots f WHERE f.meetup_id IN (SELECT meetup_id FROM mine)
		) t GROUP BY 1, 2 ORDER BY answers DESC, day, part LIMIT 1`

	// $3 is the band's limit in VND, NULL when there is none. A venue with no
	// priced drink passes; ties go to the owner's order of venues.
	qVenue = withMine + `, c AS (
		SELECT v.id, v.name, v.position, count(*)::int AS visits,
			(SELECT min(mi.price) FROM menu_items mi WHERE mi.venue_id = v.id AND mi.price > 0) AS cheapest
		FROM mine JOIN meetups m ON m.id = mine.meetup_id JOIN venues v ON v.id = m.venue_id
		GROUP BY v.id, v.name, v.position
	) SELECT id, name, visits FROM c
		WHERE $3::bigint IS NULL OR cheapest IS NULL OR cheapest <= $3::bigint
		ORDER BY visits DESC, position, lower(name) COLLATE "C", name COLLATE "C", id LIMIT 1`
)

// readSuggestion works the suggestion out in one read-only snapshot, so the
// venue never disagrees with the gate. person only confirms the caller.
func readSuggestion(ctx context.Context, pool *pgxpool.Pool, account string, person *string) (*Suggestion, error) {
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
		return nil, fmt.Errorf("suggestion statement 0: %w", err)
	}
	if !same {
		return nil, denied()
	}

	by := []any{name}
	var settled int
	if err := one(ctx, tx, 1, qSettledCount, by, &settled); err != nil {
		return nil, err
	}
	if settled < minSettled {
		return nil, apikit.NotFound()
	}

	type budgetCount struct {
		key string
		n   int
	}
	groups, err := rowsOf(ctx, tx, 2, qAnswerBudgets, by, func(r pgx.Rows) (g budgetCount, err error) {
		err = r.Scan(&g.key, &g.n)
		return
	})
	if err != nil {
		return nil, err
	}
	s := &Suggestion{}
	chosen := map[string]int{}
	for _, g := range groups {
		s.AnswersTotal += g.n
		if g.key != "" {
			chosen[g.key] = g.n
		}
	}
	var limit *int64
	if key, ok := chooseBand(chosen); ok {
		s.Budget = &key
		if l, has := bandLimit(key); has {
			limit = &l
		}
	}

	type cellCount struct{ day, part, n int }
	cells, err := rowsOf(ctx, tx, 3, qTimeCell, []any{name, bizclock.Name()}, func(r pgx.Rows) (c cellCount, err error) {
		err = r.Scan(&c.day, &c.part, &c.n)
		return
	})
	if err != nil {
		return nil, err
	}
	if len(cells) > 0 {
		day, part := cells[0].day, partName(cells[0].part)
		s.Day, s.Part, s.AnswersFree = &day, &part, cells[0].n
	}

	type venueRow struct {
		id, name string
		visits   int
	}
	venues, err := rowsOf(ctx, tx, 4, qVenue, []any{name, bizclock.Name(), limit}, func(r pgx.Rows) (v venueRow, err error) {
		err = r.Scan(&v.id, &v.name, &v.visits)
		return
	})
	if err != nil {
		return nil, err
	}
	if len(venues) > 0 {
		v := venues[0]
		s.Venue, s.VenueName, s.Visits = &v.id, &v.name, v.visits
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s, nil
}
