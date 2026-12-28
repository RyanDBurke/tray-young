package tray

import (
	"fmt"
	"slices"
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

// view is what the popup says about a day.
type view struct {
	message string // what's wrong, above the games
	empty   string // instead of games, if there are none to show
	tiles   []tile
	wide    int // how many of the first tiles have a whole row; see fit
}

func (v view) equal(other view) bool {
	return v.message == other.message && v.empty == other.empty && slices.Equal(v.tiles, other.tiles) && v.wide == other.wide
}

// tile is one game in the popup.
type tile struct {
	kind            tileKind
	mine            bool    // one of the user's teams is playing
	sides           [2]side // away, then home
	status, network string

	more string // if set, the tile only says this
}

// side is a team in a tile.
type side struct {
	team  string
	score string // empty if there's none yet
	leads bool   // or has won
	dim   bool   // it's behind or has lost, or there's no game
}

// tileKind is how a tile looks.
type tileKind int

const (
	overTile     tileKind = iota // faintly outlined: final, postponed or canceled
	upcomingTile                 // outlined
	liveTile                     // filled, with a tag around the clock
)

// popupView is what the popup says about a day, given what's known about it.
// teams are the user's. Their games come first.
func popupView(d refresh.Day, day whichDay, clock func(time.Time) string, teams []string) (v view) {
	name := strings.ToLower(dayNames[day])
	switch {
	case d.Loading():
		v.empty = fmt.Sprintf("Getting %s's games…", name)
	case !d.Known:
		v.empty = fmt.Sprintf("Can't get %s's games", name)
	case len(d.Games) == 0:
		v.empty = "No games " + name
	}

	// These share a line, since a full day leaves no room for two.
	var wrong []string
	switch {
	case !d.Known || d.Err == nil:
	case day == tomorrow:
		wrong = append(wrong, "Schedule from "+clock(d.Updated))
	default:
		wrong = append(wrong, "Scores from "+clock(d.Updated))
	}
	switch {
	case d.Skipped == 1:
		wrong = append(wrong, "1 game couldn't be read")
	case d.Skipped > 1:
		wrong = append(wrong, fmt.Sprintf("%d games couldn't be read", d.Skipped))
	}
	v.message = strings.Join(wrong, ". ")

	for _, g := range games.Sorted(d.Games, teams) {
		v.tiles = append(v.tiles, gameTile(g, clock, teams))
	}
	return v
}

func gameTile(g games.Game, clock func(time.Time) string, teams []string) tile {
	t := tile{mine: g.HasAny(teams), status: g.StatusText(clock)}
	away, home := &t.sides[0], &t.sides[1]
	away.team, home.team = g.Away.Abbr, g.Home.Abbr
	switch g.State {
	case games.Live, games.Final:
		away.score, home.score = strconv.Itoa(g.AwayScore), strconv.Itoa(g.HomeScore)
		away.leads, home.leads = g.AwayScore > g.HomeScore, g.HomeScore > g.AwayScore
		away.dim, home.dim = home.leads, away.leads
	case games.Postponed, games.Canceled:
		away.dim, home.dim = true, true
	}
	switch g.State {
	case games.Live:
		t.kind, t.network = liveTile, g.Network
	case games.Upcoming:
		t.kind, t.network = upcomingTile, g.Network
	}
	return t
}

// fit makes the tiles fit in some rows. Each game of the user's teams, which come
// first, has a row to itself. If that's too much, they're in the two columns like
// the rest, and if that's still too much, the list ends in "+N more".
func (v view) fit(rows int) view {
	v.wide = 0
	for v.wide < len(v.tiles) && v.tiles[v.wide].mine {
		v.wide++
	}
	if rowsOf(len(v.tiles), v.wide) <= rows {
		return v
	}
	v.wide = 0
	if most := 2 * rows; len(v.tiles) > most {
		shown := most - 1 // "+N more" takes a place
		v.tiles = append(v.tiles[:shown:shown], tile{more: fmt.Sprintf("+%d more", len(v.tiles)-shown)})
	}
	return v
}

// rowsOf is how many rows some tiles take, if the first few have one each.
func rowsOf(tiles, wide int) int {
	return wide + (tiles-wide+1)/2
}
