// Package meetups is the organizer's side of a meetup: opening one with its
// proposed times and candidate venues, and listing their own with the numbers
// a card needs. The generic read and the admin's writes stay in package data.
package meetups

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/data"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/ratelimit"
)

// addsPerHour is the allowance of public adds from one address.
const addsPerHour = 20

// Sessions says which organizer account a request is signed in as.
type Sessions interface {
	Account(r *http.Request) (accountID string, ok bool, err error)
}

// Admin says whether a request carries the admin session.
type Admin interface {
	IsAdmin(r *http.Request) (bool, error)
}

// Deps is what Register needs. NewCode defaults to data.NewCode; a test puts
// its own there to force a collision. Adds is the one allowance of public adds
// per address that data shares (nil makes a private one); Admin may be nil.
type Deps struct {
	Pool     *pgxpool.Pool
	Sessions Sessions
	Admin    Admin
	Adds     *ratelimit.Limiter
	NewCode  func(title string) string
}

type handler struct {
	pool     *pgxpool.Pool
	sessions Sessions
	admin    Admin
	adds     *ratelimit.Limiter
	store    *data.Store
	newCode  func(title string) string
}

func newHandler(d Deps) *handler {
	h := &handler{pool: d.Pool, sessions: d.Sessions, admin: d.Admin, adds: d.Adds, store: data.NewStore(d.Pool), newCode: d.NewCode}
	if h.newCode == nil {
		h.newCode = data.NewCode
	}
	if h.adds == nil {
		h.adds = ratelimit.New(addsPerHour, time.Hour)
	}
	return h
}

// Register mounts the organizer's routes and the guest's (no /api: the edge
// strips it). Each literal path is more specific than data's generic
// /v1/{collection} routes, so ServeMux picks it.
func Register(mux *http.ServeMux, d Deps) {
	h := newHandler(d)
	mux.HandleFunc("POST /v1/my-meetups", h.create)
	mux.HandleFunc("GET /v1/my-meetups", h.list)
	mux.HandleFunc("GET /v1/my-meetups/{id}", h.one)
	mux.HandleFunc("POST /v1/meetups/{id}/lock", h.lock)
	mux.HandleFunc("PUT /v1/meetups/{id}/reminder-channel", h.setChannel)
	mux.HandleFunc("PUT /v1/meetups/{id}/answers/{name}", h.changeAnswer)
	mux.HandleFunc("PUT /v1/meetups/{id}/rsvps/{name}", h.rsvp)
	mux.HandleFunc("GET /v1/meetups/{id}/name-checks", h.nameCheck)
}

// AddResponse is a visitor's POST /v1/responses, handed to data.Deps.GuestAdd:
// data has read the body, this answers it.
func AddResponse(d Deps) func(http.ResponseWriter, *http.Request, map[string]any) {
	return newHandler(d).addResponse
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
