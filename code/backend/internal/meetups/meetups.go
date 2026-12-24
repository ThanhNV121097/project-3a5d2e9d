// Package meetups is the organizer's side of a meetup: opening one with its
// proposed times and candidate venues, and listing their own with the numbers
// a card needs. The generic read and the admin's writes stay in package data.
package meetups

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/data"
)

// Sessions says which organizer account a request is signed in as.
type Sessions interface {
	Account(r *http.Request) (accountID string, ok bool, err error)
}

// Deps is what Register needs. NewCode defaults to data.NewCode; a test puts
// its own there to force a collision.
type Deps struct {
	Pool     *pgxpool.Pool
	Sessions Sessions
	NewCode  func(title string) string
}

type handler struct {
	pool     *pgxpool.Pool
	sessions Sessions
	store    *data.Store
	newCode  func(title string) string
}

// Register mounts POST and GET /v1/my-meetups (no /api: the edge strips it).
// The literal path is more specific than data's /v1/{collection}, so ServeMux
// picks it.
func Register(mux *http.ServeMux, d Deps) {
	h := &handler{pool: d.Pool, sessions: d.Sessions, store: data.NewStore(d.Pool), newCode: d.NewCode}
	if h.newCode == nil {
		h.newCode = data.NewCode
	}
	mux.HandleFunc("POST /v1/my-meetups", h.create)
	mux.HandleFunc("GET /v1/my-meetups", h.list)
}

func noStore(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store") }

// fail answers err and logs what the answer leaves out when it is a server fault.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	if e := apikit.Classify(err); e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "request_id", w.Header().Get(apikit.RequestIDHeader), "method", r.Method, "path", r.URL.Path, "err", err)
	}
	apikit.Fail(w, r, err)
}

// account is the signed-in organizer's id, or false after answering 401 (or
// the failure of the lookup).
func (h *handler) account(w http.ResponseWriter, r *http.Request) (string, bool) {
	id, ok, err := h.sessions.Account(r)
	if err != nil {
		fail(w, r, err)
		return "", false
	}
	if !ok {
		apikit.Write(w, r, apikit.Unauthenticated())
		return "", false
	}
	return id, true
}
