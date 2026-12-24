// Package admin is the door to the management area and its overview: admin
// sign-in with a session of its own, the guard every admin route answers
// through, and the figures of the dashboard.
package admin

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"mime"
	"net/http"
	"net/mail"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/password"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/ratelimit"
)

const (
	maxEmail = 120
	// bodyCap is the largest JSON body the sign-in reads (services §2.8).
	bodyCap = 64 << 10
)

// Deps is what the routes need. Failures is the instance the organizer
// sign-in uses too, so one email has one allowance whichever door it knocks on.
type Deps struct {
	Pool      *pgxpool.Pool
	Failures  *ratelimit.Failures
	Organizer OrganizerLookup
}

type handler struct {
	Deps
	sessions Sessions
	guard    Guard
}

// dummyHash is a bcrypt hash of the same cost as a real one, checked for an
// unknown email or a non-admin row, so the answer takes as long as for a wrong
// password and says nothing about which emails exist.
var dummyHash = sync.OnceValue(func() string {
	h, err := password.Hash("not-anybody's-password")
	if err != nil {
		slog.Error("dummy hash", "err", err)
	}
	return h
})

// Register mounts the admin routes. Paths are the backend's own: the edge
// strips /api before they get here.
func Register(mux *http.ServeMux, d Deps) {
	dummyHash()
	s := Sessions{Pool: d.Pool}
	h := &handler{Deps: d, sessions: s, guard: Guard{Sessions: s, Organizer: d.Organizer}}
	mux.HandleFunc("POST /v1/admin/sessions", h.signIn)
	mux.HandleFunc("GET /v1/admin/sessions/current", h.current)
	mux.HandleFunc("DELETE /v1/admin/sessions/current", h.signOut)
	mux.HandleFunc("GET /v1/admin/overview", h.overview)
}

type accountView struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

// accountBody is {"account": {...}} or {"account": null}.
type accountBody struct {
	Account *accountView `json:"account"`
}

type signInInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func noStore(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store") }

func requestID(r *http.Request) string { return r.Header.Get(apikit.RequestIDHeader) }

// event logs what happened, never what was typed.
func event(r *http.Request, name string, attrs ...any) {
	slog.Info(name, append([]any{"request_id", requestID(r)}, attrs...)...)
}

// fail answers err as the contract says and logs the ones the client is told
// nothing about.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	var known *apikit.Error
	if !errors.As(err, &known) {
		slog.Error("admin request failed", "request_id", requestID(r), "err", err)
	}
	apikit.Fail(w, r, err)
}

func invalidCredentials() *apikit.Error {
	return apikit.E(http.StatusUnauthorized, apikit.CodeUnauth, "Email or password is not right.",
		apikit.Detail{Code: "INVALID_CREDENTIALS"})
}

func tooMany(w http.ResponseWriter, r *http.Request, wait time.Duration) {
	secs := max(1, int(math.Ceil(wait.Seconds())))
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	apikit.Write(w, r, apikit.E(http.StatusTooManyRequests, apikit.CodeRateLimited, "Too many attempts. Try again later."))
}

// normalizeEmail is the form an address is stored and compared in.
func normalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// wellFormed accepts a bare address with a dotted domain of at most 120
// characters, the rule ck_accounts_email_normal and the sign-up share.
func wellFormed(email string) bool {
	if n := utf8.RuneCountInString(email); n < 3 || n > maxEmail {
		return false
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return false
	}
	at := strings.LastIndex(email, "@")
	if at < 1 {
		return false
	}
	domain := email[at+1:]
	return strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") &&
		!strings.HasSuffix(domain, ".") && !strings.Contains(domain, "..")
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) *apikit.Error {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request must be application/json.")
	}
	r.Body = http.MaxBytesReader(w, r.Body, bodyCap)
	return apikit.Decode(w, r, v)
}

func required(field string) apikit.Detail {
	return apikit.Detail{Field: field, Code: "REQUIRED", Message: "This is required."}
}

