package data

import (
	"context"
	"strings"
)

// NewCode is an invite code for a meetup titled title. The meetups story makes
// its own meetups with it and the admin's generic create uses the same one.
func NewCode(title string) string { return newCode(title) }

// NewID is a fresh record id.
func NewID() string { return newID() }

// ReadResponse reads one answer as caller may see it: the author's own
// includes dietary, nobody else's does. It is how the guest endpoints answer
// with the one serialiser of this package.
func (s *Store) ReadResponse(ctx context.Context, id string, caller Caller) (map[string]any, error) {
	rec, err := s.One(ctx, collections["responses"], caller, id, nil)
	if err != nil {
		return nil, err
	}
	delete(rec, "_source")
	return rec, nil
}

// Meetup reads one meetup as caller may see it: an owner or the admin gets the
// private fields. It is the one serialiser the organizer's routes answer with.
// The caller checks ownership first: a sample meetup is public to everyone.
func (s *Store) Meetup(ctx context.Context, caller Caller, id string) (map[string]any, error) {
	rec, err := s.One(ctx, collections["meetups"], caller, id, nil)
	if err != nil {
		return nil, err
	}
	delete(rec, "_source")
	return rec, nil
}

// OwnMeetups reads the full records (private fields included) of the meetups
// among ids that belong to accountID, keyed by id. It uses the same reader and
// serialiser as the generic routes, in a fixed number of statements however
// many ids it is given.
func (s *Store) OwnMeetups(ctx context.Context, accountID string, ids []string) (map[string]map[string]any, error) {
	out := map[string]map[string]any{}
	if len(ids) == 0 {
		return out, nil
	}
	c := collections["meetups"]
	var a args
	stmt := strings.Join([]string{
		"SELECT", selectList(c), "FROM", c.From,
		"WHERE t.id = ANY(" + a.add(ids) + "::text[]) AND t.account_id::text = " + a.add(accountID),
	}, " ")
	recs, err := s.rows(ctx, c, Caller{AccountID: accountID}, stmt, a)
	if err != nil {
		return nil, err
	}
	for _, b := range recs {
		out[b.info.id] = b.rec
	}
	return out, nil
}
