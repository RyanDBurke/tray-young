package games

import (
	"slices"
	"time"
	_ "time/tzdata" // builds in the time zone data, which Windows doesn't have
)

// dayStart is the hour, Eastern, when the app moves on to the next day's
// games. It's not midnight because West Coast games run past that.
const dayStart = 3

var eastern = mustLoadLocation("America/New_York")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err) // can't happen while time/tzdata is imported
	}
	return loc
}

// Day returns the date whose games count as today's at now, as midnight
// Eastern. It's the same for every user, wherever they are.
func Day(now time.Time) time.Time {
	now = now.In(eastern)
	y, m, d := now.Date()
	// Compare the hour on the clock. Taking 3 hours off now instead would be
	// an hour out on the two nights a year the clocks change.
	if now.Hour() < dayStart {
		d-- // time.Date turns day 0 into the last day of the month before
	}
	return time.Date(y, m, d, 0, 0, 0, 0, eastern)
}

// NextDay returns when Day next changes, always after now.
func NextDay(now time.Time) time.Time {
	y, m, d := Day(now).Date()
	return time.Date(y, m, d+1, dayStart, 0, 0, 0, eastern)
}

// AnyStarted reports whether any of a day's games has tipped off, or should have
// by now.
func AnyStarted(list []Game, now time.Time) bool {
	return slices.ContainsFunc(list, func(g Game) bool { return g.Started(now) })
}
