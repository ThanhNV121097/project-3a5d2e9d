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

// minSettled is how many settled meetups the person needs before anything is suggested.
const minSettled = 2

// withMine is the caller's settled meetups, matched by the same lower(btrim())
// the name_key column holds, so a person on a meetup as "lan " counts. $1 is the
// account's name.
const withMine = `WITH mine AS (
	SELECT p.meetup_id FROM meetup_people p JOIN meetups m ON m.id = p.meetup_id
	WHERE p.name_key = lower(btrim($1::text)) AND m.status = 'settled'
) `

const (
	qMineCount = withMine + `SELECT count(*)::int FROM mine`

	qBudgets = withMine + `SELECT budget, count(*)::int FROM responses
		WHERE meetup_id IN (SELECT meetup_id FROM mine) GROUP BY budget`

	// One answer counts once in a cell however many of its ticks fall there, so
	// "free in 6 of 9 answers" can never read more than the whole. The cell is on
	// the business's clock ($2), never the connection's. Ties: earlier day, earlier part.
	qCell = withMine + `SELECT (extract(isodow FROM t.l) - 1)::int AS day,
			CASE WHEN extract(hour FROM t.l) < 12 THEN 0 WHEN extract(hour FROM t.l) < 17 THEN 1 ELSE 2 END AS part,
			count(DISTINCT t.response_id)::int AS answers
		FROM (
			SELECT f.response_id, f.starts_at AT TIME ZONE $2::text AS l
			FROM response_free_slots f WHERE f.meetup_id IN (SELECT meetup_id FROM mine)
		) t GROUP BY 1, 2 ORDER BY answers DESC, day, part LIMIT 1`

	// $2 is the band's limit in VND, NULL when there is none. A venue with no
	// priced drink is not excluded. Ties: the owner's order, then the name by
	// byte order so the pick never changes between loads.
	qVenue = withMine + `, c AS (
		SELECT v.id, v.name, v.position, count(*)::int AS visits,
			(SELECT min(mi.price) FROM menu_items mi WHERE mi.venue_id = v.id AND mi.price > 0) AS cheapest
		FROM mine JOIN meetups m ON m.id = mine.meetup_id JOIN venues v ON v.id = m.venue_id
		GROUP BY v.id, v.name, v.position
	) SELECT c.id, c.name, c.visits FROM c
		WHERE $2::bigint IS NULL OR c.cheapest IS NULL OR c.cheapest <= $2::bigint
		ORDER BY c.visits DESC, c.position, lower(c.name) COLLATE "C", c.name COLLATE "C", c.id LIMIT 1`
)

type bandCount struct {
	key string
	n   int
}

func stmt(n int, err error) error { return fmt.Errorf("suggestion statement %d: %w", n, err) }

// readSuggestion works the suggestion out in one read-only snapshot, so the
// venue never disagrees with the gate. person, when given, only confirms the
// caller: it never chooses whose data is read.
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
		return nil, stmt(0, err)
	}
	if !same {
		return nil, denied()
	}

	var settled int
	if err := tx.QueryRow(ctx, qMineCount, name).Scan(&settled); err != nil {
		return nil, stmt(1, err)
	}
	if settled < minSettled {
		return nil, apikit.NotFound()
	}

	out := &Suggestion{}
	counts, err := rowsOf(ctx, tx, 2, qBudgets, []any{name}, func(r pgx.Rows) (c bandCount, err error) {
		err = r.Scan(&c.key, &c.n)
		return
	})
	if err != nil {
		return nil, err
	}
	byBand := map[string]int{}
	for _, c := range counts {
		out.AnswersTotal += c.n
		byBand[c.key] = c.n
	}
	band, hasBand := chooseBand(byBand)
	if hasBand {
		out.Budget = &band
	}

	var day, part int
	err = tx.QueryRow(ctx, qCell, name, bizclock.Name()).Scan(&day, &part, &out.AnswersFree)
	switch {
	case err == nil:
		partKey := partName(part)
		out.Day, out.Part = &day, &partKey
	case !errors.Is(err, pgx.ErrNoRows):
		return nil, stmt(3, err)
	}

	var limit *int64
	if l, ok := bandLimit(band); hasBand && ok {
		limit = &l
	}
	var id, venueName string
	err = tx.QueryRow(ctx, qVenue, name, limit).Scan(&id, &venueName, &out.Visits)
	switch {
	case err == nil:
		out.Venue, out.VenueName = &id, &venueName
	case !errors.Is(err, pgx.ErrNoRows):
		return nil, stmt(4, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return out, nil
}
