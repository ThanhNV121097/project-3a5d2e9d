// Package server builds the HTTP handler. Routes are registered here by the
// stories that own them; the deployment's proxy strips /api, so every path is
// /v1/... and /healthz.
package server

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/admin"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/auth"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/billing"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/data"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/habits"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/integrations"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/meetups"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/orders"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/ratelimit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/upload"
)

// credentials is data.Credentials: the admin half from the admin module's
// sessions, the organizer half from the auth module's.
type credentials struct {
	admin     admin.Sessions
	organizer auth.Sessions
}

func (c credentials) IsAdmin(r *http.Request) (bool, error) { return c.admin.IsAdmin(r) }

func (c credentials) Account(r *http.Request) (string, bool, error) { return c.organizer.Account(r) }

// Handler is the whole API. ping is the database's Ping: /healthz is 200 only
// while it answers. pool serves the routes that need the database; nil leaves
// them out, which is what the health tests want.
func Handler(ping func(context.Context) error, pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", apikit.Health(ping))
	if pool != nil {
		// One counter for both sign-ins: an email has one allowance whichever
		// door it knocks on.
		failures := ratelimit.NewFailures(10, 15*time.Minute)
		organizers := auth.Sessions{Pool: pool}
		auth.Register(mux, auth.Deps{
			Pool:     pool,
			SignUps:  ratelimit.New(10, time.Hour),
			Failures: failures,
		})
		admin.Register(mux, admin.Deps{Pool: pool, Failures: failures, Organizer: organizers})
		creds := credentials{admin: admin.Sessions{Pool: pool}, organizer: organizers}
		// One allowance of public adds, shared by every route that makes a name.
		adds := ratelimit.New(20, time.Hour)
		guest := meetups.Deps{Pool: pool, Sessions: creds, Admin: creds, Adds: adds}
		cart := orders.Deps{Pool: pool, Sessions: creds, Admin: creds, Adds: adds}
		data.Register(mux, data.Deps{
			Pool:       pool,
			Creds:      creds,
			Adds:       adds,
			Upload:     upload.FromEnv(),
			GuestAdd:   meetups.AddResponse(guest),
			GuestOrder: orders.Add(cart),
		})
		meetups.Register(mux, guest)
		orders.Register(mux, cart)
		billing.Register(mux, billing.Deps{Pool: pool, Sessions: creds, Admin: creds})
		habits.Register(mux, habits.Deps{Pool: pool, Sessions: organizers})
		// Organizer session only: the admin cookie alone opens nothing of the Google Calendar routes.
		integrations.Register(mux, integrations.Deps{Pool: pool, Sessions: organizers, Config: integrations.ConfigFromEnv()})
	}
	// ServeMux's own 404 is plain text; the contract's is the error envelope.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		apikit.Write(w, r, apikit.NotFound())
	})
	return apikit.RequestID(apikit.PathGuard(mux))
}
