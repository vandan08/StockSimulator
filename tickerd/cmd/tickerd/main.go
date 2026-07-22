// Command tickerd is the TickerXI worker: market-data ingest, snapshotting,
// scoring, and settlement. This entry point is a thin harness during M1 (the
// data spine); for now it exercises the trading calendar so the build is
// runnable and the calendar's output is inspectable from the command line.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/vandan08/StockSimulator/tickerd/internal/calendar"
)

func main() {
	cal, err := calendar.NYSE()
	if err != nil {
		fmt.Fprintln(os.Stderr, "tickerd:", err)
		os.Exit(1)
	}

	now := time.Now().In(cal.Location())
	today := calendar.DateOf(now)

	fmt.Println("TickerXI worker — trading calendar check")
	fmt.Printf("Now (ET):        %s\n", now.Format("2006-01-02 15:04 MST"))

	if s, ok := cal.Session(today); ok {
		kind := "full session"
		if s.HalfDay {
			kind = "half-day (early close)"
		}
		fmt.Printf("Today:           open — %s, %s → %s\n", kind,
			s.Open.Format("15:04"), s.Close.Format("15:04 MST"))
	} else {
		reason := "weekend"
		if cal.IsHoliday(today) {
			reason = "market holiday"
		}
		fmt.Printf("Today:           closed (%s)\n", reason)
		if n, ok := cal.NextSession(today); ok {
			fmt.Printf("Next session:    %s, opens %s\n", n.Date, n.Open.Format("15:04 MST"))
		}
	}

	if lock, settle, ok := cal.ContestWindow(today); ok {
		fmt.Printf("This week:       lock %s → settle %s\n",
			lock.Format("Mon 2006-01-02 15:04"), settle.Format("Mon 2006-01-02 15:04 MST"))
	}
}
