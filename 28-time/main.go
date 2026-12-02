package main

import (
	"fmt"
	"log"
	"time"
	_ "time/tzdata" // embeds the time zone database, for machines that lack one
)

func main() {
	durations()
	formatting()
	zones()

	// Pass "now" in, so Age gives the same answer in a test next year.
	birth := time.Date(2000, time.March, 10, 0, 0, 0, 0, time.UTC)
	today := time.Date(2024, time.March, 9, 0, 0, 0, 0, time.UTC)
	fmt.Println("age the day before the birthday:", Age(birth, today)) // 23
}

func durations() {
	// A Duration counts nanoseconds. Multiply the unit constants to build one.
	d := 90 * time.Minute
	fmt.Println(d, "=", d.Hours(), "hours") // 1h30m0s = 1.5 hours

	timeout, err := time.ParseDuration("1m30s")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("parsed:", timeout.Seconds(), "seconds")

	// Add and Sub work with durations. AddDate works in calendar units.
	start := time.Date(2024, time.January, 31, 9, 0, 0, 0, time.UTC)
	fmt.Println("plus 2h:", start.Add(2*time.Hour).Format(time.Kitchen))
	fmt.Println("plus 1 month:", start.AddDate(0, 1, 0).Format(time.DateOnly)) // March 2: Feb 31 normalizes

	// time.Since measures elapsed time with the monotonic clock, so clock changes do not affect it.
	t0 := time.Now()
	time.Sleep(20 * time.Millisecond)
	fmt.Println("elapsed:", time.Since(t0).Round(time.Millisecond))
}

func formatting() {
	t := time.Date(2024, time.March, 9, 14, 5, 0, 0, time.UTC)

	// Layouts spell out one reference time: Mon Jan 2 15:04:05 MST 2006.
	fmt.Println(t.Format("2006-01-02"))        // 2024-03-09
	fmt.Println(t.Format("02/01/2006 15:04"))  // 09/03/2024 14:05
	fmt.Println(t.Format("Monday, January 2")) // Saturday, March 9
	fmt.Println(t.Format(time.RFC3339))        // 2024-03-09T14:05:00Z

	// A common bug: "YYYY-MM-DD" is not a layout. Go prints those letters as they are.
	fmt.Println(t.Format("YYYY-MM-DD")) // YYYY-MM-DD

	// Parse uses the same layouts. Without zone information the result is UTC.
	christmas, err := time.Parse("02/01/2006", "25/12/2024")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("parsed:", christmas, "| before t?", christmas.Before(t))
}

func zones() {
	saoPaulo, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		log.Fatal(err)
	}
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		log.Fatal(err)
	}

	// One instant, shown in two zones.
	t := time.Date(2024, time.March, 9, 14, 5, 0, 0, time.UTC)
	inSP, inTokyo := t.In(saoPaulo), t.In(tokyo)
	fmt.Println("São Paulo:", inSP.Format("2006-01-02 15:04 MST"))
	fmt.Println("Tokyo:    ", inTokyo.Format("2006-01-02 15:04 MST"))

	// Equal compares instants. == also compares the location, so it says false here.
	fmt.Println("Equal:", inSP.Equal(inTokyo), "| ==:", inSP == inTokyo)

	// ParseInLocation reads a wall-clock time in a given zone.
	meeting, _ := time.ParseInLocation("2006-01-02 15:04", "2024-03-09 10:00", saoPaulo)
	fmt.Println("meeting in UTC:", meeting.UTC().Format(time.DateTime))
}

// Age returns full years between birth and now.
// shortcut: someone born on Feb 29 turns a year older on Mar 1 in non-leap years.
func Age(birth, now time.Time) int {
	years := now.Year() - birth.Year()
	if now.Month() < birth.Month() || (now.Month() == birth.Month() && now.Day() < birth.Day()) {
		years--
	}
	return years
}
