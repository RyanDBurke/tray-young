// Package games has the Game type the rest of the app works with, whatever
// source the scores come from.
package games

import (
	"cmp"
	"fmt"
	"slices"
	"time"
)

// State is where a game is in its life.
type State int

const (
	Upcoming State = iota // iota numbers these 0, 1, 2, ...
	Live                  // includes halftime and the breaks between quarters
	Final
	Postponed
	Canceled
)

// RegulationPeriods is how many quarters a game has. A Period above it is
// overtime: 5 is the first, 6 the second.
const RegulationPeriods = 4

// Team is one side of a game.
type Team struct {
	Abbr string // the usual 3 letters, such as "GSW"
	Name string // such as "Golden State Warriors"
}

// LeaguePass is a Game's Network when it isn't on national TV and the NBA's own
// service has it.
const LeaguePass = "League Pass"

// Game is one game, as of the last time it was fetched.
type Game struct {
	Away, Home Team
	State      State

	Tipoff    time.Time // in UTC
	TipoffTBD bool      // the day is set but the time isn't, so ignore Tipoff's time

	// Where to watch it: a national network, LeaguePass, or empty if neither is
	// known. A game on more than one has them all, as in "ABC/ESPN".
	Network string

	// Only set once a game is Live or Final.
	AwayScore, HomeScore int
	Period               int

	// Only set while a game is Live.
	Clock    string // time left in the period, such as "4:44" or "32.1"
	Halftime bool
}

// Started reports whether the game has tipped off, or should have by now. The
// feed can take a few minutes to mark a game as live, so the time counts too.
func (g Game) Started(now time.Time) bool {
	switch g.State {
	case Live, Final:
		return true
	case Upcoming:
		return !g.TipoffTBD && !now.Before(g.Tipoff)
	}
	return false
}

// Over reports whether nothing more will happen in the game on its date. That
// includes a postponed or canceled one, which never becomes final.
func (g Game) Over() bool {
	return g.State == Final || g.State == Postponed || g.State == Canceled
}

// HasAny reports whether any of the teams is playing in the game, given their
// abbreviations.
func (g Game) HasAny(teams []string) bool {
	return slices.Contains(teams, g.Away.Abbr) || slices.Contains(teams, g.Home.Abbr)
}

// StatusText returns where the game is, in a word or two: "Q3 4:44",
// "Halftime", "Final/OT", or the tip-off time if it hasn't started. clock turns
// a time into what the user reads, such as "7:30 PM".
func (g Game) StatusText(clock func(time.Time) string) string {
	switch g.State {
	case Live:
		switch {
		case g.Halftime:
			return "Halftime"
		case g.Period < 1:
			return "Live"
		case g.Clock == "":
			return periodText(g.Period)
		case g.Clock == "0.0" || g.Clock == "0:00":
			return "End " + periodText(g.Period)
		}
		return periodText(g.Period) + " " + g.Clock
	case Final:
		if g.Period > RegulationPeriods {
			return "Final/" + periodText(g.Period)
		}
		return "Final"
	case Postponed:
		return "Postponed"
	case Canceled:
		return "Canceled"
	}
	if g.TipoffTBD {
		return "TBD"
	}
	return clock(g.Tipoff)
}

// periodText names a period: "Q1" to "Q4", then "OT", "2OT" and so on.
func periodText(period int) string {
	switch ot := period - RegulationPeriods; {
	case ot <= 0:
		return fmt.Sprintf("Q%d", period)
	case ot == 1:
		return "OT"
	default:
		return fmt.Sprintf("%dOT", ot)
	}
}

// Sorted returns the games in the order to show them, leaving list as it is: the
// ones with any of teams first, then the rest. Each part has live games first,
// then upcoming, final, postponed and canceled, by tip-off time. teams has
// abbreviations.
func Sorted(list []Game, teams []string) []Game {
	place := map[State]int{Live: 0, Upcoming: 1, Final: 2, Postponed: 3, Canceled: 4}
	sorted := slices.Clone(list)
	slices.SortStableFunc(sorted, func(a, b Game) int {
		if a.HasAny(teams) != b.HasAny(teams) {
			if a.HasAny(teams) {
				return -1
			}
			return 1
		}
		if c := cmp.Compare(place[a.State], place[b.State]); c != 0 {
			return c
		}
		if a.TipoffTBD != b.TipoffTBD { // the ones without a time go last
			if a.TipoffTBD {
				return 1
			}
			return -1
		}
		return a.Tipoff.Compare(b.Tipoff)
	})
	return sorted
}

// ClockText returns the time of day as the user reads it, in their time zone
// and their 12 or 24-hour format: "7:30 PM" or "19:30".
func ClockText(t time.Time, zone *time.Location, hour24 bool) string {
	if hour24 {
		return t.In(zone).Format("15:04")
	}
	return t.In(zone).Format("3:04 PM")
}
