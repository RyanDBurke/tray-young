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
