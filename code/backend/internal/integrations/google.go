package integrations

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

const maxAnswer = 1 << 20

// stepError is a Google failure told by its step and Google's own reason word, never by its body: the log may
// hold it, and nothing in it is the code, a token, an address or a secret.
type stepError struct {
	step   string
	status int
	reason string
}

func (e *stepError) Error() string {
	return fmt.Sprintf("google %s: status %d (%s)", e.step, e.status, e.reason)
}

type eventTime struct {
	DateTime string `json:"dateTime"`
	TimeZone string `json:"timeZone"`
}

type attendee struct {
	Email string `json:"email"`
}

type event struct {
	ID          string     `json:"id"`
	Summary     string     `json:"summary"`
	Description string     `json:"description"`
	Location    string     `json:"location,omitempty"`
	Start       eventTime  `json:"start"`
	End         eventTime  `json:"end"`
	Attendees   []attendee `json:"attendees,omitempty"`
	Reminders   struct {
		UseDefault bool `json:"useDefault"`
	} `json:"reminders"`
}

// eventID is the id the event is inserted with, derived from the meetup: a retry after a crash between
// Google's answer and our store gets 409 and reads the event back instead of making a second one. Lowercase hex
// is inside the base32hex alphabet Google asks for.
func eventID(meetup string) string {
	sum := sha256.Sum256([]byte("chot:" + meetup))
	return "chot" + hex.EncodeToString(sum[:])
}

// do sends req and reads at most 1 MiB of the answer.
func (h *handler) do(req *http.Request, step string) (int, []byte, *stepError) {
	res, err := h.client.Do(req)
	if err != nil {
		reason := "network"
		if errors.Is(err, context.DeadlineExceeded) {
			reason = "timeout"
		} else if errors.Is(err, context.Canceled) {
			reason = "canceled"
		}
		slog.Warn("debug transport", "err", err)
		return 0, nil, &stepError{step: step, reason: reason}
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxAnswer))
	if err != nil {
		reason := "network"
		if errors.Is(err, context.DeadlineExceeded) {
			reason = "timeout"
		}
		return res.StatusCode, nil, &stepError{step: step, status: res.StatusCode, reason: reason}
	}
	return res.StatusCode, body, nil
}

// googleReason is the one word Google's error answer gives: "invalid_grant", "accessNotConfigured".
func googleReason(body []byte) string {
	var e struct {
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(body, &e) != nil || len(e.Error) == 0 {
		return "unknown"
	}
	var word string
	if json.Unmarshal(e.Error, &word) == nil {
		return cleanWord(word)
	}
	var obj struct {
		Status string `json:"status"`
		Errors []struct {
			Reason string `json:"reason"`
		} `json:"errors"`
	}
	if json.Unmarshal(e.Error, &obj) != nil {
		return "unknown"
	}
	if len(obj.Errors) > 0 && obj.Errors[0].Reason != "" {
		return cleanWord(obj.Errors[0].Reason)
	}
	return cleanWord(obj.Status)
}

func cleanWord(s string) string {
	var b strings.Builder
	for _, c := range s {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' {
			b.WriteRune(c)
		}
		if b.Len() >= 64 {
			break
		}
	}
	if b.Len() == 0 {
		return "unknown"
	}
	return b.String()
}

// exchange trades the authorization code for an access token, which the caller uses once and drops.
func (h *handler) exchange(ctx context.Context, code, redirect string) (string, *stepError) {
	form := url.Values{
		"code":          {code},
		"client_id":     {h.cfg.ClientID},
		"client_secret": {h.cfg.ClientSecret},
		"redirect_uri":  {redirect},
		"grant_type":    {"authorization_code"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", &stepError{step: "token", reason: "request"}
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	status, body, serr := h.do(req, "token")
	if serr != nil {
		return "", serr
	}
	if status < 200 || status > 299 {
		return "", &stepError{step: "token", status: status, reason: googleReason(body)}
	}
	var t struct {
		AccessToken string `json:"access_token"`
	}
	if json.Unmarshal(body, &t) != nil || t.AccessToken == "" {
		return "", &stepError{step: "token", status: status, reason: "no_token"}
	}
	return t.AccessToken, nil
}

// insert makes the event on the token's primary calendar, asking Google to email every attendee, and answers
// the event's link. A 409 means an earlier attempt already made it: the event is read back.
func (h *handler) insert(ctx context.Context, token string, ev event) (string, *stepError) {
	payload, err := json.Marshal(ev)
	if err != nil {
		return "", &stepError{step: "insert", reason: "encode"}
	}
	endpoint := h.cfg.APIURL + "/calendars/primary/events?sendUpdates=all"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", &stepError{step: "insert", reason: "request"}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	status, body, serr := h.do(req, "insert")
	if serr != nil {
		return "", serr
	}
	if status == http.StatusConflict {
		return h.readBack(ctx, token, ev.ID)
	}
	if status < 200 || status > 299 {
		return "", &stepError{step: "insert", status: status, reason: googleReason(body)}
	}
	return h.link(body, "insert", status)
}

// readBack reads the event an earlier attempt made. One the organizer has since deleted counts as a failure.
func (h *handler) readBack(ctx context.Context, token, id string) (string, *stepError) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.cfg.APIURL+"/calendars/primary/events/"+url.PathEscape(id), nil)
	if err != nil {
		return "", &stepError{step: "read-back", reason: "request"}
	}
	req.Header.Set("Authorization", "Bearer "+token)
	status, body, serr := h.do(req, "read-back")
	if serr != nil {
		return "", serr
	}
	if status < 200 || status > 299 {
		return "", &stepError{step: "read-back", status: status, reason: googleReason(body)}
	}
	return h.link(body, "read-back", status)
}

// link reads the event's htmlLink from Google's answer. It must be an https address (http only when Google's
// addresses are overridden for a test), because the page puts it in an href.
func (h *handler) link(body []byte, step string, status int) (string, *stepError) {
	var e struct {
		Status   string `json:"status"`
		HTMLLink string `json:"htmlLink"`
	}
	if json.Unmarshal(body, &e) != nil {
		return "", &stepError{step: step, status: status, reason: "unreadable"}
	}
	if e.Status == "cancelled" {
		return "", &stepError{step: step, status: status, reason: "cancelled"}
	}
	u, err := url.Parse(e.HTMLLink)
	if err != nil || u.Host == "" || len(e.HTMLLink) > 2048 ||
		(u.Scheme != "https" && !(u.Scheme == "http" && h.cfg.allowHTTPLink())) {
		return "", &stepError{step: step, status: status, reason: "bad_link"}
	}
	return e.HTMLLink, nil
}
