package integrations

import (
	"context"
	"crypto/sha256"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

const (
	// eventLength is how long the event lasts; the story fixes it at two hours.
	eventLength = 2 * time.Hour
	zoneName    = "Asia/Ho_Chi_Minh"

	// listFailed is where the browser lands when no meetup can be named.
	listFailed = "/meetups?calendar=failed"
)

// pending is the row the start left for the callback to consume.
type pending struct {
	meetup  string
	account string
	emails  []string
	expires time.Time
}

// meetupRow is what the event is built from.
type meetupRow struct {
	code, title, description, status, account string
	venue, area                               string
	final                                     *time.Time
	eventID                                   *string
}

// callback is GET /v1/integrations/google/callback. It is a browser navigation, so every outcome is a 303 to a
// relative address and never a JSON body; the query's own values are never echoed into the address.
func (h *handler) callback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Location", h.outcome(w, r))
	w.WriteHeader(http.StatusSeeOther)
}

func back(meetup, result string) string {
	return "/meetups/" + url.PathEscape(meetup) + "?calendar=" + result
}

// outcome runs the steps of the contract in order and answers where the browser goes next. The pending row is
// consumed at the second step whatever follows, so a state works once.
func (h *handler) outcome(w http.ResponseWriter, r *http.Request) string {
	reqID := w.Header().Get(apikit.RequestIDHeader)
	q := r.URL.Query()
	state := q.Get("state")
	if len(state) != stateLen {
		return listFailed
	}
	account, ok, err := h.sessions.Account(r)
	if err != nil {
		slog.Error("google calendar callback: session read failed", "request_id", reqID, "err", err)
		return listFailed
	}
	if !ok {
		return listFailed
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout+txTimeout)
	defer cancel()
	hash := sha256.Sum256([]byte(state))
	var p pending
	err = h.pool.QueryRow(ctx, `DELETE FROM google_calendar_requests WHERE state_hash = $1
		RETURNING meetup_id, account_id::text, guest_emails, expires_at`, hash[:]).Scan(&p.meetup, &p.account, &p.emails, &p.expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return listFailed
	}
	if err != nil {
		slog.Error("google calendar callback: pending read failed", "request_id", reqID, "err", err)
		return listFailed
	}
	if bizclock.Now().After(p.expires) || p.account != account {
		return listFailed
	}
	if e := q.Get("error"); e != "" {
		if e == "access_denied" {
			return back(p.meetup, "denied")
		}
		return back(p.meetup, "failed")
	}
	code := q.Get("code")
	if code == "" {
		return back(p.meetup, "failed")
	}
	redirect, err := h.base(r)
	if err != nil {
		slog.Error("google calendar callback: no usable host", "request_id", reqID, "err", err)
		return back(p.meetup, "failed")
	}
	return back(p.meetup, h.book(ctx, reqID, p, code, redirect+callbackPath, redirect))
}

// book creates the event under the meetup's advisory lock and answers the result word for the address. Two
// callbacks for one meetup are serialised: the second finds the stored id and does not call Google.
func (h *handler) book(ctx context.Context, reqID string, p pending, code, redirect, base string) string {
	result := "failed"
	err := pgx.BeginFunc(ctx, h.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "google-calendar:"+p.meetup); err != nil {
			return err
		}
		m, err := readMeetup(ctx, tx, p.meetup)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if m.account != p.account || m.status == "polling" || m.final == nil {
			return nil
		}
		if m.eventID != nil {
			result = "created"
			return nil
		}
		gctx, cancel := context.WithTimeout(ctx, h.timeout)
		defer cancel()
		id := eventID(p.meetup)
		token, serr := h.exchange(gctx, code, redirect)
		var link string
		if serr == nil {
			link, serr = h.insert(gctx, token, buildEvent(id, m, p.emails, base))
		}
		if serr != nil {
			slog.Warn("google calendar refused", "request_id", reqID, "meetup", p.meetup,
				"step", serr.step, "status", serr.status, "reason", serr.reason)
			return nil
		}
		tag, err := tx.Exec(ctx, `UPDATE meetups SET google_event_id = $2, google_event_url = $3, google_invited = $4
			WHERE id = $1 AND google_event_id IS NULL`, p.meetup, id, link, len(p.emails))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			slog.Warn("google calendar event already stored", "request_id", reqID, "meetup", p.meetup)
		}
		result = "created"
		return nil
	})
	if err != nil {
		slog.Error("google calendar callback: store failed", "request_id", reqID, "meetup", p.meetup, "err", err)
		return "failed"
	}
	return result
}

func readMeetup(ctx context.Context, tx pgx.Tx, id string) (meetupRow, error) {
	var m meetupRow
	err := tx.QueryRow(ctx, `SELECT m.code, m.title, m.description, m.status, COALESCE(m.account_id::text, ''),
			COALESCE(v.name, ''), COALESCE(v.area, ''), m.final_slot, m.google_event_id
		FROM meetups m LEFT JOIN venues v ON v.id = m.venue_id WHERE m.id = $1`, id).
		Scan(&m.code, &m.title, &m.description, &m.status, &m.account, &m.venue, &m.area, &m.final, &m.eventID)
	return m, err
}

// buildEvent is the event as the story describes it: the meetup's title, the locked slot for two hours on the
// Vietnam clock, the venue as its location, and the invite link in the description.
func buildEvent(id string, m meetupRow, emails []string, base string) event {
	start := m.final.In(bizclock.Zone())
	ev := event{
		ID:          id,
		Summary:     m.title,
		Description: base + "/join/" + m.code,
		Start:       eventTime{DateTime: start.Format(time.RFC3339), TimeZone: zoneName},
		End:         eventTime{DateTime: start.Add(eventLength).Format(time.RFC3339), TimeZone: zoneName},
	}
	if m.description != "" {
		ev.Description = m.description + "\n\n" + ev.Description
	}
	switch {
	case m.venue != "" && m.area != "":
		ev.Location = m.venue + ", " + m.area
	default:
		ev.Location = m.venue
	}
	for _, e := range emails {
		ev.Attendees = append(ev.Attendees, attendee{Email: e})
	}
	ev.Reminders.UseDefault = true
	return ev
}
