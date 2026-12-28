package tray

import (
	"fmt"
	"strconv"
	"time"

	"github.com/RyanDBurke/tray-young/internal/games"
	"github.com/RyanDBurke/tray-young/internal/refresh"
)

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

// popupRows is what the popup says: today's part, and last night's games, which
// go below it. s is nil until the first refresh is done. teams are the
// user's. Their games come first in both.
func popupRows(s *refresh.Scores, now time.Time, clock func(time.Time) string, teams []string) (today, lastNight []row) {
	if s == nil {
		return []row{{text: "Getting scores…"}}, nil
	}
	say := func(text string) { today = append(today, row{text: text}) }
	showLastNight := games.ShowLastNight(s.Today, now)

	// What's wrong comes first, so that old scores aren't taken for new ones.
	switch {
	case !s.TodayKnown:
		say("Can't get today's games")
	case s.Err != nil && s.Updated.IsZero():
		say("Can't get last night's games")
	case s.Err != nil:
		say("Scores from " + clock(s.Updated))
	}
	skipped := s.TodaySkipped
	if showLastNight {
		skipped += s.LastNightSkipped
	}
	switch {
	case skipped == 1:
		say("1 game couldn't be read")
	case skipped > 1:
		say(fmt.Sprintf("%d games couldn't be read", skipped))
	}

	if s.TodayKnown && len(s.Today) == 0 {
		say("No games today")
	}
	for _, g := range games.Sorted(s.Today, teams) {
		today = append(today, gameRow(g, clock, teams))
	}
	if showLastNight {
		for _, g := range games.Sorted(s.LastNight, teams) {
			r := gameRow(g, clock, teams)
			r.dim = true
			lastNight = append(lastNight, r)
		}
	}
	return today, lastNight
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

// joinRows puts the two parts of the popup together, with a heading above last
// night's. There's room for most rows, or for mostTight if they're closer
// together. If it still doesn't fit, last night's list is cut short. Today's
// never is.
func joinRows(today, lastNight []row, most, mostTight int) (rows []row, tight bool) {
	rows = append(rows, today...)
	if len(lastNight) == 0 {
		return rows, len(rows) > most
	}
	heading := row{text: "Last night", dim: true}
	if all := len(today) + 1 + len(lastNight); all <= mostTight {
		return append(append(rows, heading), lastNight...), all > most
	}
	shown := mostTight - len(today) - 2 // the heading and "+N more" take a row each
	if shown < 0 {
		return rows, len(rows) > most
	}
	rows = append(append(rows, heading), lastNight[:shown]...)
	return append(rows, row{text: fmt.Sprintf("+%d more", len(lastNight)-shown), dim: true}), true
}
