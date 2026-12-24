package meetups

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sort"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/data"
)

// maxWriteBody is the largest body the organizer's two small writes read.
const maxWriteBody = 64 << 10

// organizer is who is calling an organizer's route: an account, or the admin
// (who may touch any meetup). A guest's edit token is never read here.
type organizer struct {
	account string
	admin   bool
}

func (o organizer) caller() data.Caller { return data.Caller{Admin: o.admin, AccountID: o.account} }

// organizerOrAdmin resolves the credential of a write, or answers 401 and
// reports false.
func (h *handler) organizerOrAdmin(w http.ResponseWriter, r *http.Request) (organizer, bool) {
	if h.admin != nil {
		admin, err := h.admin.IsAdmin(r)
		if err != nil {
			fail(w, r, err)
			return organizer{}, false
		}
		if admin {
			return organizer{admin: true}, true
		}
	}
	id, ok := h.account(w, r)
	return organizer{account: id}, ok
}

// owned is nil when o may touch meetup id: 404 for a missing meetup and for
// another account's alike, so nothing tells them apart. It is the one place
// that decides who may touch a meetup on these routes.
func (h *handler) owned(ctx context.Context, o organizer, id string) error {
	var one int
	var err error
	if o.admin {
		err = h.pool.QueryRow(ctx, `SELECT 1 FROM meetups WHERE id = $1`, id).Scan(&one)
	} else {
		err = h.pool.QueryRow(ctx, `SELECT 1 FROM meetups WHERE id = $1 AND account_id = $2::text::uuid`, id, o.account).Scan(&one)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return apikit.NotFound()
	}
	return err
}

// accountFilter is the account an UPDATE is limited to; nil for the admin.
func (o organizer) accountFilter() any {
	if o.admin {
		return nil
	}
	return o.account
}

// readBody checks the content type and reads the one JSON object of a write,
// refusing a field the contract does not define. It answers and reports false
// when the body is not acceptable.
func readBody(w http.ResponseWriter, r *http.Request, v any) bool {
	if e := jsonOnly(r); e != nil {
		apikit.Write(w, r, e)
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxWriteBody)
	if e := apikit.Decode(w, r, v); e != nil {
		apikit.Write(w, r, e)
		return false
	}
	return true
}

// one is GET /v1/my-meetups/{id}: the organizer's own meetup, private fields
// included.
func (h *handler) one(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	account, ok := h.account(w, r)
	if !ok {
		return
	}
	if q := r.URL.Query(); len(q) > 0 {
		keys := make([]string, 0, len(q))
		for k := range q {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		bad := make([]apikit.Detail, 0, len(keys))
		for _, k := range slices.Compact(keys) {
			bad = append(bad, detail(k, "UNKNOWN_PARAMETER", "This route takes no such parameter."))
		}
		apikit.Write(w, r, apikit.Invalid(bad...))
		return
	}
	o := organizer{account: account}
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), createTimeout)
	defer cancel()
	if err := h.owned(ctx, o, id); err != nil {
		fail(w, r, err)
		return
	}
	rec, err := h.store.Meetup(ctx, o.caller(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, rec)
}
