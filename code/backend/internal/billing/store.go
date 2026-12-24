package billing

import (
	"context"
	"errors"
	"math"
	"math/big"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/auth"
)

// querier is what a pool and a transaction both offer.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type meetupRow struct {
	ID, Title, Payer, Status, Mode string
	Money                          Money
	OrdersLocked                   bool
	Account                        string
}

type personRow struct {
	ID, Name, Key string
	Position      int
	Paid          bool
	Custom        int64
}

// snapshot is one meetup as the rule needs it: the row, the people in order,
// and what each ordered.
type snapshot struct {
	m        meetupRow
	people   []personRow
	ordered  []*big.Int
	orderSum int64
}

// clamp turns a sum into an int64; a figure that large only comes from data the
// caps forbid, and the to_pay bound refuses it before anything is stored.
func clamp(b *big.Int) int64 {
	if !b.IsInt64() {
		return math.MaxInt64 / 8
	}
	return min(b.Int64(), math.MaxInt64/8)
}

// load reads a meetup, its people and their ordered amounts. With lock the
// meetup's row is held for the transaction. A missing meetup is nil, nil.
func load(ctx context.Context, q querier, id string, lock bool) (*snapshot, error) {
	stmt := `SELECT id, title, payer, status, split_mode, bill_total, ship, discount, tip,
		orders_locked_at IS NOT NULL, COALESCE(account_id::text, '') FROM meetups WHERE id = $1`
	if lock {
		stmt += " FOR UPDATE"
	}
	s := &snapshot{}
	m := &s.m
	err := q.QueryRow(ctx, stmt, id).Scan(&m.ID, &m.Title, &m.Payer, &m.Status, &m.Mode,
		&m.Money.Bill, &m.Money.Ship, &m.Money.Discount, &m.Money.Tip, &m.OrdersLocked, &m.Account)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx, `SELECT id::text, name, name_key, position, has_paid, custom_share
		FROM meetup_people WHERE meetup_id = $1 ORDER BY position, id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p personRow
		if err := rows.Scan(&p.ID, &p.Name, &p.Key, &p.Position, &p.Paid, &p.Custom); err != nil {
			return nil, err
		}
		s.people = append(s.people, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	sums := map[string]*big.Int{}
	orows, err := q.Query(ctx, `SELECT person_id::text, SUM(price * qty)::text FROM orders WHERE meetup_id = $1 GROUP BY person_id`, id)
	if err != nil {
		return nil, err
	}
	defer orows.Close()
	for orows.Next() {
		var person, text string
		if err := orows.Scan(&person, &text); err != nil {
			return nil, err
		}
		n, ok := new(big.Int).SetString(text, 10)
		if !ok {
			return nil, errors.New("an order sum is not a number")
		}
		sums[person] = n
	}
	if err := orows.Err(); err != nil {
		return nil, err
	}
	total := new(big.Int)
	s.ordered = make([]*big.Int, len(s.people))
	for i, p := range s.people {
		s.ordered[i] = new(big.Int)
		if n, ok := sums[p.ID]; ok {
			s.ordered[i] = n
			total.Add(total, n)
		}
	}
	s.orderSum = clamp(total)
	return s, nil
}

func (s *snapshot) payerIndex() int {
	keys := make([]string, len(s.people))
	for i, p := range s.people {
		keys[i] = p.Key
	}
	return PayerIndex(keys, lowerTrim(s.m.Payer))
}

func (s *snapshot) members() []Member {
	out := make([]Member, len(s.people))
	for i, p := range s.people {
		out[i] = Member{Name: p.Name, Ordered: s.ordered[i], Custom: p.Custom, Paid: p.Paid}
	}
	return out
}

func (s *snapshot) figures() Figures {
	return Compute(s.members(), s.m.Money, s.m.Mode, s.payerIndex(), s.orderSum)
}

// bank is where a transfer lands, as far as a QR needs it. It never leaves the
// process except inside a payload string.
type bank struct {
	bin, number string
	ok          bool
}

// bankOf reads the organizer's saved bank through auth; none is not an error.
func bankOf(ctx context.Context, pool *pgxpool.Pool, account string) (bank, error) {
	if account == "" {
		return bank{}, nil
	}
	p, err := auth.Profile(ctx, pool, account)
	if errors.Is(err, pgx.ErrNoRows) {
		return bank{}, nil
	}
	if err != nil {
		return bank{}, err
	}
	b, known := auth.BankByCode(p.BankCode)
	if !known || p.BankAccountNumber == "" {
		return bank{}, nil
	}
	return bank{bin: b.BIN, number: p.BankAccountNumber, ok: true}, nil
}

// QR states, tested in this order (BILL-005 pt 4).
const (
	qrNothing = "NOTHING_TO_TRANSFER"
	qrMissing = "MISSING_ACCOUNT"
	qrReady   = "READY"
)

func qrFor(b bank, isPayer, isPaid bool, share int64, title string) (string, *string) {
	switch {
	case isPayer || isPaid || share == 0:
		return qrNothing, nil
	case !b.ok:
		return qrMissing, nil
	}
	p := payload(b.bin, b.number, share, title)
	return qrReady, &p
}

// storeShares writes each person's typed amount and computed share in one
// statement. With no bill saved nothing is stored: every share is 0.
func storeShares(ctx context.Context, q querier, s *snapshot, f Figures) error {
	ids := make([]string, len(s.people))
	custom := make([]int64, len(s.people))
	share := make([]int64, len(s.people))
	for i, p := range s.people {
		ids[i], custom[i] = p.ID, p.Custom
		if s.m.Money.Bill > 0 {
			share[i] = f.Shares[i]
		}
	}
	_, err := q.Exec(ctx, `UPDATE meetup_people p SET custom_share = v.custom, share_amount = v.share
		FROM unnest($2::text[], $3::bigint[], $4::bigint[]) AS v(id, custom, share)
		WHERE p.id = v.id::uuid AND p.meetup_id = $1`, s.m.ID, ids, custom, share)
	return err
}

// settle moves the meetup to or from settled by the decision of f, with the
// status in the WHERE so a concurrent change is never overwritten. It returns
// the status the meetup has now.
func settle(ctx context.Context, q querier, s *snapshot, f Figures, now time.Time) (string, error) {
	switch {
	case f.Settles && (s.m.Status == "scheduled" || s.m.Status == "orders-locked"):
		_, err := q.Exec(ctx, `UPDATE meetups SET status = 'settled', updated_at = $2
			WHERE id = $1 AND status IN ('scheduled', 'orders-locked')`, s.m.ID, now)
		return "settled", err
	case !f.Settles && s.m.Status == "settled":
		back := "scheduled"
		if s.m.OrdersLocked {
			back = "orders-locked"
		}
		_, err := q.Exec(ctx, `UPDATE meetups SET status = CASE WHEN orders_locked_at IS NOT NULL THEN 'orders-locked' ELSE 'scheduled' END,
			updated_at = $2 WHERE id = $1 AND status = 'settled'`, s.m.ID, now)
		return back, err
	}
	return s.m.Status, nil
}

// Refresh recomputes and stores every share of one meetup inside the caller's
// transaction, only when a bill is saved. It changes no status and no tick; the
// lock story calls it once orders are locked, when the shares become final.
func Refresh(ctx context.Context, tx pgx.Tx, meetupID string, _ time.Time) error {
	s, err := load(ctx, tx, meetupID, false)
	if err != nil || s == nil || s.m.Money.Bill == 0 {
		return err
	}
	return storeShares(ctx, tx, s, s.figures())
}
