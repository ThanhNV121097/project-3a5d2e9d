package auth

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

// Seed makes sure the starting organizer named by ORGANIZER_EMAIL and
// ORGANIZER_PASSWORD is an account: created when missing, its password set
// when the variable changed. Either one empty skips it. A row that is not an
// organizer's is never changed by a seed. The password is hashed like a
// sign-up's and neither value is logged.
func Seed(ctx context.Context, pool *pgxpool.Pool) error {
	email := normalizeEmail(os.Getenv("ORGANIZER_EMAIL"))
	plain := os.Getenv("ORGANIZER_PASSWORD")
	if email == "" || plain == "" {
		return nil
	}
	if emailProblem(email) != "" {
		return errors.New("ORGANIZER_EMAIL is not a valid address")
	}
	var role, hash string
	err := pool.QueryRow(ctx, `SELECT role, password_hash FROM accounts WHERE email = $1`, email).Scan(&role, &hash)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		fresh, err := password.Hash(plain)
		if err != nil {
			return fmt.Errorf("ORGANIZER_PASSWORD: %w", err)
		}
		now := bizclock.Now()
		_, err = pool.Exec(ctx, `
			INSERT INTO accounts (email, name, password_hash, role, created_at, updated_at)
			VALUES ($1, $2, $3, 'organizer', $4, $4) ON CONFLICT (email) DO NOTHING`,
			email, deriveName(email), fresh, now)
		return err
	case err != nil:
		return err
	case role != "organizer":
		slog.Warn("ORGANIZER_EMAIL belongs to an account that is not an organizer; left as it is")
		return nil
	case password.Check(hash, plain):
		return nil
	}
	fresh, err := password.Hash(plain)
	if err != nil {
		return fmt.Errorf("ORGANIZER_PASSWORD: %w", err)
	}
	_, err = pool.Exec(ctx, `UPDATE accounts SET password_hash = $2, updated_at = $3 WHERE email = $1 AND role = 'organizer'`,
		email, fresh, bizclock.Now())
	return err
}
