package calendar

import (
	"testing"
	"time"
)

// The expected values below are the REAL, published NYSE schedule for 2024–2027,
// not invented fixtures. If a rule regresses, it diffs against reality here.

// fullHolidayDates is every full-closure NYSE holiday for 2024–2027.
var fullHolidayDates = []Date{
	// 2024
	{2024, time.January, 1}, {2024, time.January, 15}, {2024, time.February, 19},
	{2024, time.March, 29}, {2024, time.May, 27}, {2024, time.June, 19},
	{2024, time.July, 4}, {2024, time.September, 2}, {2024, time.November, 28},
	{2024, time.December, 25},
	// 2025
	{2025, time.January, 1}, {2025, time.January, 20}, {2025, time.February, 17},
	{2025, time.April, 18}, {2025, time.May, 26}, {2025, time.June, 19},
	{2025, time.July, 4}, {2025, time.September, 1}, {2025, time.November, 27},
	{2025, time.December, 25},
	// 2026
	{2026, time.January, 1}, {2026, time.January, 19}, {2026, time.February, 16},
	{2026, time.April, 3}, {2026, time.May, 25}, {2026, time.June, 19},
	{2026, time.July, 3}, {2026, time.September, 7}, {2026, time.November, 26},
	{2026, time.December, 25},
	// 2027
	{2027, time.January, 1}, {2027, time.January, 18}, {2027, time.February, 15},
	{2027, time.March, 26}, {2027, time.May, 31}, {2027, time.June, 18},
	{2027, time.July, 5}, {2027, time.September, 6}, {2027, time.November, 25},
	{2027, time.December, 24},
}

// halfDayDates is every 13:00 early-close NYSE session for 2024–2027.
var halfDayDates = []Date{
	{2024, time.July, 3}, {2024, time.November, 29}, {2024, time.December, 24},
	{2025, time.July, 3}, {2025, time.November, 28}, {2025, time.December, 24},
	{2026, time.November, 27},
	{2027, time.November, 26},
}

func mustNYSE(t *testing.T) *Calendar {
	t.Helper()
	c, err := NYSE()
	if err != nil {
		t.Fatalf("NYSE(): %v", err)
	}
	return c
}

func TestFullHolidaysAreClosed(t *testing.T) {
	c := mustNYSE(t)
	for _, d := range fullHolidayDates {
		if c.IsSession(d) {
			t.Errorf("%s: expected closed, got open session", d)
		}
		if !c.IsHoliday(d) {
			t.Errorf("%s: expected IsHoliday=true", d)
		}
	}
}

func TestHalfDaysCloseAtOnePM(t *testing.T) {
	c := mustNYSE(t)
	for _, d := range halfDayDates {
		s, ok := c.Session(d)
		if !ok {
			t.Errorf("%s: expected an open half-day session", d)
			continue
		}
		if !s.HalfDay {
			t.Errorf("%s: expected HalfDay=true", d)
		}
		if h := s.Close.In(c.loc).Hour(); h != halfHour {
			t.Errorf("%s: expected close hour %d, got %d", d, halfHour, h)
		}
	}
}

func TestRegularSessionsCloseAtFourPM(t *testing.T) {
	c := mustNYSE(t)
	// A handful of ordinary trading days across the range.
	for _, d := range []Date{
		{2024, time.March, 12}, {2025, time.June, 10},
		{2026, time.July, 22}, {2027, time.April, 6},
	} {
		s, ok := c.Session(d)
		if !ok {
			t.Fatalf("%s: expected an open session", d)
		}
		if s.HalfDay {
			t.Errorf("%s: expected a full day, got half-day", d)
		}
		if h := s.Open.In(c.loc).Hour(); h != openHour {
			t.Errorf("%s: open hour = %d, want %d", d, h, openHour)
		}
		if h := s.Close.In(c.loc).Hour(); h != closeHour {
			t.Errorf("%s: close hour = %d, want %d", d, h, closeHour)
		}
	}
}

