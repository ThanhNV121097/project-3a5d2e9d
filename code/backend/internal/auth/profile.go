package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

// AccountProfile is an organizer's own details: who they are, the bank account
// the transfer QR pays into, and how they like to be reminded. Billing and
// meetups read it through Profile and never touch the table.
type AccountProfile struct {
	Email             string `json:"email"`
	Name              string `json:"name"`
	Role              string `json:"role"`
	BankCode          string `json:"bank_code"`
	BankAccountNumber string `json:"bank_account_number"`
	BankAccountHolder string `json:"bank_account_holder"`
	ReminderChannel   string `json:"reminder_channel"`
	RemindDayBefore   bool   `json:"remind_day_before"`
	RemindHourBefore  bool   `json:"remind_hour_before"`
}

const (
	selectProfile = `SELECT email, name, role, bank_code, bank_account_number, bank_account_holder,
		reminder_channel, remind_day_before, remind_hour_before FROM accounts WHERE id = $1`
	selectProfileForUpdate = `SELECT email, name, role, bank_code, bank_account_number, bank_account_holder,
		reminder_channel, remind_day_before, remind_hour_before FROM accounts WHERE id = $1 FOR UPDATE`
)

func scanProfile(row pgx.Row) (AccountProfile, error) {
	var p AccountProfile
	err := row.Scan(&p.Email, &p.Name, &p.Role, &p.BankCode, &p.BankAccountNumber, &p.BankAccountHolder,
		&p.ReminderChannel, &p.RemindDayBefore, &p.RemindHourBefore)
	return p, err
}

// RowQuerier is what a pool and a transaction both offer.
type RowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// ProfileOn reads one organizer's details through q, so a caller inside a
// transaction sees the profile as of that transaction.
func ProfileOn(ctx context.Context, q RowQuerier, accountID string) (AccountProfile, error) {
	return scanProfile(q.QueryRow(ctx, selectProfile, accountID))
}

// Profile reads one organizer's details. The id comes from a session, never
// from a URL or a body.
func Profile(ctx context.Context, pool *pgxpool.Pool, accountID string) (AccountProfile, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	return ProfileOn(ctx, pool, accountID)
}

// signedIn answers 401 and says false when r has no organizer session.
func (h *handler) signedIn(w http.ResponseWriter, r *http.Request) (Identity, bool) {
	id, ok, err := h.sessions.resolve(r.Context(), w, r)
	if err != nil {
		fail(w, r, err)
		return Identity{}, false
	}
	if !ok {
		apikit.Write(w, r, apikit.Unauthenticated())
		return Identity{}, false
	}
	return id, true
}

func (h *handler) getMe(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	id, ok := h.signedIn(w, r)
	if !ok {
		return
	}
	p, err := Profile(r.Context(), h.Pool, id.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		apikit.Write(w, r, apikit.Unauthenticated())
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, p)
}

func (h *handler) patchMe(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	id, ok := h.signedIn(w, r)
	if !ok {
		return
	}
	var in patchInput
	if e := readJSON(w, r, &in); e != nil {
		apikit.Write(w, r, e)
		return
	}
	if in.empty() {
		apikit.Write(w, r, apikit.Invalid(detail("body", "REQUIRED")))
		return
	}
	if problems := in.clean(); len(problems) > 0 {
		apikit.Write(w, r, apikit.Invalid(problems...))
		return
	}
	p, err := h.update(r.Context(), id.ID, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, p)
}

// update merges what was sent into the stored row under a row lock, judges the
// merged state, and stores it, so two tabs saving two panels at once cannot
// overwrite each other's fields.
func (h *handler) update(ctx context.Context, accountID string, in patchInput) (AccountProfile, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		return AccountProfile{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	p, err := scanProfile(tx.QueryRow(ctx, selectProfileForUpdate, accountID))
	if errors.Is(err, pgx.ErrNoRows) {
		return AccountProfile{}, apikit.Unauthenticated()
	}
	if err != nil {
		return AccountProfile{}, err
	}
	if in.BankCode != nil {
		p.BankCode = *in.BankCode
	}
	if in.BankAccountNumber != nil {
		p.BankAccountNumber = *in.BankAccountNumber
	}
	if in.BankAccountHolder != nil {
		p.BankAccountHolder = *in.BankAccountHolder
	}
	if in.ReminderChannel != nil {
		p.ReminderChannel = *in.ReminderChannel
	}
	if in.RemindDayBefore != nil {
		p.RemindDayBefore = *in.RemindDayBefore
	}
	if in.RemindHourBefore != nil {
		p.RemindHourBefore = *in.RemindHourBefore
	}
	// A bank without a number, or the reverse, cannot draw a QR.
	if (p.BankCode == "") != (p.BankAccountNumber == "") {
		return AccountProfile{}, apikit.Invalid(detail("bank_account_number", "REQUIRED"))
	}
	if _, err := tx.Exec(ctx, `
		UPDATE accounts SET bank_code = $2, bank_account_number = $3, bank_account_holder = $4,
			reminder_channel = $5, remind_day_before = $6, remind_hour_before = $7, updated_at = $8
		WHERE id = $1`,
		accountID, p.BankCode, p.BankAccountNumber, p.BankAccountHolder,
		p.ReminderChannel, p.RemindDayBefore, p.RemindHourBefore, bizclock.Now()); err != nil {
		return AccountProfile{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return AccountProfile{}, err
	}
	return p, nil
}
