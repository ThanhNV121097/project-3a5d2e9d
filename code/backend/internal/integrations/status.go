package integrations

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
)

// Status is what the block draws. EventURL is "" until the event exists, never null.
type Status struct {
	Available bool   `json:"available"`
	Created   bool   `json:"created"`
	EventURL  string `json:"event_url"`
	Invited   int    `json:"invited"`
}

// status is GET /v1/meetups/{id}/calendar-event. It reads no Google host.
func (h *handler) status(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	account, ok := h.organizer(w, r)
	if !ok {
		return
	}
	if err := noQuery(r); err != nil {
		fail(w, r, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), txTimeout)
	defer cancel()
	st := Status{Available: h.cfg.Available()}
	var url *string
	err := h.pool.QueryRow(ctx, `SELECT google_event_id IS NOT NULL, google_event_url, google_invited
		FROM meetups WHERE id = $1 AND account_id = $2::uuid`, r.PathValue("id"), account).Scan(&st.Created, &url, &st.Invited)
	if errors.Is(err, pgx.ErrNoRows) {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	if st.Created && url != nil {
		st.EventURL = *url
	}
	apikit.JSON(w, http.StatusOK, st)
}
