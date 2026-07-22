// Package calendar models the NYSE trading calendar: which days are sessions,
// which are full holidays, which are early-close half-days, and — the reason it
// exists — how a contest's lock and settle timestamps are derived from real
// sessions rather than a hardcoded "Monday 09:30 / Friday 16:00".
//
// The rules are computed, not table-loaded, so the calendar is correct for any
// year without a data file to maintain. Correctness is pinned by tests against
// the real, published NYSE holiday and half-day schedule for 2024–2027.
package calendar

import (
	"fmt"
	"time"

	// Embed the IANA tz database so LoadLocation("America/New_York") resolves
	// even on Windows hosts that lack a system zoneinfo (a real deployment
	// gotcha this project has hit before).
	_ "time/tzdata"
)

const (
	openHour   = 9
	openMinute = 30
	closeHour  = 16 // regular close 16:00 ET
	halfHour   = 13 // early close 13:00 ET

	// firstJuneteenth is the first year the NYSE observed Juneteenth as a
	// market holiday. Before this, June 19 was a normal session — honouring
	// that matters for backtests over older history.
	firstJuneteenth = 2022
)

// Session describes one open trading day, with concrete open/close instants in
// the exchange's timezone.
type Session struct {
	Date    Date
	Open    time.Time
	Close   time.Time
	HalfDay bool // true on early-close days (close at 13:00 ET)
}

// Calendar answers questions about NYSE trading days.
type Calendar struct {
	loc *time.Location
}

// NYSE returns a calendar for the New York Stock Exchange.
func NYSE() (*Calendar, error) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		return nil, fmt.Errorf("calendar: load exchange timezone: %w", err)
	}
	return &Calendar{loc: loc}, nil
}

// Location returns the exchange timezone.
func (c *Calendar) Location() *time.Location { return c.loc }

// Session returns the trading session for d and true, or a zero Session and false
// if the market is closed that day (weekend or full holiday).
func (c *Calendar) Session(d Date) (Session, bool) {
	if isWeekend(d) {
		return Session{}, false
	}
	full := fullHolidays(d.Year)
	if full[d] {
		return Session{}, false
	}
	closeH := closeHour
	half := false
	if earlyCloses(d.Year, full)[d] {
		closeH, half = halfHour, true
	}
	return Session{
		Date:    d,
		Open:    time.Date(d.Year, d.Month, d.Day, openHour, openMinute, 0, 0, c.loc),
		Close:   time.Date(d.Year, d.Month, d.Day, closeH, 0, 0, 0, c.loc),
		HalfDay: half,
	}, true
}

// IsSession reports whether the market is open on d.
func (c *Calendar) IsSession(d Date) bool {
	_, ok := c.Session(d)
	return ok
}

// IsHoliday reports whether d is a full-closure market holiday. Weekends are
// closed but are not holidays, so this returns false for them.
func (c *Calendar) IsHoliday(d Date) bool {
	if isWeekend(d) {
		return false
	}
	return fullHolidays(d.Year)[d]
}

// NextSession returns the first session strictly after d.
func (c *Calendar) NextSession(d Date) (Session, bool) {
	for i := 1; i <= 14; i++ {
		if s, ok := c.Session(d.AddDays(i)); ok {
			return s, true
		}
	}
	return Session{}, false
}

// PrevSession returns the last session strictly before d.
func (c *Calendar) PrevSession(d Date) (Session, bool) {
	for i := 1; i <= 14; i++ {
		if s, ok := c.Session(d.AddDays(-i)); ok {
			return s, true
		}
	}
	return Session{}, false
}

// ContestWindow returns the lock and settle instants for the trading week
// containing d. Lock is the open of the week's first session; settle is the
// close of its last. This is what makes a Monday holiday shift lock to Tuesday,
// and a half-day Friday pull settle back to 13:00 — automatically. ok is false
// only for a week with no sessions at all, which never occurs for the NYSE but
// is handled rather than panicked.
func (c *Calendar) ContestWindow(d Date) (lock, settle time.Time, ok bool) {
	mon := mondayOf(d)
	var first, last *Session
	for i := 0; i < 7; i++ {
		s, open := c.Session(mon.AddDays(i))
		if !open {
			continue
		}
		if first == nil {
			first = &s
		}
		last = &s
	}
	if first == nil {
		return time.Time{}, time.Time{}, false
	}
	return first.Open, last.Close, true
}

// --- holiday computation -------------------------------------------------------

func isWeekend(d Date) bool {
	wd := d.Weekday()
	return wd == time.Saturday || wd == time.Sunday
}

