package dates

import (
	"fmt"
	"testing"
	"time"
	_ "time/tzdata" // zones for systems that don't have them, such as Windows
)

func TestNow(t *testing.T) {
	// region now
	now := time.Now().UTC()

	start := time.Now()
	// ... work ...
	elapsed := time.Since(start)
	// endregion
	if now.Location() != time.UTC || elapsed < 0 {
		t.Error(now, elapsed)
	}
}

func Example_parse() {
	// region parse
	at, err := time.Parse(time.RFC3339, "2026-03-01T14:30:00Z")
	if err != nil {
		panic(err)
	}
	day, err := time.Parse("02/01/2006", "01/03/2026")
	if err != nil {
		panic(err)
	}
	// endregion
	fmt.Println(day)

	// region format
	fmt.Println(at.Format(time.RFC3339))         // 2026-03-01T14:30:00Z
	fmt.Println(at.Format("02 Jan 2006, 15:04")) // 01 Mar 2026, 14:30
	// endregion

	// region zone
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	local := at.In(newYork)
	fmt.Println(local.Format("15:04")) // 09:30
	fmt.Println(local.Equal(at))       // true: the same moment
	// endregion

	// region math
	end := at.Add(90 * time.Minute)
	fmt.Println(end.After(at))         // true
	fmt.Println(end.Sub(at))           // 1h30m0s
	fmt.Println(end.Sub(at).Seconds()) // 5400
	// endregion
	fmt.Println(local == at)

	// Output:
	// 2026-03-01 00:00:00 +0000 UTC
	// 2026-03-01T14:30:00Z
	// 01 Mar 2026, 14:30
	// 09:30
	// true
	// true
	// 1h30m0s
	// 5400
	// false
}

func Example_tomorrow() {
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	// region tomorrow
	// Clocks in New York go forward on 8 March 2026.
	today := time.Date(2026, time.March, 7, 9, 0, 0, 0, newYork)

	tomorrow := today.AddDate(0, 0, 1)
	fmt.Println(tomorrow.Format("02 15:04")) // 08 09:00

	later := today.Add(24 * time.Hour)
	fmt.Println(later.Format("02 15:04")) // 08 10:00
	// endregion

	january := time.Date(2026, time.January, 31, 0, 0, 0, 0, time.UTC)
	fmt.Println(january.AddDate(0, 1, 0).Format(time.DateOnly))

	// Output:
	// 08 09:00
	// 08 10:00
	// 2026-03-03
}
