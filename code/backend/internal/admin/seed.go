package admin

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/password"
)

// Seed makes the pair ADMIN_EMAIL / ADMIN_PASSWORD the only admin account:
// created when missing, its password set when the variable changed, and every
// other admin removed (their sessions go with them). Either one empty skips
// everything, removal included, so an unset variable never deletes the admin.
// A pair that is not valid is logged by name only and skipped. The password is
// hashed like a sign-up's and neither value is logged.
func Seed(ctx context.Context, pool *pgxpool.Pool) error {
	email := normalizeEmail(os.Getenv("ADMIN_EMAIL"))
	plain := os.Getenv("ADMIN_PASSWORD")
	if email == "" || plain == "" {
		return nil
	}
	if !wellFormed(email) {
		slog.Warn("admin_seed_invalid", "why", "ADMIN_EMAIL is not a valid address")
		return nil
	}
	var role, hash string
	err := pool.QueryRow(ctx, `SELECT role, password_hash FROM accounts WHERE email = $1`, email).Scan(&role, &hash)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		fresh, err := password.Hash(plain)
		if err != nil {
			slog.Warn("admin_seed_invalid", "why", "ADMIN_PASSWORD is not 8 to 72 bytes")
			return nil
		}
		now := bizclock.Now()
		if _, err := pool.Exec(ctx, `
			INSERT INTO accounts (email, name, password_hash, role, created_at, updated_at)
			VALUES ($1, 'Admin', $2, 'admin', $3, $3) ON CONFLICT (email) DO NOTHING`,
			email, fresh, now); err != nil {
			return err
		}
	case err != nil:
		return err
	case role != "admin":
		slog.Warn("admin_seed_email_is_organizer")
		return nil
	case !password.Check(hash, plain):
		fresh, err := password.Hash(plain)
		if err != nil {
			slog.Warn("admin_seed_invalid", "why", "ADMIN_PASSWORD is not 8 to 72 bytes")
			return nil
		}
		if _, err := pool.Exec(ctx, `UPDATE accounts SET password_hash = $2, updated_at = $3 WHERE email = $1 AND role = 'admin'`,
			email, fresh, bizclock.Now()); err != nil {
			return err
		}
	}
	if _, err := pool.Exec(ctx, `DELETE FROM accounts WHERE role = 'admin' AND email <> $1`, email); err != nil {
		return fmt.Errorf("remove stale admins: %w", err)
	}
	return nil
}
