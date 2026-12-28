package tray

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/RyanDBurke/tray-young/internal/games"
	"github.com/RyanDBurke/tray-young/internal/refresh"
)

// whichDay is one of the days the popup can show.
type whichDay int

const (
	yesterday whichDay = iota
	today
	tomorrow
	dayCount
)

// dayNames is what the popup's day selector says.
var dayNames = [dayCount]string{"Yesterday", "Today", "Tomorrow"}

// scoresOf returns one day of s, which is nil until the first scores arrive.
func scoresOf(s *refresh.Scores, day whichDay) refresh.Day {
	switch {
	case s == nil:
		return refresh.Day{} // still loading
	case day == yesterday:
		return s.Yesterday
	case day == tomorrow:
		return s.Tomorrow
	}
	return s.Today
}

// The popup's columns.
const (
	colAway = iota
	colAwayScore
	colHome
	colHomeScore
	colStatus
	columns
)

// row is one line of the popup: a game, or a line of text.
type row struct {
	text  string // if set, the line is only this
	cells [columns]string
	dim   bool
	mine  bool // one of the user's teams is playing
}

// popupRows is what the popup says about a day, given what's known about it.
// teams are the user's. Their games come first.
func popupRows(d refresh.Day, day whichDay, clock func(time.Time) string, teams []string) (rows []row) {
	say := func(format string, args ...any) { rows = append(rows, row{text: fmt.Sprintf(format, args...)}) }
	name := strings.ToLower(dayNames[day])

	// What's wrong comes first, so that old scores aren't taken for new ones.
	switch {
	case d.Loading():
		say("Getting %s's games…", name)
	case !d.Known:
		say("Can't get %s's games", name)
	case d.Err != nil && day == tomorrow:
		say("Schedule from %s", clock(d.Updated))
	case d.Err != nil:
		say("Scores from %s", clock(d.Updated))
	}
	switch {
	case d.Skipped == 1:
		say("1 game couldn't be read")
	case d.Skipped > 1:
		say("%d games couldn't be read", d.Skipped)
	}

	if d.Known && len(d.Games) == 0 {
		say("No games %s", name)
	}
	for _, g := range games.Sorted(d.Games, teams) {
		rows = append(rows, gameRow(g, clock, teams))
	}
	return rows
}

func gameRow(g games.Game, clock func(time.Time) string, teams []string) row {
	r := row{mine: g.HasAny(teams)}
	r.cells[colAway], r.cells[colHome] = g.Away.Abbr, g.Home.Abbr
	if g.State == games.Live || g.State == games.Final {
		r.cells[colAwayScore], r.cells[colHomeScore] = strconv.Itoa(g.AwayScore), strconv.Itoa(g.HomeScore)
	}
	r.cells[colStatus] = g.StatusText(clock)
	return r
}

// cutRows shortens a list that there's no room for, which takes a small screen
// with a high scaling. There's room for most rows.
func cutRows(rows []row, most int) []row {
	if len(rows) <= most {
		return rows
	}
	shown := max(most-1, 0) // "+N more" takes a row
	return append(rows[:shown:shown], row{text: fmt.Sprintf("+%d more", len(rows)-shown), dim: true})
}
