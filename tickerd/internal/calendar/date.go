package calendar

import (
	"fmt"
	"time"
)

// Date is a calendar day with no clock time and no zone. Weekday and arithmetic
// are computed in UTC, which is safe because a given Y/M/D maps to the same
// weekday everywhere; a zone only becomes relevant when a session's open/close
// clock times are attached (see calendar.go).
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

// NewDate constructs a Date. It normalises overflow the way time.Date does, so
// NewDate(2026, time.January, 32) becomes 2026-02-01.
func NewDate(year int, month time.Month, day int) Date {
	return DateOf(time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
}

// DateOf extracts the calendar date from t in t's own location.
func DateOf(t time.Time) Date {
	y, m, d := t.Date()
	return Date{Year: y, Month: m, Day: d}
}

// t renders the date as a UTC midnight instant for internal arithmetic.
func (d Date) t() time.Time {
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC)
}

// Weekday returns the day of week.
func (d Date) Weekday() time.Weekday { return d.t().Weekday() }

// AddDays returns the date n days after d (n may be negative).
func (d Date) AddDays(n int) Date { return DateOf(d.t().AddDate(0, 0, n)) }

// Compare returns -1, 0, or +1 as d is before, equal to, or after o.
func (d Date) Compare(o Date) int { return d.t().Compare(o.t()) }

// Before reports whether d precedes o.
func (d Date) Before(o Date) bool { return d.Compare(o) < 0 }

// Equal reports whether d and o are the same calendar day.
func (d Date) Equal(o Date) bool { return d.Compare(o) == 0 }

// String renders the date as YYYY-MM-DD.
func (d Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}
