package admin

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

const (
	// CookieName is the admin session's cookie. The organizer's has another
	// name, so neither ever reaches the other's routes.
	CookieName = "chot_admin_session"

	sessionTTL = 30 * 24 * time.Hour
	// bumpAfter is how stale last_used_at gets before a request writes it
	// again: at most one write a minute per session.
	bumpAfter = time.Minute
	tokenLen  = 32
	dbTimeout = 5 * time.Second
)

// OrganizerLookup says whether a request carries an organizer's session; the
// guard needs it only to tell 403 from 401.
type OrganizerLookup interface {
	Account(r *http.Request) (accountID string, ok bool, err error)
}

type identity struct{ Email, Name string }

// Sessions reads admin sessions.
type Sessions struct{ Pool *pgxpool.Pool }

// IsAdmin is the admin half of data.Credentials: whether r carries a live
// admin session. It slides the session in the database but, having no
// response to write to, not the cookie.
func (s Sessions) IsAdmin(r *http.Request) (bool, error) {
	_, ok, err := s.resolve(r.Context(), nil, r)
	return ok, err
}

// resolve finds the admin behind r's cookie. With a response it also keeps the
// browser's cookie in step: re-sent when the session slides, expired when the
// session is gone.
func (s Sessions) resolve(ctx context.Context, w http.ResponseWriter, r *http.Request) (identity, bool, error) {
	cookie, err := r.Cookie(CookieName)
	if err != nil {
		return identity{}, false, nil
	}
	token := cookie.Value
	if !validToken(token) {
		clearCookie(w, r)
		return identity{}, false, nil
	}
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	now := bizclock.Now()
	var (
		id       identity
		sid      string
		lastUsed time.Time
	)
	err = s.Pool.QueryRow(ctx, `
		SELECT s.id, a.email, a.name, s.last_used_at
		FROM sessions s
		JOIN accounts a ON a.id = s.account_id AND a.role = s.kind
		WHERE s.token_hash = $1 AND s.kind = 'admin' AND s.last_used_at > $2`,
		hashToken(token), now.Add(-sessionTTL)).Scan(&sid, &id.Email, &id.Name, &lastUsed)
	if errors.Is(err, pgx.ErrNoRows) {
		clearCookie(w, r)
		return identity{}, false, nil
	}
	if err != nil {
		return identity{}, false, err
	}
	if now.Sub(lastUsed) > bumpAfter {
		if _, err := s.Pool.Exec(ctx,
			`UPDATE sessions SET last_used_at = $2 WHERE id = $1 AND last_used_at < $3`,
			sid, now, now.Add(-bumpAfter)); err != nil {
			return identity{}, false, err
		}
		setCookie(w, r, token)
	}
	return id, true, nil
}

// Guard answers the admin routes: an admin passes, an organizer is refused
// with 403, anybody else with 401.
type Guard struct {
	Sessions  Sessions
	Organizer OrganizerLookup
}

// Require reports whether r is an admin's. When it is not the answer (401 or
// 403) is already written. A request that carries both cookies is judged as
// admin.
func (g Guard) Require(w http.ResponseWriter, r *http.Request) bool {
	_, ok, err := g.Sessions.resolve(r.Context(), w, r)
	if err != nil {
		fail(w, r, err)
		return false
	}
	if ok {
		return true
	}
	if g.Organizer != nil {
		_, organizer, err := g.Organizer.Account(r)
		if err != nil {
			fail(w, r, err)
			return false
		}
		if organizer {
			event(r, "admin_overview_refused", "status", http.StatusForbidden)
			apikit.Write(w, r, apikit.E(http.StatusForbidden, apikit.CodeDenied, "Only the people who run Chốt can do this."))
			return false
		}
	}
	event(r, "admin_overview_refused", "status", http.StatusUnauthorized)
	apikit.Write(w, r, apikit.Unauthenticated())
	return false
}

func newToken() (string, []byte, error) {
	var raw [tokenLen]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw[:])
	return token, hashToken(token), nil
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// validToken says whether a cookie value has the shape newToken makes, so a
// forged one never reaches the database.
func validToken(token string) bool {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	return err == nil && len(raw) == tokenLen
}

// requestToken is the admin cookie's value when it has the right shape.
func requestToken(r *http.Request) string {
	if c, err := r.Cookie(CookieName); err == nil && validToken(c.Value) {
		return c.Value
	}
	return ""
}

func secure(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}

func setCookie(w http.ResponseWriter, r *http.Request, token string) {
	if w == nil {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: token, Path: "/", MaxAge: int(sessionTTL.Seconds()),
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: secure(r),
	})
}

func clearCookie(w http.ResponseWriter, r *http.Request) {
	if w == nil {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: secure(r),
	})
}
