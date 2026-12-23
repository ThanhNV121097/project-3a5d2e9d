// Package server builds the HTTP handler. Routes are registered here by the
// stories that own them; the deployment's proxy strips /api, so every path is
// /v1/... and /healthz.
package server

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
<<<<<<< refs/heads/feature/site-data-from-the-database-be
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/data"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/upload"
)

// Handler is the whole API. ping is the database's Ping: /healthz is 200 only
// while it answers. A nil pool serves only /healthz.
func Handler(pool *pgxpool.Pool, ping func(context.Context) error) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", apikit.Health(ping))
	if pool != nil {
		// The admin and auth stories hand over their own data.Credentials.
		data.Register(mux, data.Deps{Pool: pool, Creds: data.NoCredentials{}, Upload: upload.FromEnv()})
=======
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/auth"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/ratelimit"
)

// Handler is the whole API. ping is the database's Ping: /healthz is 200 only
// while it answers. pool serves the routes that need the database; nil leaves
// them out, which is what the health tests want.
func Handler(ping func(context.Context) error, pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", apikit.Health(ping))
	if pool != nil {
		auth.Register(mux, auth.Deps{
			Pool:     pool,
			SignUps:  ratelimit.New(10, time.Hour),
			Failures: ratelimit.NewFailures(10, 15*time.Minute),
		})
>>>>>>> refs/heads/main
	}
	// ServeMux's own 404 is plain text; the contract's is the error envelope.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		apikit.Write(w, r, apikit.NotFound())
	})
	return apikit.RequestID(apikit.PathGuard(mux))
}
