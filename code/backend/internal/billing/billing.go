// Package billing is the money of a meetup: the bill and how it is shared, who
// has paid, each guest's own share, and the VietQR transfer code for it. The
// arithmetic is in rules.go and touches nothing else; the routes are the
// organizer's page (GET/PUT split, PUT payments) and the guest's (GET shares).
package billing

import (
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/meetups"
)

const (
	txTimeout = 5 * time.Second
	maxBody   = 64 << 10
	maxName   = 60
	maxCustom = 60
)

// Deps is what the billing routes need. Admin may be nil.
type Deps struct {
	Pool     *pgxpool.Pool
	Sessions meetups.Sessions
	Admin    meetups.Admin
}

type handler struct {
	pool     *pgxpool.Pool
	sessions meetups.Sessions
	admin    meetups.Admin
}

// Register mounts the four routes (no /api: the edge strips it).
func Register(mux *http.ServeMux, d Deps) {
	h := &handler{pool: d.Pool, sessions: d.Sessions, admin: d.Admin}
	mux.HandleFunc("GET /v1/meetups/{id}/split", h.getSplit)
	mux.HandleFunc("PUT /v1/meetups/{id}/split", h.putSplit)
	mux.HandleFunc("PUT /v1/meetups/{id}/payments/{name}", h.putPaid)
	mux.HandleFunc("GET /v1/meetups/{id}/shares/{name}", h.getShare)
}

// headers marks an answer that holds money and a QR payload as private to the
// caller's credentials.
func headers(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Vary", "Cookie, X-Edit-Token")
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	if e := apikit.Classify(err); e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "request_id", w.Header().Get(apikit.RequestIDHeader), "method", r.Method, "path", r.URL.Path, "err", err)
	}
	apikit.Fail(w, r, err)
}

func detail(field, code, msg string) apikit.Detail {
	return apikit.Detail{Field: field, Code: code, Message: msg}
}

func notLockedYet() error {
	msg := "The time and venue are not locked yet."
	return apikit.E(http.StatusConflict, apikit.CodeConflict, msg, apikit.Detail{Code: "NOT_LOCKED_YET", Message: msg})
}

func lowerTrim(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// organizer judges the credential of an organizer route: an admin or an
// organizer session passes (ownership is the next step); a guest's token alone
// is 403 and nothing at all is 401.
func (h *handler) organizer(w http.ResponseWriter, r *http.Request) (meetups.Who, bool) {
	who, err := meetups.Identify(r, h.admin, h.sessions)
	if err != nil {
		fail(w, r, err)
		return who, false
	}
	switch {
	case who.IsAdmin(), who.Account() != "":
		return who, true
	case who.TokenHash() != nil:
		apikit.Write(w, r, apikit.E(http.StatusForbidden, apikit.CodePermissionDenied(), "Only the organizer can do this."))
	default:
		apikit.Write(w, r, apikit.Unauthenticated())
	}
	return who, false
}

// mine is true when who may touch the meetup: the admin, or the organizer whose
// account made it. Anyone else is told it does not exist.
func mine(who meetups.Who, s *snapshot) bool {
	return s != nil && (who.IsAdmin() || (who.Account() != "" && who.Account() == s.m.Account))
}

func noQuery(r *http.Request) error {
	q := r.URL.Query()
	if len(q) == 0 {
		return nil
	}
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	bad := make([]apikit.Detail, 0, len(keys))
	for _, k := range keys {
		bad = append(bad, detail(k, "UNKNOWN_PARAMETER", "This route takes no such parameter."))
	}
	return apikit.Invalid(bad...)
}

// readJSON reads the one JSON object of a write; a field the contract does not
// define is a 400.
func readJSON(w http.ResponseWriter, r *http.Request, v any) error {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "Send the body as application/json.")
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if e := apikit.Decode(w, r, v); e != nil {
		return e
	}
	return nil
}

func inTx(ctx contextT, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

var errGone = errors.New("meetup vanished")
