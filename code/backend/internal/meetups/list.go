package meetups

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/data"
)

const (
	defaultLimit = 12
	maxLimit     = 100
	listTimeout  = 10 * 1000 * 1000 * 1000
)

// The order key of a card is the locked time, else the first proposed time.
const (
	countOpen    = `SELECT count(*) FROM meetups WHERE account_id = $1::text::uuid AND status <> 'settled'`
	countSettled = `SELECT count(*) FROM meetups WHERE account_id = $1::text::uuid AND status = 'settled'`

	pageOpen = `SELECT m.id FROM meetups m
		LEFT JOIN LATERAL (SELECT starts_at FROM meetup_slots WHERE meetup_id = m.id ORDER BY position LIMIT 1) fs ON true
		WHERE m.account_id = $1::text::uuid AND m.status <> 'settled'
		ORDER BY COALESCE(m.final_slot, fs.starts_at), m.id LIMIT $2 OFFSET $3`
	pageSettled = `SELECT m.id FROM meetups m
		LEFT JOIN LATERAL (SELECT starts_at FROM meetup_slots WHERE meetup_id = m.id ORDER BY position LIMIT 1) fs ON true
		WHERE m.account_id = $1::text::uuid AND m.status = 'settled'
		ORDER BY COALESCE(m.final_slot, fs.starts_at) DESC, m.id LIMIT $2 OFFSET $3`
)

type listQuery struct {
	settled     bool
	page, limit int
}

// parseList reads state, page and limit, naming every parameter at fault.
func parseList(q url.Values) (listQuery, []apikit.Detail) {
	out := listQuery{page: 1, limit: defaultLimit}
	var bad []apikit.Detail
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if k != "state" && k != "page" && k != "limit" {
			bad = append(bad, detail(k, "UNKNOWN_PARAMETER", "This route takes no such parameter."))
		}
	}
	values := func(name string) (string, bool, bool) {
		vs, present := q[name]
		if !present {
			return "", false, true
		}
		if len(vs) != 1 {
			bad = append(bad, detail(name, "INVALID_FORMAT", "Give it once."))
			return "", true, false
		}
		return vs[0], true, true
	}
	switch v, present, ok := values("state"); {
	case !ok:
	case !present || v == "":
		bad = append(bad, detail("state", "REQUIRED", "Give state=open or state=settled."))
	case v == "open":
	case v == "settled":
		out.settled = true
	default:
		bad = append(bad, detail("state", "NOT_ALLOWED", "Give state=open or state=settled."))
	}
	number := func(name string, into *int) {
		v, present, ok := values(name)
		if !present || !ok {
			return
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 1<<24 {
			bad = append(bad, detail(name, "INVALID_FORMAT", "Give a whole number of 1 or more."))
			return
		}
		*into = n
	}
	number("page", &out.page)
	number("limit", &out.limit)
	out.limit = min(out.limit, maxLimit)
	return out, bad
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	account, ok := h.account(w, r)
	if !ok {
		return
	}
	q, bad := parseList(r.URL.Query())
	if len(bad) > 0 {
		apikit.Write(w, r, apikit.Invalid(bad...))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), createTimeout*2)
	defer cancel()
	page, err := h.page(ctx, account, q)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, page)
}

// page runs the fixed statements of the list: the page's ids, the total, the
// records (through data's reader), and the answer counts.
func (h *handler) page(ctx context.Context, account string, q listQuery) (*data.Page, error) {
	countSQL, pageSQL := countOpen, pageOpen
	if q.settled {
		countSQL, pageSQL = countSettled, pageSettled
	}
	var total int64
	if err := h.pool.QueryRow(ctx, countSQL, account).Scan(&total); err != nil {
		return nil, err
	}
	ids, err := h.ids(ctx, pageSQL, account, q)
	if err != nil {
		return nil, err
	}
	out := &data.Page{Items: make([]map[string]any, 0, len(ids)), Total: total, Page: q.page, Limit: q.limit}
	if len(ids) == 0 {
		return out, nil
	}
	recs, err := h.store.OwnMeetups(ctx, account, ids)
	if err != nil {
		return nil, err
	}
	answered, err := h.answered(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		rec := recs[id]
		if rec == nil {
			continue
		}
		people, _ := rec["people"].([]string)
		rec["answered_count"] = answered[id]
		rec["people_count"] = len(people)
		out.Items = append(out.Items, rec)
	}
	return out, nil
}

func (h *handler) ids(ctx context.Context, sql, account string, q listQuery) ([]string, error) {
	rows, err := h.pool.Query(ctx, sql, account, q.limit, (q.page-1)*q.limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (h *handler) answered(ctx context.Context, ids []string) (map[string]int64, error) {
	rows, err := h.pool.Query(ctx, "SELECT meetup_id, count(*) FROM responses WHERE meetup_id = ANY($1::text[]) GROUP BY meetup_id", ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var id string
		var n int64
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}
