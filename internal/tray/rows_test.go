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

// lines is the rows as text, for comparing. Dimmed ones are in parentheses, and
// those of the user's teams start with a star.
func lines(rows []row) (out []string) {
	for _, r := range rows {
		s := r.text
		if s == "" {
			s = strings.Join(r.cells[:], "|")
		}
		if r.mine {
			s = star + s
		}
		if r.dim {
			s = "(" + s + ")"
		}
		out = append(out, s)
	}
	return out
}

func TestPopupRows(t *testing.T) {
	now := time.Date(2026, time.December, 28, 20, 0, 0, 0, time.UTC)
	game := func(away, home string, g games.Game) games.Game {
		g.Away.Abbr, g.Home.Abbr = away, home
		if g.Tipoff.IsZero() {
			g.Tipoff = now.Add(time.Hour)
		}
		return g
	}
	live := game("LAL", "PHX", games.Game{State: games.Live, AwayScore: 88, HomeScore: 91, Period: 3, Clock: "4:44"})
	later := game("DEN", "UTA", games.Game{State: games.Upcoming})
	final := game("OKC", "HOU", games.Game{State: games.Final, AwayScore: 119, HomeScore: 102, Period: 4})
	off := game("MIA", "BOS", games.Game{State: games.Postponed})
	known := func(list ...games.Game) refresh.Day {
		return refresh.Day{Known: true, Games: list, Updated: now}
	}
	with := func(d refresh.Day, change func(*refresh.Day)) refresh.Day {
		change(&d)
		return d
	}
	fail := func(d *refresh.Day) { d.Err = errors.New("offline") }
	skip := func(n int) func(*refresh.Day) { return func(d *refresh.Day) { d.Skipped = n } }
	const liveRow, laterRow, finalRow, offRow = "LAL|88|PHX|91|Q3 4:44", "DEN||UTA||9:00 PM", "OKC|119|HOU|102|Final", "MIA||BOS||Postponed"

	tests := []struct {
		name  string
		day   whichDay
		d     refresh.Day
		teams []string
		want  []string
	}{
		{"a busy night", today, known(off, final, later, live), nil, []string{liveRow, laterRow, finalRow, offRow}},
		{"yesterday", yesterday, known(final, off), nil, []string{finalRow, offRow}},
		{"tomorrow", tomorrow, known(later), nil, []string{laterRow}},

		{"none yesterday", yesterday, known(), nil, []string{"No games yesterday"}},
		{"none today", today, known(), nil, []string{"No games today"}},
		{"none tomorrow", tomorrow, known(), nil, []string{"No games tomorrow"}},

		{"loading yesterday", yesterday, refresh.Day{}, nil, []string{"Getting yesterday's games…"}},
		{"loading today", today, refresh.Day{}, nil, []string{"Getting today's games…"}},
		{"loading tomorrow", tomorrow, refresh.Day{}, nil, []string{"Getting tomorrow's games…"}},

		{"yesterday failed", yesterday, with(refresh.Day{}, fail), nil, []string{"Can't get yesterday's games"}},
		{"today failed", today, with(refresh.Day{}, fail), nil, []string{"Can't get today's games"}},
		{"tomorrow failed", tomorrow, with(refresh.Day{}, fail), nil, []string{"Can't get tomorrow's games"}},

		{"yesterday is old", yesterday, with(known(final), fail), nil, []string{"Scores from 8:00 PM", finalRow}},
		{"today is old", today, with(known(live), fail), nil, []string{"Scores from 8:00 PM", liveRow}},
		{"tomorrow is old", tomorrow, with(known(later), fail), nil, []string{"Schedule from 8:00 PM", laterRow}},

		{"one couldn't be read", today, with(known(live), skip(1)), nil, []string{"1 game couldn't be read", liveRow}},
		{"more couldn't be read", yesterday, with(known(final), skip(2)), nil, []string{"2 games couldn't be read", finalRow}},

		// The user's teams come first, below what's wrong.
		{"one team", today, with(known(off, final, later, live), fail), []string{"HOU"},
			[]string{"Scores from 8:00 PM", star + finalRow, liveRow, laterRow, offRow}},
		{"three teams", today, known(off, final, later, live), []string{"BOS", "HOU", "UTA"},
			[]string{star + laterRow, star + finalRow, star + offRow, liveRow}},
		{"both teams of a game", today, known(final, live), []string{"LAL", "PHX"}, []string{star + liveRow, finalRow}},
		{"a team yesterday", yesterday, known(final, off), []string{"MIA"}, []string{star + offRow, finalRow}},
		{"a team tomorrow", tomorrow, known(off, later), []string{"BOS"}, []string{star + offRow, laterRow}},
		{"a team that isn't playing", today, known(live), []string{"SAS"}, []string{liveRow}},
	}
	clock := func(t time.Time) string { return games.ClockText(t, time.UTC, false) }
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lines(popupRows(tt.d, tt.day, clock, tt.teams)); !slices.Equal(got, tt.want) {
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

func TestCutRows(t *testing.T) {
	rows := []row{{text: "a"}, {text: "b"}, {text: "c"}, {text: "d"}}
	for most, want := range map[int][]string{
		5: {"a", "b", "c", "d"},
		4: {"a", "b", "c", "d"},
		3: {"a", "b", "(+2 more)"},
		1: {"(+4 more)"},
	} {
		if got := lines(cutRows(rows, most)); !slices.Equal(got, want) {
			t.Errorf("room for %d: got %q, want %q", most, got, want)
		}
	}
	if rows[2].text != "c" {
		t.Error("the list it was given has changed")
	}
}
