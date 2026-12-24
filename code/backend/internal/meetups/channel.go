package meetups

import (
	"context"
	"net/http"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

// channelInput is the whole body; a field it does not name is a 400.
type channelInput struct {
	ReminderChannel *string `json:"reminder_channel"`
}

// setChannel is PUT /v1/meetups/{id}/reminder-channel: how reminders will go
// out. Nothing is sent and no address is kept (AFTER LAUNCH). Setting the value
// it already has is a success.
func (h *handler) setChannel(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	o, ok := h.organizerOrAdmin(w, r)
	if !ok {
		return
	}
	var in channelInput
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
	// Exactly email or zalo: no trimming, no case folding.
	var channel string
	if in.ReminderChannel != nil {
		channel = *in.ReminderChannel
	}
	switch channel {
	case "email", "zalo":
	case "":
		apikit.Write(w, r, apikit.Invalid(detail("reminder_channel", "REQUIRED", "Choose email or Zalo.")))
		return
	default:
		apikit.Write(w, r, apikit.Invalid(detail("reminder_channel", "NOT_ALLOWED", "Choose email or Zalo.")))
		return
	}
	if _, err := h.pool.Exec(ctx, `
		UPDATE meetups SET reminder_channel = $2, updated_at = $3
		WHERE id = $1 AND ($4::text IS NULL OR account_id = $4::text::uuid)`,
		id, channel, bizclock.Now(), o.accountFilter()); err != nil {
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
