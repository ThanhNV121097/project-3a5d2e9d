package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestTheTenthOrderIsTakenAndTheEleventhIsNot(t *testing.T) {
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	l := New(10, time.Hour)
	l.now = func() time.Time { return now }
	for i := 1; i <= 10; i++ {
		if ok, _ := l.Allow("203.0.113.7"); !ok {
			t.Fatalf("request %d refused", i)
		}
	}
	ok, wait := l.Allow("203.0.113.7")
	if ok || wait != time.Hour {
		t.Fatalf("the eleventh: ok=%v wait=%v", ok, wait)
	}
	if ok, _ := l.Allow("198.51.100.2"); !ok {
		t.Fatal("another address shares the first one's allowance")
	}
	now = now.Add(time.Hour)
	if ok, _ := l.Allow("203.0.113.7"); !ok {
		t.Fatal("a new window did not start")
	}
}

func TestOverTheLimitIsA429WithRetryAfter(t *testing.T) {
	l := New(1, time.Minute)
	h := l.Wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusCreated) }))
	send := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/v1/orders", nil)
		r.RemoteAddr = "192.0.2.1:5555"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := send(); w.Code != http.StatusCreated {
		t.Fatalf("first: %d", w.Code)
	}
	w := send()
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("second: %d", w.Code)
	}
	if s, _ := strconv.Atoi(w.Header().Get("Retry-After")); s < 1 || s > 60 {
		t.Errorf("Retry-After = %q", w.Header().Get("Retry-After"))
	}
}

// The edge appends the address it saw; whatever the caller wrote before it is
// theirs to choose, and keying on it would give a script a new allowance on
// every request.
func TestTheAddressIsTheOneTheEdgeSaw(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r.RemoteAddr = "172.18.0.5:443"
	r.Header.Set("X-Forwarded-For", "1.2.3.4, 203.0.113.9")
	if got := ClientIP(r); got != "203.0.113.9" {
		t.Errorf("ClientIP = %q", got)
	}
	r.Header.Del("X-Forwarded-For")
	if got := ClientIP(r); got != "172.18.0.5" {
		t.Errorf("without the header: %q", got)
	}
}

func TestMemoryIsBounded(t *testing.T) {
	now := time.Unix(0, 0)
	l := New(5, time.Minute)
	l.now = func() time.Time { return now }
	for i := 0; i < maxKeys*2; i++ {
		l.Allow(strconv.Itoa(i))
		now = now.Add(time.Millisecond)
	}
	if n := len(l.seen); n > maxKeys {
		t.Errorf("%d keys kept", n)
	}
}

// The workspace tests a run from one address; there the window is a minute.
func TestTheWorkspacesTestWindowReplacesTheHour(t *testing.T) {
	t.Setenv("RATELIMIT_TEST_WINDOW", "1m")
	if l := New(10, time.Hour); l.Window != time.Minute || l.Limit != 10 {
		t.Fatalf("got %d per %v, want 10 per 1m", l.Limit, l.Window)
	}
	t.Setenv("RATELIMIT_TEST_WINDOW", "")
	if l := New(10, time.Hour); l.Window != time.Hour {
		t.Fatalf("with no test window, got %v", l.Window)
	}
}
