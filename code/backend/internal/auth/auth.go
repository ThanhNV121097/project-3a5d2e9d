// Package auth is the organizer's account: sign-up, sign-in, the session that
// survives a reload, sign-out, and the bank and reminder details of the
// Account page. It is the only writer of accounts and of organizer sessions.
package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/password"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/ratelimit"
)

// Deps is what the routes need. Failures is shared with the admin sign-in, so
// one email has one allowance whichever door it knocks on.
type Deps struct {
	Pool     *pgxpool.Pool
	SignUps  *ratelimit.Limiter
	Failures *ratelimit.Failures
}

type handler struct {
	Deps
	sessions Sessions
}

// dummyHash is a bcrypt hash of the same cost as a real one. Sign-in checks the
// typed password against it when the email is unknown or is an admin's, so the
// answer takes as long as for a wrong password and says nothing about which
// emails exist.
var dummyHash = sync.OnceValue(func() string {
	h, err := password.Hash("not-anybody's-password")
	if err != nil {
		slog.Error("dummy hash", "err", err)
	}
	return h
})

// Register mounts the account routes. Paths are the backend's own: the edge
// strips /api before they get here.
func Register(mux *http.ServeMux, d Deps) {
	dummyHash()
	h := &handler{Deps: d, sessions: Sessions{Pool: d.Pool}}
	mux.HandleFunc("POST /v1/accounts", h.signUp)
	mux.HandleFunc("POST /v1/sessions", h.signIn)
	mux.HandleFunc("GET /v1/sessions/current", h.current)
	mux.HandleFunc("DELETE /v1/sessions/current", h.signOut)
	mux.HandleFunc("GET /v1/accounts/me", h.getMe)
	mux.HandleFunc("PATCH /v1/accounts/me", h.patchMe)
	mux.HandleFunc("GET /v1/banks", listBanks)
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

func emailTaken() *apikit.Error {
	return apikit.E(http.StatusConflict, apikit.CodeConflict, "An account with this email already exists.",
		apikit.Detail{Field: "email", Code: "EMAIL_TAKEN"})
}

func invalidCredentials() *apikit.Error {
	return apikit.E(http.StatusUnauthorized, apikit.CodeUnauth, "Email or password is not right.",
		apikit.Detail{Code: "INVALID_CREDENTIALS"})
}

func (h *handler) signUp(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var in signUpInput
	if e := readJSON(w, r, &in); e != nil {
		apikit.Write(w, r, e)
		return
	}
	in, problems := in.clean()
	if len(problems) > 0 {
		apikit.Write(w, r, apikit.Invalid(problems...))
		return
	}
	// The allowance is spent only by a request that is worth a hash: a typo is
	// not a sign-up. It is asked before bcrypt, so a flood cannot spend the CPU.
	if ok, wait := h.SignUps.Allow(ratelimit.ClientIP(r)); !ok {
		tooMany(w, r, wait)
		return
	}
	hash, err := password.Hash(in.Password)
	if err != nil {
		fail(w, r, err)
		return
	}
	view, token, err := h.createAccount(r.Context(), requestToken(r), in, hash)
	if err != nil {
		fail(w, r, err)
		return
	}
	event(r, "sign_up")
	setCookie(w, r, token)
	apikit.JSON(w, http.StatusCreated, accountBody{Account: &view})
}

func (h *handler) createAccount(ctx context.Context, oldToken string, in signUpInput, hash string) (accountView, string, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		return accountView{}, "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	now := bizclock.Now()
	if err := revoke(ctx, tx, oldToken); err != nil {
		return accountView{}, "", err
	}
	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO accounts (email, name, password_hash, role, created_at, updated_at)
		VALUES ($1, $2, $3, 'organizer', $4, $4) RETURNING id`,
		in.Email, in.Name, hash, now).Scan(&id)
	if err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "uq_accounts_email" {
			return accountView{}, "", emailTaken()
		}
		return accountView{}, "", err
	}
	token, err := newSession(ctx, tx, id, now)
	if err != nil {
		return accountView{}, "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return accountView{}, "", err
	}
	return accountView{Email: in.Email, Name: in.Name, Role: "organizer"}, token, nil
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
		problems = append(problems, detail("email", "REQUIRED"))
	}
	if in.Password == "" {
		problems = append(problems, detail("password", "REQUIRED"))
	}
	if len(problems) > 0 {
		apikit.Write(w, r, apikit.Invalid(problems...))
		return
	}
	// A malformed or over-long address cannot be an account's, and is not
	// counted: no counter key is made for what anybody can type.
	if emailProblem(email) != "" {
		_ = password.Check(dummyHash(), in.Password)
		apikit.Write(w, r, invalidCredentials())
		return
	}
	// Counted before the password is looked at, so ten guesses sent at once
	// cannot all slip under the limit, and a blocked email is refused even with
	// the right password.
	if ok, wait := h.Failures.Begin(email); !ok {
		event(r, "sign_in_blocked")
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
	matched := password.Check(hash, in.Password)
	if !found || !matched {
		event(r, "sign_in_refused")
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
	event(r, "sign_in", "account_id", acc.id)
	setCookie(w, r, token)
	apikit.JSON(w, http.StatusOK, accountBody{Account: &accountView{Email: acc.email, Name: acc.name, Role: "organizer"}})
}

type storedAccount struct{ id, email, name, hash string }

// accountByEmail finds an organizer. An admin's row is reported as absent: the
// admin signs in elsewhere, and here is refused like any stranger.
func (h *handler) accountByEmail(ctx context.Context, email string) (storedAccount, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	var a storedAccount
	err := h.Pool.QueryRow(ctx,
		`SELECT id, email, name, password_hash FROM accounts WHERE email = $1 AND role = 'organizer'`,
		email).Scan(&a.id, &a.email, &a.name, &a.hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedAccount{}, false, nil
	}
	return a, err == nil, err
}

func (h *handler) startSession(ctx context.Context, oldToken, accountID string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := revoke(ctx, tx, oldToken); err != nil {
		return "", err
	}
	token, err := newSession(ctx, tx, accountID, bizclock.Now())
	if err != nil {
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
	apikit.JSON(w, http.StatusOK, accountBody{Account: &accountView{Email: id.Email, Name: id.Name, Role: id.Role}})
}

func (h *handler) signOut(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	if token := requestToken(r); token != "" {
		ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
		defer cancel()
		if _, err := h.Pool.Exec(ctx,
			`DELETE FROM sessions WHERE token_hash = $1 AND kind = 'organizer'`, hashToken(token)); err != nil {
			fail(w, r, err)
			return
		}
		event(r, "sign_out")
	}
	clearCookie(w, r)
	w.WriteHeader(http.StatusNoContent)
}
