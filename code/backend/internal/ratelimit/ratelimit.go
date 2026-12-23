// Package ratelimit holds what anyone may send without signing in — an order,
// a sign-up, a message, a review — to a number in a window from one address.
//
// Cỏ May (run 334be287) limited its sign-in and nothing else: eight accounts
// were made back to back from one address in under a second, and an order form
// that takes no session takes as many orders as a script can send — each one a
// row in the owner's queue to be read, phoned and cancelled by hand.
//
//	signUps := ratelimit.New(10, time.Hour)
//	mux.Handle("POST /v1/users", signUps.Wrap(http.HandlerFunc(s.register)))
//
// One Limiter per route, so a busy order form does not stop a sign-up. Never in
// front of a route that needs the owner's session: she adds forty records in an
// hour, and where a guest and she share one, the session is asked first. The
// address is the one the edge saw (ClientIP): the last entry of
// X-Forwarded-For, which the edge appends, else the connection's own.
package ratelimit

import (
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// maxKeys bounds memory: past it, windows that have ended are swept, and if
// every one is still open the oldest half goes.
const maxKeys = 10000

// Limiter allows Limit requests per Window from one key.
type Limiter struct {
	Limit  int
	Window time.Duration

	mu   sync.Mutex
	seen map[string]*window
	now  func() time.Time
}

type window struct {
	start time.Time
	n     int
}

// New returns a limiter of limit requests per window from one address.
//
// RATELIMIT_TEST_WINDOW, a duration the workspace sets on the runs it tests,
// replaces per: the limit still holds and can be shown, and a tester who meets
// it waits that long instead of an hour. Production never sets it.
func New(limit int, per time.Duration) *Limiter {
	if d, err := time.ParseDuration(os.Getenv("RATELIMIT_TEST_WINDOW")); err == nil && d > 0 {
		per = d
	}
	if limit < 1 {
		limit = 1
	}
	if per <= 0 {
		per = time.Minute
	}
	return &Limiter{Limit: limit, Window: per, seen: map[string]*window{}, now: time.Now}
}

// Allow counts one request from key, and says whether it is within the limit
// and, when it is not, how long until it would be.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	w, ok := l.seen[key]
	if !ok || now.Sub(w.start) >= l.Window {
		if !ok && len(l.seen) >= maxKeys {
			l.sweep(now)
		}
		l.seen[key] = &window{start: now, n: 1}
		return true, 0
	}
	if w.n >= l.Limit {
		return false, l.Window - now.Sub(w.start)
	}
	w.n++
	return true, 0
}

func (l *Limiter) sweep(now time.Time) {
	for k, w := range l.seen {
		if now.Sub(w.start) >= l.Window {
			delete(l.seen, k)
		}
	}
	if len(l.seen) < maxKeys {
		return
	}
	cut := now.Add(-l.Window / 2)
	for k, w := range l.seen {
		if w.start.Before(cut) {
			delete(l.seen, k)
		}
	}
	if len(l.seen) >= maxKeys {
		l.seen = map[string]*window{}
	}
}

// Wrap answers 429, with Retry-After, to a request over the limit from its
// address, and passes the rest to next.
func (l *Limiter) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok, wait := l.Allow(ClientIP(r))
		if !ok {
			Refuse(w, wait)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// WrapFunc is Wrap for a handler function.
func (l *Limiter) WrapFunc(next http.HandlerFunc) http.HandlerFunc {
	return l.Wrap(next).ServeHTTP
}

// Refuse writes the 429 answer in the project's error shape.
func Refuse(w http.ResponseWriter, wait time.Duration) {
	secs := int(math.Ceil(wait.Seconds()))
	if secs < 1 {
		secs = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusTooManyRequests)
	mins := int(math.Ceil(float64(secs) / 60))
	_, _ = fmt.Fprintf(w, `{"error":{"code":"RATE_LIMITED","message":"Too many requests from this address. Try again in %d minute(s)."}}`, mins)
}

// ClientIP is the caller's address as the edge saw it: the LAST entry of
// X-Forwarded-For (the edge appends the address it was called from, and
// anything before it is whatever the caller chose to send), else the
// connection's own. Never the first entry — a script sets that to anything and
// gets a new allowance every request.
func ClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[len(parts)-1]); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
