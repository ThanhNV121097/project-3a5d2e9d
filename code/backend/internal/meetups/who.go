package meetups

// Account is the organizer account the request is signed in as, or "".
func (w Who) Account() string { return w.c.account }

// TokenHash is the sha256 of the request's well-formed X-Edit-Token, or nil.
func (w Who) TokenHash() []byte { return w.c.token }

// SameHash compares two token digests in constant time; an empty one never matches.
func SameHash(a, b []byte) bool { return sameHash(a, b) }
