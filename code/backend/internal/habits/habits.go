// Package habits answers one question for a signed-in organizer: what their own
// meetup history says (the hours they are free, the drinks they order, the
// venues they go to, who owes whom). It is read-only and takes no id from the
// request: the person is the account behind the session.
package habits

import (
	"context"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/meetups"
)

const (
	txTimeout = 5 * time.Second
	maxPerson = 60
)

// Deps is what the route needs.
type Deps struct {
	Pool     *pgxpool.Pool
	Sessions meetups.Sessions
}

type handler struct {
	pool     *pgxpool.Pool
	sessions meetups.Sessions
}

// Register mounts GET /v1/habits and GET /v1/habits/suggestion (no /api: the
// edge strips it). The literal paths are more specific than data's
// GET /v1/{collection} and /v1/{collection}/{id}, so ServeMux picks them.
func Register(mux *http.ServeMux, d Deps) {
	h := &handler{pool: d.Pool, sessions: d.Sessions}
	mux.HandleFunc("GET /v1/habits", h.get)
	mux.HandleFunc("GET /v1/habits/suggestion", h.suggestion)
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	if e := apikit.Classify(err); e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "request_id", w.Header().Get(apikit.RequestIDHeader), "path", r.URL.Path, "err", err)
	}
	apikit.Fail(w, r, err)
}

func denied() *apikit.Error {
	return apikit.E(http.StatusForbidden, apikit.CodeDenied, "You can only see your own habits.")
}

// query reads the one parameter there is. person comes back nil when absent.
// Every problem of the query is answered together.
func query(r *http.Request) (*string, error) {
	q := r.URL.Query()
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var bad []apikit.Detail
	var person *string
	for _, k := range keys {
		switch vals := q[k]; {
		case k != "person":
			bad = append(bad, apikit.Detail{Field: k, Code: "UNKNOWN_PARAMETER", Message: "This route takes no such parameter."})
		case len(vals) > 1:
			bad = append(bad, apikit.Detail{Field: k, Code: "INVALID_FORMAT", Message: "Give person once."})
		default:
			p := strings.TrimSpace(vals[0])
			if utf8.RuneCountInString(p) > maxPerson {
				bad = append(bad, apikit.Detail{Field: k, Code: "TOO_LONG", Message: "At most 60 characters."})
			}
			person = &p
		}
	}
	if len(bad) > 0 {
		return nil, apikit.Invalid(bad...)
	}
	return person, nil
}

// caller is the step both routes begin with: the credential first, then the
// query, so a stranger learns nothing about which names have a history. ok is
// false when the answer has already been written.
func (h *handler) caller(w http.ResponseWriter, r *http.Request) (account string, person *string, ok bool) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Vary", "Cookie")
	// Only the organizer's session opens these routes: the admin cookie is not
	// asked about, and a guest's token alone is the wrong kind of credential.
	who, err := meetups.Identify(r, nil, h.sessions)
	if err != nil {
		fail(w, r, err)
		return "", nil, false
	}
	if who.Account() == "" {
		if who.TokenHash() != nil {
			apikit.Write(w, r, denied())
			return "", nil, false
		}
		apikit.Write(w, r, apikit.Unauthenticated())
		return "", nil, false
	}
	person, err = query(r)
	if err != nil {
		fail(w, r, err)
		return "", nil, false
	}
	return who.Account(), person, true
}

// get is GET /v1/habits.
func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	account, person, ok := h.caller(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), txTimeout)
	defer cancel()
	stats, err := read(ctx, h.pool, account, person)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, stats)
}
