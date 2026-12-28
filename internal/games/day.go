package games

import (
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
// Eastern. It's the same for every user, wherever they are. Last night's games
// are the ones on the date before, Day(now).AddDate(0, 0, -1).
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

// ShowLastNight reports whether to still show last night's games, given
// today's. They stay until today's first tip-off, or until the day changes if
// there are no games today.
func ShowLastNight(today []Game, now time.Time) bool {
	for _, g := range today {
		switch g.State {
		case Live, Final:
			return false
		case Upcoming:
			// The feed can take a few minutes to mark a game as live, so go
			// by the time too.
			if !g.TipoffTBD && !now.Before(g.Tipoff) {
				return false
			}
		}
	}
	return true
}
