package meetups

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

// Who is the credentials a guest route was asked with: the edit token it
// carries and the sessions that may stand in for it.
type Who struct{ c caller }

// Identify reads who is asking. admin and sessions may be nil.
func Identify(r *http.Request, admin Admin, sessions Sessions) (Who, error) {
	h := &handler{admin: admin, sessions: sessions}
	c, err := h.who(r)
	return Who{c: c}, err
}

// IsAdmin says whether the request carries the admin session.
func (w Who) IsAdmin() bool { return w.c.admin }

// Person is a name on a meetup as ResolvePerson found or made it.
type Person struct {
	ID      string
	Name    string // as stored
	Owned   bool   // the caller may write as this name
	Created bool   // this call inserted the row
	Token   string // the raw edit token, set only by the call that issued it
}

// ResolvePerson finds the meetup_people row of a name inside the caller's
// transaction, or with create makes it and issues its token (never to the
// admin). The meetup's row is held by the caller. A name nobody holds and
// create false is a 404; a name the caller does not own comes back with Owned
// false for the caller to answer. Past the cap of people a new name is refused
// on field.
func ResolvePerson(ctx context.Context, tx pgx.Tx, who Who, meetup, account, name, field string, create bool) (Person, error) {
	m := &meetupRow{account: account}
	p, err := loadPerson(ctx, tx, meetup, name)
	if err != nil {
		return Person{}, err
	}
	if p == nil {
		if !create {
			return Person{}, apikit.NotFound()
		}
		np, raw, err := newPersonOn(ctx, tx, meetup, name, field, !who.c.admin, bizclock.Now())
		if err != nil {
			return Person{}, err
		}
		if np != nil {
			return Person{ID: np.id, Name: name, Owned: true, Created: true, Token: raw}, nil
		}
		if p, err = loadPerson(ctx, tx, meetup, name); err != nil || p == nil {
			return Person{}, fmt.Errorf("person vanished after a name conflict: %w", err)
		}
	}
	out := Person{ID: p.id, Name: p.name}
	ok, issue := who.c.owns(m, p)
	out.Owned = ok
	if ok && issue && create {
		if out.Token, err = giveToken(ctx, tx, p.id); err != nil {
			return Person{}, err
		}
	}
	return out, nil
}

// newPersonOn is newPerson with the field the cap is refused on, and a token
// only when issue is set.
func newPersonOn(ctx context.Context, tx pgx.Tx, meetup, name, field string, issue bool, now time.Time) (*person, string, error) {
	if issue {
		p, raw, err := newPerson(ctx, tx, meetup, name, now)
		var e *apikit.Error
		if errors.As(err, &e) && len(e.Details) == 1 && e.Details[0].Code == "TOO_MANY" {
			e.Details[0].Field = field
		}
		return p, raw, err
	}
	var count int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM meetup_people WHERE meetup_id = $1", meetup).Scan(&count); err != nil {
		return nil, "", err
	}
	if count >= maxPeople {
		return nil, "", apikit.Invalid(detail(field, "TOO_MANY", fmt.Sprintf("A meetup holds at most %d people.", maxPeople)))
	}
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", "people:"+meetup); err != nil {
		return nil, "", err
	}
	p := person{name: name}
	err := tx.QueryRow(ctx, `
		INSERT INTO meetup_people (meetup_id, name, position, created_at)
		VALUES ($1, $2, (SELECT COALESCE(MAX(position), 0) + 1 FROM meetup_people WHERE meetup_id = $1), $3)
		ON CONFLICT ON CONSTRAINT uq_meetup_people_meetup_id_name_key DO NOTHING
		RETURNING id::text, position`, meetup, name, now).Scan(&p.id, &p.position)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	return &p, "", nil
}
