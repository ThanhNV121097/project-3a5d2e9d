package bizclock

import (
	"testing"
	"time"
)

func TestTheDayIsTheBusinesss(t *testing.T) {
	// 18:30 in London is half past one the next morning in Hội An.
	if got := Day(time.Date(2026, 12, 14, 18, 30, 0, 0, time.UTC)); got != "2026-12-15" {
		t.Errorf("Day = %s, want 2026-12-15", got)
	}
}

func TestAClockTimeIsReadWhereTheBusinessIs(t *testing.T) {
	got, err := At("2026-12-15", "09:00")
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 12, 15, 2, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("At = %s, want %s", got.UTC(), want)
	}
	if _, err := At("2026-12-15", "25:00"); err == nil {
		t.Error("25:00 was read as a time")
	}
}

// A case written for 08:00 on 14 December means the same thing on any day it
// is run, and a live site's clock is never moved.
func TestBusinessNowSetsTheClockForATestOnly(t *testing.T) {
	now := time.Date(2026, 12, 15, 6, 34, 0, 0, time.UTC)
	want := time.Date(2026, 12, 14, 1, 0, 0, 0, time.UTC) // 08:00 in Hội An
	if got := now.Add(shiftFor("2026-12-14T08:00:00+07:00", "", now)); !got.Equal(want) {
		t.Errorf("clock reads %s, want %s", got, want)
	}
	for _, c := range []struct{ v, env string }{
		{"2026-12-14T08:00:00+07:00", "production"},
		{"", ""},
		{"14/12/2026 08:00", ""},
	} {
		if d := shiftFor(c.v, c.env, now); d != 0 {
			t.Errorf("BUSINESS_NOW=%q APP_ENV=%q moved the clock by %s", c.v, c.env, d)
		}
	}
}

// A frozen clock reads its moment exactly, for a boundary decided by the
// second; a running one, or production, is never held.
func TestAFrozenClockStaysWhereItWasSet(t *testing.T) {
	at, ok := heldFor("2026-12-14T10:00:00+07:00", "frozen", "")
	if !ok || !at.Equal(time.Date(2026, 12, 14, 3, 0, 0, 0, time.UTC)) {
		t.Fatalf("held %s %v", at, ok)
	}
	for _, c := range []struct{ v, mode, env string }{
		{"2026-12-14T10:00:00+07:00", "", ""},
		{"2026-12-14T10:00:00+07:00", "frozen", "production"},
		{"", "frozen", ""},
		{"14/12 10:00", "frozen", ""},
	} {
		if _, ok := heldFor(c.v, c.mode, c.env); ok {
			t.Errorf("held for %+v", c)
		}
	}
}
