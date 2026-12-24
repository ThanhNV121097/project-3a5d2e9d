package orders

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

const maxLockBody = 1 << 10

// noFields checks the lock's body: empty, or a JSON object with no field. A
// field the contract does not define is a 400, never ignored.
func noFields(w http.ResponseWriter, r *http.Request) error {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxLockBody))
	if err != nil {
		return malformed("The request body is too large.")
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return malformed("Send the body as application/json.")
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	if e := apikit.Decode(w, r, &struct{}{}); e != nil {
		return e
	}
	return nil
}

// lockOrders moves scheduled to orders-locked under the meetup's row lock, the
// same lock every order write takes, so a write either finishes before the
// lock or sees it and answers 409. A repeat leaves the meetup as it is.
func (h *handler) lockOrders(ctx context.Context, c caller, id string) error {
	return inTx(ctx, h.pool, func(tx pgx.Tx) error {
		var status, account string
		var locked bool
		err := tx.QueryRow(ctx, `SELECT status, COALESCE(account_id::text, ''), orders_locked_at IS NOT NULL FROM meetups WHERE id = $1 FOR UPDATE`, id).
			Scan(&status, &account, &locked)
		if errors.Is(err, pgx.ErrNoRows) {
			return apikit.NotFound()
		}
		if err != nil {
			return err
		}
		if err := c.mine(account); err != nil {
			return err
		}
		now := bizclock.Now()
		switch status {
		case "polling":
			return conflict("NOT_LOCKED_YET", "Lock the time and venue first, then guests can order.")
		case "scheduled":
			if _, err := tx.Exec(ctx, `UPDATE meetups SET status = 'orders-locked', orders_locked_at = $2, updated_at = $2 WHERE id = $1 AND status = 'scheduled'`, id, now); err != nil {
				return err
			}
			if h.afterLock != nil {
				return h.afterLock(ctx, tx, id, now)
			}
		case "orders-locked":
			// An admin may have set the status by hand; keep the promise that a locked meetup has a lock moment.
			if !locked {
				_, err := tx.Exec(ctx, `UPDATE meetups SET orders_locked_at = $2 WHERE id = $1`, id, now)
				return err
			}
		}
		return nil
	})
}

// lock is POST /v1/meetups/{id}/lock-orders. It answers the meetup as the
// organizer's own reads show it.
func (h *handler) lock(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	w.Header().Add("Vary", "Cookie")
	c, err := h.organizerOrAdmin(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	if err := noFields(w, r); err != nil {
		fail(w, r, err)
		return
	}
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), txTimeout)
	defer cancel()
	if err := h.lockOrders(ctx, c, id); err != nil {
		fail(w, r, err)
		return
	}
	rec, err := h.store.Meetup(ctx, c.dataCaller(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, rec)
}
