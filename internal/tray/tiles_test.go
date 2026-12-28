package tray

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyanDBurke/tray-young/internal/games"
	"github.com/RyanDBurke/tray-young/internal/refresh"
)

// lines is what a view says, for comparing: the message, the text for no games,
// then a line for each tile. A game starts with a star if it's of the user's
// teams, then # if it's live or o if it's upcoming. The team that leads has an
// arrow, and dimmed ones are in parentheses.
func lines(v view) (out []string) {
	for _, text := range []string{v.message, v.empty} {
		if text != "" {
			out = append(out, text)
		}
	}
	for _, t := range v.tiles {
		if t.more != "" {
			out = append(out, t.more)
			continue
		}
		s := map[tileKind]string{liveTile: "#", upcomingTile: "o"}[t.kind]
		if t.mine {
			s = "*" + s
		}
		for _, team := range t.sides {
			text := strings.TrimSpace(team.team + " " + team.score)
			if team.leads {
				text += "<"
			}
			if team.dim {
				text = "(" + text + ")"
			}
			s += text + " "
		}
		out = append(out, strings.TrimSpace(s+t.status+" "+t.network))
	}
	return out
}

func TestPopupView(t *testing.T) {
	now := time.Date(2026, time.December, 28, 20, 0, 0, 0, time.UTC)
	game := func(away, home string, g games.Game) games.Game {
		g.Away.Abbr, g.Home.Abbr = away, home
		if g.Tipoff.IsZero() {
			g.Tipoff = now.Add(time.Hour)
		}
		return g
	}
	live := game("LAL", "PHX", games.Game{State: games.Live, Network: "NBC", AwayScore: 88, HomeScore: 91, Period: 3, Clock: "4:44"})
	later := game("DEN", "UTA", games.Game{State: games.Upcoming, Network: "League Pass"})
	final := game("OKC", "HOU", games.Game{State: games.Final, Network: "ESPN", AwayScore: 119, HomeScore: 102, Period: 4})
	tied := game("LAL", "PHX", games.Game{State: games.Live, AwayScore: 50, HomeScore: 50, Halftime: true})
	off := game("MIA", "BOS", games.Game{State: games.Postponed})
	canceled := game("MIA", "BOS", games.Game{State: games.Canceled, Network: "NBC"})
	known := func(list ...games.Game) refresh.Day {
		return refresh.Day{Known: true, Games: list, Updated: now}
	}
	with := func(d refresh.Day, change func(*refresh.Day)) refresh.Day {
		change(&d)
		return d
	}
	fail := func(d *refresh.Day) { d.Err = errors.New("offline") }
	skip := func(n int) func(*refresh.Day) { return func(d *refresh.Day) { d.Skipped = n } }
	const (
		liveGame  = "#(LAL 88) PHX 91< Q3 4:44 NBC"
		laterGame = "oDEN UTA 9:00 PM League Pass"
		finalGame = "OKC 119< (HOU 102) Final"
		offGame   = "(MIA) (BOS) Postponed"
	)

	tests := []struct {
		name  string
		day   whichDay
		d     refresh.Day
		teams []string
		want  []string
	}{
		{"a busy night", today, known(off, final, later, live), nil, []string{liveGame, laterGame, finalGame, offGame}},
		{"a tie", today, known(tied), nil, []string{"#LAL 50 PHX 50 Halftime"}},
		{"canceled", today, known(canceled), nil, []string{"(MIA) (BOS) Canceled"}},
		{"yesterday", yesterday, known(final, off), nil, []string{finalGame, offGame}},
		{"tomorrow", tomorrow, known(later), nil, []string{laterGame}},

		{"none yesterday", yesterday, known(), nil, []string{"No games yesterday"}},
		{"none today", today, known(), nil, []string{"No games today"}},
		{"none tomorrow", tomorrow, known(), nil, []string{"No games tomorrow"}},

		{"loading yesterday", yesterday, refresh.Day{}, nil, []string{"Getting yesterday's games…"}},
		{"loading today", today, refresh.Day{}, nil, []string{"Getting today's games…"}},
		{"loading tomorrow", tomorrow, refresh.Day{}, nil, []string{"Getting tomorrow's games…"}},

		{"yesterday failed", yesterday, with(refresh.Day{}, fail), nil, []string{"Can't get yesterday's games"}},
		{"today failed", today, with(refresh.Day{}, fail), nil, []string{"Can't get today's games"}},
		{"tomorrow failed", tomorrow, with(refresh.Day{}, fail), nil, []string{"Can't get tomorrow's games"}},

		{"yesterday is old", yesterday, with(known(final), fail), nil, []string{"Scores from 8:00 PM", finalGame}},
		{"today is old", today, with(known(live), fail), nil, []string{"Scores from 8:00 PM", liveGame}},
		{"tomorrow is old", tomorrow, with(known(later), fail), nil, []string{"Schedule from 8:00 PM", laterGame}},

		{"one couldn't be read", today, with(known(live), skip(1)), nil, []string{"1 game couldn't be read", liveGame}},
		{"more couldn't be read", yesterday, with(known(final), skip(2)), nil, []string{"2 games couldn't be read", finalGame}},
		{"old, and one couldn't be read", today, with(with(known(live), fail), skip(1)), nil,
			[]string{"Scores from 8:00 PM. 1 game couldn't be read", liveGame}},
		{"old, with no games", today, with(known(), fail), nil, []string{"Scores from 8:00 PM", "No games today"}},

		// The user's teams come first, below what's wrong.
		{"one team", today, with(known(off, final, later, live), fail), []string{"HOU"},
			[]string{"Scores from 8:00 PM", "*" + finalGame, liveGame, laterGame, offGame}},
		{"three teams", today, known(off, final, later, live), []string{"BOS", "HOU", "UTA"},
			[]string{"*" + laterGame, "*" + finalGame, "*" + offGame, liveGame}},
		{"both teams of a game", today, known(final, live), []string{"LAL", "PHX"}, []string{"*" + liveGame, finalGame}},
		{"a team yesterday", yesterday, known(final, off), []string{"MIA"}, []string{"*" + offGame, finalGame}},
		{"a team tomorrow", tomorrow, known(off, later), []string{"BOS"}, []string{"*" + offGame, laterGame}},
		{"a team that isn't playing", today, known(live), []string{"SAS"}, []string{liveGame}},
	}
	clock := func(t time.Time) string { return games.ClockText(t, time.UTC, false) }
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lines(popupView(tt.d, tt.day, clock, tt.teams)); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestScoresOf(t *testing.T) {
	s := &refresh.Scores{Yesterday: refresh.Day{Skipped: 1}, Today: refresh.Day{Skipped: 2}, Tomorrow: refresh.Day{Skipped: 3}}
	for day, want := range map[whichDay]int{yesterday: 1, today: 2, tomorrow: 3} {
		if got := scoresOf(s, day).Skipped; got != want {
			t.Errorf("%s: got day %d, want %d", dayNames[day], got, want)
		}
		if !scoresOf(nil, day).Loading() {
			t.Errorf("%s isn't loading before the first scores", dayNames[day])
		}
	}
}

func TestCutTiles(t *testing.T) {
	list := func(count, mine int) (tiles []tile) {
		for i := range count {
			tiles = append(tiles, tile{status: string(rune('a' + i)), mine: i < mine})
		}
		return tiles
	}
	tests := []struct {
		count, mine, rows int
		shown             int // before "+N more"
		more              string
	}{
		{15, 0, 8, 15, ""},
		{15, 1, 8, 15, ""}, // the first one is a whole row
		{15, 2, 8, 15, ""},
		{15, 15, 8, 15, ""},
		{4, 0, 2, 4, ""},
		{4, 1, 2, 2, "+2 more"},
		{5, 0, 2, 3, "+2 more"},
		{5, 3, 2, 3, "+2 more"},
		{0, 0, 2, 0, ""},
	}
	for _, tt := range tests {
		tiles := list(tt.count, tt.mine)
		before := slices.Clone(tiles)
		got := cutTiles(tiles, tt.rows)
		more := ""
		if n := len(got); n > 0 && got[n-1].more != "" {
			more = got[n-1].more
			got = got[:n-1]
		}
		if !slices.Equal(got, before[:tt.shown]) || more != tt.more {
			t.Errorf("%d tiles, %d of the user's, in %d rows: got %d and %q, want %d and %q",
				tt.count, tt.mine, tt.rows, len(got), more, tt.shown, tt.more)
		}
		if !slices.Equal(tiles, before) {
			t.Error("the list it was given has changed")
		}
	}
}
