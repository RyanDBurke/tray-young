// Package games has the Game type the rest of the app works with, whatever
// source the scores come from.
package games

import "time"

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
	Abbr string // as the source writes it, such as "GS" or "UTAH"
	Name string // such as "Golden State Warriors"
}

// Game is one game, as of the last time it was fetched.
type Game struct {
	Away, Home Team
	State      State

	Tipoff    time.Time // in UTC
	TipoffTBD bool      // the day is set but the time isn't, so ignore Tipoff's time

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

// TipoffText returns the tip-off time as the user reads it (see ClockText), or
// "TBD".
func (g Game) TipoffText(zone *time.Location, hour24 bool) string {
	if g.TipoffTBD {
		return "TBD"
	}
	return ClockText(g.Tipoff, zone, hour24)
}

// ClockText returns the time of day as the user reads it, in their time zone
// and their 12 or 24-hour format: "7:30 PM" or "19:30".
func ClockText(t time.Time, zone *time.Location, hour24 bool) string {
	if hour24 {
		return t.In(zone).Format("15:04")
	}
	return t.In(zone).Format("3:04 PM")
}