func TestWeekendsAreClosedButNotHolidays(t *testing.T) {
	c := mustNYSE(t)
	sat := Date{2026, time.July, 18}
	sun := Date{2026, time.July, 19}
	for _, d := range []Date{sat, sun} {
		if c.IsSession(d) {
			t.Errorf("%s: weekend should be closed", d)
		}
		if c.IsHoliday(d) {
			t.Errorf("%s: weekend should not count as a holiday", d)
		}
	}
}

func TestJuneteenthNotObservedBefore2022(t *testing.T) {
	c := mustNYSE(t)
	// June 19, 2019 was a Wednesday and a normal trading day.
	if !c.IsSession(Date{2019, time.June, 19}) {
		t.Errorf("2019-06-19 should be a normal session (Juneteenth pre-2022)")
	}
}

func TestContestWindow(t *testing.T) {
	c := mustNYSE(t)
	et := c.loc

	cases := []struct {
		name         string
		anyDayInWeek Date
		wantLock     time.Time
		wantSettle   time.Time
	}{
		{
			name:         "ordinary Mon-Fri week",
			anyDayInWeek: Date{2025, time.June, 11}, // a Wednesday
			wantLock:     time.Date(2025, time.June, 9, 9, 30, 0, 0, et),
			wantSettle:   time.Date(2025, time.June, 13, 16, 0, 0, 0, et),
		},
		{
			name:         "MLK week shifts lock to Tuesday",
			anyDayInWeek: Date{2025, time.January, 22}, // MLK Mon Jan 20 is closed
			wantLock:     time.Date(2025, time.January, 21, 9, 30, 0, 0, et),
			wantSettle:   time.Date(2025, time.January, 24, 16, 0, 0, 0, et),
		},
		{
			name:         "Thanksgiving week settles Friday at 13:00",
			anyDayInWeek: Date{2024, time.November, 26},
			wantLock:     time.Date(2024, time.November, 25, 9, 30, 0, 0, et),
			wantSettle:   time.Date(2024, time.November, 29, 13, 0, 0, 0, et), // half-day
		},
		{
			name:         "Independence week 2026 settles Thursday (Fri Jul 3 closed)",
			anyDayInWeek: Date{2026, time.July, 1},
			wantLock:     time.Date(2026, time.June, 29, 9, 30, 0, 0, et),
			wantSettle:   time.Date(2026, time.July, 2, 16, 0, 0, 0, et),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lock, settle, ok := c.ContestWindow(tc.anyDayInWeek)
			if !ok {
				t.Fatalf("ContestWindow(%s): no sessions in week", tc.anyDayInWeek)
			}
			if !lock.Equal(tc.wantLock) {
				t.Errorf("lock = %s, want %s", lock.In(et), tc.wantLock)
			}
			if !settle.Equal(tc.wantSettle) {
				t.Errorf("settle = %s, want %s", settle.In(et), tc.wantSettle)
			}
		})
	}
}

func TestGoodFridayComputation(t *testing.T) {
	// Real Good Friday dates.
	want := map[int]Date{
		2024: {2024, time.March, 29},
		2025: {2025, time.April, 18},
		2026: {2026, time.April, 3},
		2027: {2027, time.March, 26},
	}
	for year, d := range want {
		if got := goodFriday(year); !got.Equal(d) {
			t.Errorf("goodFriday(%d) = %s, want %s", year, got, d)
		}
	}
}

func TestNextAndPrevSessionSkipHolidayAndWeekend(t *testing.T) {
	c := mustNYSE(t)
	// Fri 2025-01-17 -> next session skips the weekend and MLK Monday to Tue 21.
	next, ok := c.NextSession(Date{2025, time.January, 17})
	if !ok || !next.Date.Equal(Date{2025, time.January, 21}) {
		t.Errorf("NextSession after 2025-01-17 = %v (ok=%v), want 2025-01-21", next.Date, ok)
	}
	// Tue 2025-01-21 -> previous session skips MLK Monday and weekend to Fri 17.
	prev, ok := c.PrevSession(Date{2025, time.January, 21})
	if !ok || !prev.Date.Equal(Date{2025, time.January, 17}) {
		t.Errorf("PrevSession before 2025-01-21 = %v (ok=%v), want 2025-01-17", prev.Date, ok)
	}
}