func (h *handler) signIn(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var in signInInput
	if e := readJSON(w, r, &in); e != nil {
		apikit.Write(w, r, e)
		return
	}
	email := normalizeEmail(in.Email)
	var problems []apikit.Detail
	if email == "" {
		problems = append(problems, required("email"))
	}
	if in.Password == "" {
		problems = append(problems, required("password"))
	}
	if len(problems) > 0 {
		apikit.Write(w, r, apikit.Invalid(problems...))
		return
	}
	// A malformed address cannot be an account's and is not counted: no
	// counter key is made from what anybody can type.
	if !wellFormed(email) {
		_ = password.Check(dummyHash(), in.Password)
		apikit.Write(w, r, invalidCredentials())
		return
	}
	// Counted before the password is looked at, so ten guesses sent at once
	// cannot all slip under the limit and a blocked email is refused even with
	// the right password.
	if ok, wait := h.Failures.Begin(email); !ok {
		event(r, "admin_sign_in_blocked")
		tooMany(w, r, wait)
		return
	}
	acc, found, err := h.accountByEmail(r.Context(), email)
	if err != nil {
		h.Failures.Succeeded(email) // the server failed, not the visitor
		fail(w, r, err)
		return
	}
	hash := dummyHash()
	if found {
		hash = acc.hash
	}
	if matched := password.Check(hash, in.Password); !found || !matched {
		event(r, "admin_sign_in_refused")
		apikit.Write(w, r, invalidCredentials())
		return
	}
	token, err := h.startSession(r.Context(), requestToken(r), acc.id)
	if err != nil {
		h.Failures.Succeeded(email)
		fail(w, r, err)
		return
	}
	h.Failures.Succeeded(email)
	event(r, "admin_sign_in")
	setCookie(w, r, token)
	apikit.JSON(w, http.StatusOK, accountBody{Account: &accountView{Email: acc.email, Name: acc.name, Role: "admin"}})
}

type storedAccount struct{ id, email, name, hash string }

// accountByEmail finds an admin; any other row is reported as absent.
func (h *handler) accountByEmail(ctx context.Context, email string) (storedAccount, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	var a storedAccount
	err := h.Pool.QueryRow(ctx,
		`SELECT id, email, name, password_hash FROM accounts WHERE email = $1 AND role = 'admin'`,
		email).Scan(&a.id, &a.email, &a.name, &a.hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedAccount{}, false, nil
	}
	return a, err == nil, err
}

// startSession purges idle admin sessions, ends the session of the cookie that
// came with the request and makes a new one, all or none.
func (h *handler) startSession(ctx context.Context, oldToken, accountID string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	now := bizclock.Now()
	if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE kind = 'admin' AND last_used_at < $1`, now.Add(-sessionTTL)); err != nil {
		return "", err
	}
	if oldToken != "" {
		if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1 AND kind = 'admin'`, hashToken(oldToken)); err != nil {
			return "", err
		}
	}
	token, hash, err := newToken()
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO sessions (account_id, kind, token_hash, last_used_at, created_at)
		VALUES ($1, 'admin', $2, $3, $3)`, accountID, hash, now); err != nil {
		return "", err
	}
	return token, tx.Commit(ctx)
}

// current answers who the caller is: null, never 401, so a page can ask as it
// opens without an error in the console.
func (h *handler) current(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	id, ok, err := h.sessions.resolve(r.Context(), w, r)
	if err != nil {
		fail(w, r, err)
		return
	}
	if !ok {
		apikit.JSON(w, http.StatusOK, accountBody{})
		return
	}
	apikit.JSON(w, http.StatusOK, accountBody{Account: &accountView{Email: id.Email, Name: id.Name, Role: "admin"}})
}

func (h *handler) signOut(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	if token := requestToken(r); token != "" {
		ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
		defer cancel()
		if _, err := h.Pool.Exec(ctx,
			`DELETE FROM sessions WHERE token_hash = $1 AND kind = 'admin'`, hashToken(token)); err != nil {
			fail(w, r, err)
			return
		}
		event(r, "admin_sign_out")
	}
	clearCookie(w, r)
	w.WriteHeader(http.StatusNoContent)
}

// overview answers every figure of the dashboard. The guard answers first, so
// somebody who is not an admin never learns the parameter rules.
func (h *handler) overview(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	if !h.guard.Require(w, r) {
		return
	}
	if len(r.URL.Query()) > 0 {
		names := make([]string, 0, len(r.URL.Query()))
		for k := range r.URL.Query() {
			names = append(names, k)
		}
		sort.Strings(names)
		details := make([]apikit.Detail, len(names))
		for i, k := range names {
			details[i] = apikit.Detail{Field: k, Code: "UNKNOWN_PARAMETER", Message: "This route takes no such parameter."}
		}
		apikit.Write(w, r, apikit.Invalid(details...))
		return
	}
	figures, err := readOverview(r.Context(), h.Pool)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, figures)
}
