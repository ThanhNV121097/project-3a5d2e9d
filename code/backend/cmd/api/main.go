// Command api is the Chốt backend: it applies pending migrations, then serves
// the HTTP API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/auth"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/db"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/server"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/migrations"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is not set")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	// Migrate before listening: /healthz can only be reached once the schema is
	// in place, so a healthy server is one whose first query will work.
	if err := db.Migrate(ctx, pool, migrations.FS); err != nil {
		return err
	}
	if err := auth.Seed(ctx, pool); err != nil {
		return err
	}
	auth.StartPurge(ctx, pool)

	srv := &http.Server{
		Addr:              ":" + port(),
<<<<<<< refs/heads/feature/site-data-from-the-database-be
		Handler:           server.Handler(pool, pool.Ping),
=======
		Handler:           server.Handler(pool.Ping, pool),
>>>>>>> refs/heads/main
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", srv.Addr)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}

// port is $PORT, else $APP_PORT, else 8080.
func port() string {
	for _, k := range []string{"PORT", "APP_PORT"} {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return "8080"
}
