package ratelimit

import (
	"testing"
	"time"
)

func newFailures(limit int, per time.Duration) (*Failures, *time.Time) {
	now := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	f := NewFailures(limit, per)
	f.now = func() time.Time { return now }
	return f, &now
}

func TestFailuresBlockAfterLimit(t *testing.T) {
	f, _ := newFailures(3, 15*time.Minute)
	for i := 0; i < 3; i++ {
		if ok, _ := f.Begin("a@x.com"); !ok {
			t.Fatalf("attempt %d refused", i+1)
		}
	}
	ok, wait := f.Begin("a@x.com")
	if ok || wait <= 0 || wait > 15*time.Minute {
		t.Fatalf("4th attempt: ok=%v wait=%v", ok, wait)
	}
	if ok, _ := f.Begin("b@x.com"); !ok {
		t.Fatal("another key must not be blocked")
	}
}

func TestFailuresSuccessDoesNotCount(t *testing.T) {
	f, _ := newFailures(2, time.Hour)
	for i := 0; i < 5; i++ {
		if ok, _ := f.Begin("a"); !ok {
			t.Fatalf("attempt %d refused although every one before it succeeded", i+1)
		}
		f.Succeeded("a")
	}
	f.Begin("a")
	f.Begin("a")
	if ok, _ := f.Begin("a"); ok {
		t.Fatal("two failures then a third must be refused")
	}
}

func TestFailuresRefusedCallIsNotCounted(t *testing.T) {
	f, now := newFailures(1, time.Minute)
	f.Begin("a")
	for i := 0; i < 5; i++ {
		f.Begin("a")
	}
	*now = now.Add(time.Minute)
	if ok, _ := f.Begin("a"); !ok {
		t.Fatal("the window has passed: refused calls must not have extended it")
	}
}

func TestFailuresWindowSlides(t *testing.T) {
	f, now := newFailures(2, 15*time.Minute)
	f.Begin("a")
	*now = now.Add(10 * time.Minute)
	f.Begin("a")
	if ok, _ := f.Begin("a"); ok {
		t.Fatal("two attempts inside the window must block")
	}
	*now = now.Add(6 * time.Minute)
	if ok, _ := f.Begin("a"); !ok {
		t.Fatal("the first attempt left the window, one slot must be free")
	}
}

func TestFailuresSweepKeepsMemoryBounded(t *testing.T) {
	f, _ := newFailures(1, time.Hour)
	for i := 0; i < maxKeys+10; i++ {
		f.Begin(string(rune('a'+i%26)) + time.Duration(i).String())
	}
	if len(f.seen) > maxKeys {
		t.Fatalf("%d keys kept, want at most %d", len(f.seen), maxKeys)
	}
}
