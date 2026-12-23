package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

const (
	// CookieName is the organizer session's cookie; the admin's has another
	// name, so one never reaches the other's routes.
	CookieName = "chot_session"

	sessionTTL = 30 * 24 * time.Hour
	// bumpAfter is how stale last_used_at gets before a request writes it
	// again: at most one write a minute per session.
	bumpAfter = time.Minute
	tokenLen  = 32
	dbTimeout = 5 * time.Second
)

// Identity is who a valid organizer session belongs to.
type Identity struct {
	ID    string
	Email string
	Name  string
	Role  string
}

// Sessions reads organizer sessions. Other modules ask it who is calling and
// never read the cookie themselves.
type Sessions struct{ Pool *pgxpool.Pool }

// Account is the id of the organizer whose valid session r carries. It slides
// the session in the database but, having no response to write to, not the
// cookie.
func (s Sessions) Account(r *http.Request) (accountID string, ok bool, err error) {
	id, ok, err := s.resolve(r.Context(), nil, r)
	return id.ID, ok, err
}

// resolve finds the organizer behind r's session cookie. With a response it
// also keeps the browser's cookie in step: re-sent when the session slides,
// expired when the session is gone.
func (s Sessions) resolve(ctx context.Context, w http.ResponseWriter, r *http.Request) (Identity, bool, error) {
	cookie, err := r.Cookie(CookieName)
	if err != nil {
		return Identity{}, false, nil
	}
	token := cookie.Value
	if !validToken(token) {
		clearCookie(w, r)
		return Identity{}, false, nil
	}
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	now := bizclock.Now()
	var (
		id       Identity
		sid      string
		lastUsed time.Time
	)
	err = s.Pool.QueryRow(ctx, `
		SELECT s.id, a.id, a.email, a.name, a.role, s.last_used_at
		FROM sessions s
		JOIN accounts a ON a.id = s.account_id AND a.role = s.kind
		WHERE s.token_hash = $1 AND s.kind = 'organizer' AND s.last_used_at > $2`,
		hashToken(token), now.Add(-sessionTTL)).Scan(&sid, &id.ID, &id.Email, &id.Name, &id.Role, &lastUsed)
	if errors.Is(err, pgx.ErrNoRows) {
		clearCookie(w, r)
		return Identity{}, false, nil
	}
	if err != nil {
		return Identity{}, false, err
	}
	if now.Sub(lastUsed) > bumpAfter {
		if _, err := s.Pool.Exec(ctx,
			`UPDATE sessions SET last_used_at = $2 WHERE id = $1 AND last_used_at < $3`,
			sid, now, now.Add(-bumpAfter)); err != nil {
			return Identity{}, false, err
		}
		setCookie(w, r, token)
	}
	return id, true, nil
}

// newToken is a fresh cookie value and the hash that is stored in its place.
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

// requestToken is the session cookie's value when it has the right shape.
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

// newSession stores a session for accountID and answers the cookie value.
func newSession(ctx context.Context, tx pgx.Tx, accountID string, now time.Time) (string, error) {
	token, hash, err := newToken()
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO sessions (account_id, kind, token_hash, last_used_at, created_at)
		VALUES ($1, 'organizer', $2, $3, $3)`, accountID, hash, now)
	return token, err
}

// revoke ends the session of a cookie that came with a request, so a browser
// keeps one live session and signing in never reuses an old one.
func revoke(ctx context.Context, tx pgx.Tx, token string) error {
	if token == "" {
		return nil
	}
	_, err := tx.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1 AND kind = 'organizer'`, hashToken(token))
	return err
}

// StartPurge deletes sessions idle past their 30 days every hour until ctx
// ends. Expiry is judged on read; this only reclaims space.
func StartPurge(ctx context.Context, pool *pgxpool.Pool) {
	go func() {
		tick := time.NewTicker(time.Hour)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				if _, err := pool.Exec(ctx,
					`DELETE FROM sessions WHERE kind = 'organizer' AND last_used_at < $1`,
					bizclock.Now().Add(-sessionTTL)); err != nil && ctx.Err() == nil {
					slog.Error("session purge failed", "err", err)
				}
			}
		}
	}()
}