// observed applies the NYSE weekend-observation rule to a fixed-date holiday:
// a Saturday holiday is observed the preceding Friday, a Sunday holiday the
// following Monday.
func observed(d Date) Date {
	switch d.Weekday() {
	case time.Saturday:
		return d.AddDays(-1)
	case time.Sunday:
		return d.AddDays(1)
	default:
		return d
	}
}

// fullHolidays returns the set of full-closure NYSE holidays for a year.
func fullHolidays(year int) map[Date]bool {
	h := make(map[Date]bool, 10)
	add := func(d Date) { h[d] = true }

	// New Year's Day has a special rule: when Jan 1 is a Saturday the market is
	// NOT closed the preceding Friday (Dec 31 stays a full session), so there is
	// no observed weekday holiday that year.
	switch ny := NewDate(year, time.January, 1); ny.Weekday() {
	case time.Saturday:
		// no observed closure
	case time.Sunday:
		add(NewDate(year, time.January, 2))
	default:
		add(ny)
	}

	add(nthWeekday(year, time.January, time.Monday, 3))  // MLK Day
	add(nthWeekday(year, time.February, time.Monday, 3)) // Washington's Birthday
	add(goodFriday(year))                                // Good Friday
	add(lastWeekday(year, time.May, time.Monday))        // Memorial Day
	if year >= firstJuneteenth {
		add(observed(NewDate(year, time.June, 19))) // Juneteenth
	}
	add(observed(NewDate(year, time.July, 4)))             // Independence Day
	add(nthWeekday(year, time.September, time.Monday, 1))  // Labor Day
	add(nthWeekday(year, time.November, time.Thursday, 4)) // Thanksgiving
	add(observed(NewDate(year, time.December, 25)))        // Christmas Day
	return h
}

// earlyCloses returns the set of 13:00-close half-days for a year. full is passed
// in so a day that is actually an observed full holiday is never mislabelled as a
// half-day (e.g. when July 4 falls on a Saturday, July 3 is the full holiday, not
// an early close).
func earlyCloses(year int, full map[Date]bool) map[Date]bool {
	e := make(map[Date]bool, 3)

	// July 3: early close only when July 3 is a weekday session and July 4 is
	// itself a weekday (the full holiday). This excludes the Saturday-4th case
	// (3rd is the observed holiday) and the Sunday-4th case (3rd is a Friday but
	// the NYSE does not early-close then).
	jul3, jul4 := NewDate(year, time.July, 3), NewDate(year, time.July, 4)
	if !isWeekend(jul3) && !full[jul3] && !isWeekend(jul4) {
		e[jul3] = true
	}

	// The Friday after Thanksgiving is always a half-day.
	e[nthWeekday(year, time.November, time.Thursday, 4).AddDays(1)] = true

	// Christmas Eve: early close when Dec 24 is a weekday session and not itself
	// the observed Christmas holiday.
	if dec24 := NewDate(year, time.December, 24); !isWeekend(dec24) && !full[dec24] {
		e[dec24] = true
	}
	return e
}

// --- date helpers --------------------------------------------------------------

// nthWeekday returns the nth given weekday of a month (n is 1-based).
func nthWeekday(year int, month time.Month, wd time.Weekday, n int) Date {
	first := NewDate(year, month, 1)
	offset := (int(wd) - int(first.Weekday()) + 7) % 7
	return NewDate(year, month, 1+offset+(n-1)*7)
}

// lastWeekday returns the last given weekday of a month.
func lastWeekday(year int, month time.Month, wd time.Weekday) Date {
	// Day 0 of the next month is the last day of this month.
	last := DateOf(time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC))
	offset := (int(last.Weekday()) - int(wd) + 7) % 7
	return last.AddDays(-offset)
}

// mondayOf returns the Monday of the week (Mon–Sun) containing d.
func mondayOf(d Date) Date {
	// Weekday: Sunday=0..Saturday=6; map so Monday=0.
	off := (int(d.Weekday()) + 6) % 7
	return d.AddDays(-off)
}

// easterSunday computes Western (Gregorian) Easter via the Anonymous Gregorian
// algorithm (Meeus/Jones/Butcher).
func easterSunday(year int) Date {
	a := year % 19
	b := year / 100
	c := year % 100
	d := b / 4
	e := b % 4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i := c / 4
	k := c % 4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := ((h + l - 7*m + 114) % 31) + 1
	return NewDate(year, time.Month(month), day)
}

// goodFriday is the Friday two days before Easter Sunday.
func goodFriday(year int) Date { return easterSunday(year).AddDays(-2) }
