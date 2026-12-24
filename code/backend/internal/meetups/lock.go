package meetups

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

// lockInput is the whole body; a field it does not name is a 400. A pointer
// tells an absent or null field from a blank one.
type lockInput struct {
	FinalSlot *string `json:"final_slot"`
	Venue     *string `json:"venue"`
}

func text(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

// checkLock reads the sent time and venue against the meetup's own times and
// the venues that exist, and returns every problem together. The reads are
// advisory; the conditional UPDATE is what decides.
func (h *handler) checkLock(ctx context.Context, meetup string, in lockInput) (time.Time, string, []apikit.Detail, error) {
	var bad []apikit.Detail
	var slot time.Time
	switch raw := text(in.FinalSlot); {
	case raw == "":
		bad = append(bad, detail("final_slot", "REQUIRED", "Pick one of the proposed times."))
	default:
		t, err := time.Parse(time.RFC3339, raw)
		switch {
		case err != nil:
			bad = append(bad, detail("final_slot", "INVALID_FORMAT", "Give a moment like 2026-12-26T15:00:00+07:00."))
		case t.Nanosecond() != 0:
			bad = append(bad, detail("final_slot", "NOT_IN_MEETUP", "That is not one of the meetup's times."))
		default:
			found, err := h.exists(ctx, `SELECT 1 FROM meetup_slots WHERE meetup_id = $1 AND starts_at = $2`, meetup, t)
			if err != nil {
				return slot, "", nil, err
			}
			if found {
				slot = t
			} else {
				bad = append(bad, detail("final_slot", "NOT_IN_MEETUP", "That is not one of the meetup's times."))
			}
		}
	}
	venue := text(in.Venue)
	if venue == "" {
		bad = append(bad, detail("venue", "REQUIRED", "Pick a place."))
	} else {
		found, err := h.exists(ctx, `SELECT 1 FROM venues WHERE id = $1`, venue)
		if err != nil {
			return slot, "", nil, err
		}
		if !found {
			bad = append(bad, detail("venue", "UNKNOWN_REFERENCE", "There is no such place."))
		}
	}
	return slot, venue, bad, nil
}

func (h *handler) exists(ctx context.Context, sql string, args ...any) (bool, error) {
	var one int
	err := h.pool.QueryRow(ctx, sql, args...).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// lockErr gives a time or venue removed between the check and the write its
// contract answer instead of a 500.
func lockErr(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23503" {
		if strings.Contains(pg.ConstraintName, "final_slot") {
			return apikit.Invalid(detail("final_slot", "NOT_IN_MEETUP", "That is not one of the meetup's times."))
		}
		return apikit.Invalid(detail("venue", "UNKNOWN_REFERENCE", "There is no such place."))
	}
	return err
}

// lock is POST /v1/meetups/{id}/lock: polling becomes scheduled with the time
// and the venue, in one statement. The status test in its WHERE is the only
// decision about state, so of two simultaneous locks the second matches
// nothing and answers 409.
func (h *handler) lock(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	o, ok := h.organizerOrAdmin(w, r)
	if !ok {
		return
	}
	var in lockInput
	if !readBody(w, r, &in) {
		return
	}
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), createTimeout)
	defer cancel()
	if err := h.owned(ctx, o, id); err != nil {
		fail(w, r, err)
		return
	}
	slot, venue, bad, err := h.checkLock(ctx, id, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	if len(bad) > 0 {
		apikit.Write(w, r, apikit.Invalid(bad...))
		return
	}
	tag, err := h.pool.Exec(ctx, `
		UPDATE meetups SET status = 'scheduled', final_slot = $2, venue_id = $3, updated_at = $4
		WHERE id = $1 AND status = 'polling' AND ($5::text IS NULL OR account_id = $5::text::uuid)`,
		id, slot, venue, bizclock.Now(), o.accountFilter())
	if err != nil {
		fail(w, r, lockErr(err))
		return
	}
	if tag.RowsAffected() == 0 {
		fail(w, r, conflict("ALREADY_LOCKED", "This meetup is already locked."))
		return
	}
	rec, err := h.store.Meetup(ctx, o.caller(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, rec)
}
