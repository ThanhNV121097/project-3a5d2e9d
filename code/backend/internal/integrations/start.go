package integrations

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/ratelimit"
)

const (
	maxBody  = 64 << 10
	stateLen = 43 // 32 random bytes, base64url without padding
)

type startBody struct {
	Emails []string `json:"emails"`
}

func malformed(msg string) *apikit.Error {
	return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, msg)
}

func conflict(detail, msg string) *apikit.Error {
	return apikit.E(http.StatusConflict, apikit.CodeConflict, msg, apikit.Detail{Code: detail, Message: msg})
}

// readStart reads the optional body: empty or {} mean no guests. A field the contract does not define, a
// wrong type and a body over 64 KiB are 400.
func readStart(w http.ResponseWriter, r *http.Request) ([]string, error) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return nil, malformed("The request body is too large.")
		}
		return nil, malformed("The request body could not be read.")
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, nil
	}
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return nil, malformed("Send the body as application/json.")
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	var b startBody
	if e := apikit.Decode(w, r, &b); e != nil {
		return nil, e
	}
	return b.Emails, nil
}

// start is POST /v1/meetups/{id}/calendar-event: it keeps the guest emails for ten minutes and answers Google's
// consent address. It creates no event; only the callback does.
func (h *handler) start(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	account, ok := h.organizer(w, r)
	if !ok {
		return
	}
	if err := noQuery(r); err != nil {
		fail(w, r, err)
		return
	}
	if !h.cfg.Available() {
		apikit.Write(w, r, apikit.E(http.StatusServiceUnavailable, apikit.CodeNotConfigured,
			"The site owner has not connected Google Calendar."))
		return
	}
	raw, err := readStart(w, r)
	if err != nil {
		fail(w, r, err)
		return
	}
	emails, err := cleanEmails(raw)
	if err != nil {
		fail(w, r, err)
		return
	}
	redirect, err := h.base(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	redirect += callbackPath

	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), txTimeout)
	defer cancel()
	var status string
	var created bool
	err = h.pool.QueryRow(ctx, `SELECT status, google_event_id IS NOT NULL FROM meetups WHERE id = $1 AND account_id = $2::uuid`,
		id, account).Scan(&status, &created)
	if errors.Is(err, pgx.ErrNoRows) {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	if status == "polling" {
		fail(w, r, conflict("NOT_LOCKED_YET", "Lock the time and venue first, then create the event."))
		return
	}
	if created {
		fail(w, r, conflict("ALREADY_CREATED", "The event was already created."))
		return
	}
	// Only a request that reaches the work spends the allowance, so a refused one does not burn it.
	if allowed, wait := h.starts.Allow(account); !allowed {
		ratelimit.Refuse(w, wait)
		return
	}
	state, err := h.keep(ctx, id, account, emails)
	if err != nil {
		fail(w, r, err)
		return
	}
	q := url.Values{
		"client_id":     {h.cfg.ClientID},
		"redirect_uri":  {redirect},
		"response_type": {"code"},
		"scope":         {scope},
		"access_type":   {"online"},
		"state":         {state},
	}
	apikit.JSON(w, http.StatusOK, map[string]string{"url": h.cfg.AuthURL + "?" + q.Encode()})
}

// keep stores the pending step, only as the hash of a fresh random state, replacing an earlier one of the same
// meetup, and answers the state. Expired rows of any meetup are swept first.
func (h *handler) keep(ctx context.Context, meetup, account string, emails []string) (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	state := base64.RawURLEncoding.EncodeToString(b[:])
	hash := sha256.Sum256([]byte(state))
	now := bizclock.Now()
	err := pgx.BeginFunc(ctx, h.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM google_calendar_requests WHERE expires_at < $1`, now); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO google_calendar_requests (state_hash, meetup_id, account_id, guest_emails, expires_at, created_at)
			VALUES ($1, $2, $3::uuid, $4, $5, $6)
			ON CONFLICT (meetup_id) DO UPDATE SET state_hash = EXCLUDED.state_hash, account_id = EXCLUDED.account_id,
				guest_emails = EXCLUDED.guest_emails, expires_at = EXCLUDED.expires_at, created_at = EXCLUDED.created_at`,
			hash[:], meetup, account, emails, now.Add(stateTTL), now)
		return err
	})
	if err != nil {
		return "", err
	}
	return state, nil
}
