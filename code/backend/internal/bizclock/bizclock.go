// Package bizclock is the time where the business is.
//
// The server's own clock is UTC, seven hours behind a shop in Vietnam. "Today",
// "is it open now", "at least two hours ahead" and "Lan is off on Mondays" are
// all questions about the business's day, and time.Now() answers them wrong
// from midnight to seven every morning, and by seven hours all day long.
//
//	bizclock.Now()                        // the moment, on the business's clock
//	bizclock.Today()                      // "2026-12-15", the day it is there
//	bizclock.At("2026-12-15", "14:30")    // half past two there, as a moment
//
// Store moments as timestamptz and send them with their offset. In SQL a day is
// (starts_at AT TIME ZONE $1)::date with bizclock.Name(), never current_date —
// and never now() either: a moment is bizclock.Now(), passed as a parameter.
//
// BUSINESS_NOW (RFC 3339, "2026-12-14T08:00:00+07:00") sets the clock for a
// test: it reads that instant when the process starts and runs on from it, so
// a case written for a fixed morning means the same thing on any day it is
// run. The tester sets it with set_backend_state. BUSINESS_CLOCK=frozen holds
// the clock AT that instant instead, for a case decided by the second ("a
// start exactly two hours ahead is taken"). Both are ignored with
// APP_ENV=production: a live site's clock is the real one.
package bizclock

import (
	"fmt"
	"os"
	"sync"
	"time"
	_ "time/tzdata" // the zone is known whatever image this runs in
)

// defaultZone is where the business is when BUSINESS_TIMEZONE does not say. A
// business elsewhere changes this line.
const defaultZone = "Asia/Ho_Chi_Minh"

var zone = sync.OnceValue(func() *time.Location {
	if name := os.Getenv("BUSINESS_TIMEZONE"); name != "" {
		if loc, err := time.LoadLocation(name); err == nil {
			return loc
		}
	}
	loc, err := time.LoadLocation(defaultZone)
	if err != nil {
		return time.UTC
	}
	return loc
})

// Zone is the business's time zone.
func Zone() *time.Location { return zone() }

// Name is the zone's name, for SQL's AT TIME ZONE.
func Name() string { return zone().String() }

// shift is how far BUSINESS_NOW moves the clock from the real one, read once.
var shift = sync.OnceValue(func() time.Duration {
	return shiftFor(os.Getenv("BUSINESS_NOW"), os.Getenv("APP_ENV"), time.Now())
})

// shiftFor is how far a BUSINESS_NOW of v moves a clock that reads now.
func shiftFor(v, appEnv string, now time.Time) time.Duration {
	if v == "" || appEnv == "production" {
		return 0
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return 0
	}
	return t.Sub(now)
}

// held is the instant a frozen clock reads, read once.
var held = sync.OnceValues(func() (time.Time, bool) {
	return heldFor(os.Getenv("BUSINESS_NOW"), os.Getenv("BUSINESS_CLOCK"), os.Getenv("APP_ENV"))
})

// heldFor is the instant BUSINESS_NOW=v holds the clock at when mode is
// "frozen", and whether it does.
func heldFor(v, mode, appEnv string) (time.Time, bool) {
	if mode != "frozen" || v == "" || appEnv == "production" {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// Now is the present moment on the business's clock.
func Now() time.Time {
	if t, ok := held(); ok {
		return t.In(zone())
	}
	return time.Now().Add(shift()).In(zone())
}

// Today is the day it is at the business, "2006-01-02".
func Today() string { return Day(Now()) }

// Day is the day a moment falls on at the business, "2006-01-02".
func Day(t time.Time) string { return t.In(zone()).Format(time.DateOnly) }

// At is the moment the business's clock shows clock ("14:30") on day
// ("2026-12-15").
func At(day, clock string) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01-02 15:04", day+" "+clock, zone())
	if err != nil {
		return time.Time{}, fmt.Errorf("not a day and a time: %q %q", day, clock)
	}
	return t, nil
}
