package orders

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/data"
)

// caller is who is calling an organizer's route: an account, or the admin,
// who may touch any meetup.
type caller struct {
	admin   bool
	account string
}

func (c caller) data() data.Caller { return data.Caller{Admin: c.admin, AccountID: c.account} }

// organizerOrAdmin reads the credential of an organizer's route: 401 with no
// session, 403 when a guest's edit token came without one. A token that comes
// with a session is ignored.
func (h *handler) organizerOrAdmin(r *http.Request) (caller, error) {
	if h.admin != nil {
		admin, err := h.admin.IsAdmin(r)
		if err != nil {
			return caller{}, err
		}
		if admin {
			return caller{admin: true}, nil
		}
	}
	id, ok, err := h.sessions.Account(r)
	if err != nil {
		return caller{}, err
	}
	if ok {
		return caller{account: id}, nil
	}
	if r.Header.Get("X-Edit-Token") != "" {
		return caller{}, denied()
	}
	return caller{}, apikit.Unauthenticated()
}

// mine is nil when the meetup's account is c's (or c is the admin): a sample
// meetup has no account and is nobody's, so it answers as a missing one.
func (c caller) mine(account string) error {
	if c.admin || (account != "" && strings.EqualFold(account, c.account)) {
		return nil
	}
	return apikit.NotFound()
}

// The bodies of the totals. The key set exists once, here.
type totalLine struct {
	Item      string `json:"item"`
	ItemName  string `json:"item_name"`
	Size      string `json:"size"`
	Sugar     int64  `json:"sugar"`
	Ice       string `json:"ice"`
	Note      string `json:"note"`
	Qty       int64  `json:"qty"`
	Price     int64  `json:"price"`
	LineTotal int64  `json:"line_total"`
}

type personTotals struct {
	Name  string      `json:"name"`
	Total int64       `json:"total"`
	Lines []totalLine `json:"lines"`
}

type drinkTotals struct {
	Item     string   `json:"item"`
	ItemName string   `json:"item_name"`
	Size     string   `json:"size"`
	Sugar    int64    `json:"sugar"`
	Ice      string   `json:"ice"`
	Cups     int64    `json:"cups"`
	For      []string `json:"for"`
	Amount   int64    `json:"amount"`

	fold string
}

type orderTotals struct {
	Title      string         `json:"title"`
	Status     string         `json:"status"`
	Cups       int64          `json:"cups"`
	Total      int64          `json:"total"`
	ByPerson   []personTotals `json:"by_person"`
	WaitingFor []string       `json:"waiting_for"`
	ByDrink    []drinkTotals  `json:"by_drink"`
}

// linesSQL orders the people by their name without accents, then by the key,
// so the browser renders in the order received whatever the cluster's collation.
const linesSQL = `
SELECT p.name, o.menu_item_id, mi.name, chot_unaccent(mi.name), o.size, o.sugar, o.ice, o.note, o.qty, o.price
FROM orders o
JOIN meetup_people p ON p.id = o.person_id
JOIN menu_items mi ON mi.id = o.menu_item_id
WHERE o.meetup_id = $1
ORDER BY chot_unaccent(p.name_key), p.name_key, o.position, o.id`

const waitingSQL = `
SELECT p.name FROM meetup_people p
WHERE p.meetup_id = $1 AND NOT EXISTS (SELECT 1 FROM orders o WHERE o.person_id = p.id)
ORDER BY p.position`

// readTotals reads the figures, both groupings and who is waiting from one
// snapshot, so a guest's replacement of their lines cannot show half.
func (h *handler) readTotals(ctx context.Context, c caller, id string) (*orderTotals, error) {
	tx, err := h.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	out := &orderTotals{ByPerson: []personTotals{}, WaitingFor: []string{}, ByDrink: []drinkTotals{}}
	var account string
	err = tx.QueryRow(ctx, `SELECT title, status, COALESCE(account_id::text, '') FROM meetups WHERE id = $1`, id).
		Scan(&out.Title, &out.Status, &account)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apikit.NotFound()
	}
	if err != nil {
		return nil, err
	}
	if err := c.mine(account); err != nil {
		return nil, err
	}

	rows, err := tx.Query(ctx, linesSQL, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	drinkAt := map[string]int{}
	for rows.Next() {
		var name string
		var l totalLine
		var fold string
		if err := rows.Scan(&name, &l.Item, &l.ItemName, &fold, &l.Size, &l.Sugar, &l.Ice, &l.Note, &l.Qty, &l.Price); err != nil {
			return nil, err
		}
		l.LineTotal = l.Price * l.Qty
		out.Cups += l.Qty
		out.Total += l.LineTotal

		if n := len(out.ByPerson); n == 0 || out.ByPerson[n-1].Name != name {
			out.ByPerson = append(out.ByPerson, personTotals{Name: name, Lines: []totalLine{}})
		}
		p := &out.ByPerson[len(out.ByPerson)-1]
		p.Lines = append(p.Lines, l)
		p.Total += l.LineTotal

		// A cup is the drink with its size, sugar and ice; the note is not part
		// of it, so a note-only difference is the same cup at the counter.
		key := strings.Join([]string{l.Item, l.Size, itoa(l.Sugar), l.Ice}, "|")
		i, seen := drinkAt[key]
		if !seen {
			i = len(out.ByDrink)
			drinkAt[key] = i
			out.ByDrink = append(out.ByDrink, drinkTotals{Item: l.Item, ItemName: l.ItemName, Size: l.Size, Sugar: l.Sugar, Ice: l.Ice, For: []string{}, fold: fold})
		}
		g := &out.ByDrink[i]
		g.Cups += l.Qty
		g.Amount += l.LineTotal
		// People arrive one after another, so a person's cups meet the last name.
		if n := len(g.For); n == 0 || g.For[n-1] != name {
			g.For = append(g.For, name)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	sort.SliceStable(out.ByDrink, func(i, j int) bool {
		a, b := out.ByDrink[i], out.ByDrink[j]
		switch {
		case a.Cups != b.Cups:
			return a.Cups > b.Cups
		case a.fold != b.fold:
			return a.fold < b.fold
		case a.Item != b.Item:
			return a.Item < b.Item
		case a.Size != b.Size:
			return a.Size < b.Size
		case a.Sugar != b.Sugar:
			return a.Sugar < b.Sugar
		}
		return a.Ice < b.Ice
	})

	wait, err := tx.Query(ctx, waitingSQL, id)
	if err != nil {
		return nil, err
	}
	defer wait.Close()
	for wait.Next() {
		var name string
		if err := wait.Scan(&name); err != nil {
			return nil, err
		}
		out.WaitingFor = append(out.WaitingFor, name)
	}
	if err := wait.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func itoa(n int64) string {
	const digits = "0123456789"
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for ; n > 0; n /= 10 {
		i--
		b[i] = digits[n%10]
	}
	return string(b[i:])
}

// totals is GET /v1/meetups/{id}/order-totals: the organizer's reading of what
// was ordered, by person and by drink. Sums use the price stored when each line
// was sent.
func (h *handler) totals(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	w.Header().Add("Vary", "Cookie")
	c, err := h.organizerOrAdmin(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	if q := r.URL.Query(); len(q) > 0 {
		keys := make([]string, 0, len(q))
		for k := range q {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		bad := make([]apikit.Detail, 0, len(keys))
		for _, k := range keys {
			bad = append(bad, d(k, "UNKNOWN_PARAMETER", "This route takes no such parameter."))
		}
		fail(w, r, apikit.Invalid(bad...))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), txTimeout)
	defer cancel()
	out, err := h.readTotals(ctx, c, r.PathValue("id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, out)
}
