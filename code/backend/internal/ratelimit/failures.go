package ratelimit

import (
	"os"
	"sort"
	"sync"
	"time"
)

// Failures limits attempts that end badly, such as a sign-in. Begin counts an
// attempt up front, so parallel guesses cannot all slip under the limit, and
// Succeeded takes it back, so a success never counts against anyone.
type Failures struct {
	limit  int
	window time.Duration

	mu   sync.Mutex
	seen map[string][]time.Time
	now  func() time.Time
}

// NewFailures allows limit unsuccessful attempts per key in a sliding window.
// Like New it honours RATELIMIT_TEST_WINDOW.
func NewFailures(limit int, per time.Duration) *Failures {
	if d, err := time.ParseDuration(os.Getenv("RATELIMIT_TEST_WINDOW")); err == nil && d > 0 {
		per = d
	}
	if limit < 1 {
		limit = 1
	}
	if per <= 0 {
		per = time.Minute
	}
	return &Failures{limit: limit, window: per, seen: map[string][]time.Time{}, now: time.Now}
}

// Begin counts an attempt of key. It says false, and how long until an attempt
// would be allowed again, once limit attempts are inside the window; a refused
// call is not counted.
func (f *Failures) Begin(key string) (bool, time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := f.now()
	times, known := f.seen[key]
	times = f.live(times, now)
	if len(times) >= f.limit {
		f.seen[key] = times
		return false, f.window - now.Sub(times[0])
	}
	if !known && len(f.seen) >= maxKeys {
		f.sweep(now)
	}
	f.seen[key] = append(times, now)
	return true, 0
}

// Succeeded takes back the most recent attempt of key.
func (f *Failures) Succeeded(key string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	times := f.seen[key]
	switch len(times) {
	case 0:
		return
	case 1:
		delete(f.seen, key)
	default:
		f.seen[key] = times[:len(times)-1]
	}
}

func (f *Failures) live(times []time.Time, now time.Time) []time.Time {
	cut := 0
	for cut < len(times) && now.Sub(times[cut]) >= f.window {
		cut++
	}
	return times[cut:]
}

// sweep bounds memory: keys with no attempt left in the window go, and if the
// table is still full the half whose latest attempt is oldest goes too.
func (f *Failures) sweep(now time.Time) {
	for k, times := range f.seen {
		if len(f.live(times, now)) == 0 {
			delete(f.seen, k)
		}
	}
	if len(f.seen) < maxKeys {
		return
	}
	last := make([]time.Time, 0, len(f.seen))
	for _, times := range f.seen {
		last = append(last, times[len(times)-1])
	}
	sort.Slice(last, func(i, j int) bool { return last[i].Before(last[j]) })
	median := last[len(last)/2]
	for k, times := range f.seen {
		if !times[len(times)-1].After(median) {
			delete(f.seen, k)
		}
	}
}
