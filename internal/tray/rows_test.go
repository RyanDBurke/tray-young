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

// lines is the rows as text, for comparing. Dimmed ones are in parentheses.
func lines(rows []row) (out []string) {
	for _, r := range rows {
		s := r.text
		if s == "" {
			s = strings.Join(r.cells[:], "|")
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
	old := game("NYK", "CHI", games.Game{State: games.Final, AwayScore: 110, HomeScore: 104, Period: 5})
	today := func(list ...games.Game) refresh.Scores {
		return refresh.Scores{TodayKnown: true, Today: list, Updated: now}
	}
	with := func(s refresh.Scores, change func(*refresh.Scores)) refresh.Scores {
		change(&s)
		return s
	}
	offline := errors.New("offline")

	tests := []struct {
		name             string
		scores           refresh.Scores
		today, lastNight []string
	}{
		{"a busy night", with(today(off, final, later, live), func(s *refresh.Scores) { s.LastNight = []games.Game{old} }),
			[]string{"LAL|88|PHX|91|Q3 4:44", "DEN||UTA||9:00 PM", "OKC|119|HOU|102|Final", "MIA||BOS||Postponed"}, nil},
		{"before the first tip-off", with(today(later), func(s *refresh.Scores) { s.LastNight = []games.Game{old} }),
			[]string{"DEN||UTA||9:00 PM"}, []string{"(NYK|110|CHI|104|Final/OT)"}},
		{"no games", with(today(), func(s *refresh.Scores) { s.LastNight = []games.Game{old} }),
			[]string{"No games today"}, []string{"(NYK|110|CHI|104|Final/OT)"}},
		{"out of date", with(today(live), func(s *refresh.Scores) { s.Err = offline }),
			[]string{"Scores from 8:00 PM", "LAL|88|PHX|91|Q3 4:44"}, nil},
		{"never worked", refresh.Scores{Err: offline}, []string{"Can't get today's games"}, nil},
		{"today's failed, last night's are known", refresh.Scores{Err: offline, Updated: now, LastNight: []games.Game{old}},
			[]string{"Can't get today's games"}, []string{"(NYK|110|CHI|104|Final/OT)"}},
		{"only last night's failed", refresh.Scores{TodayKnown: true, Today: []games.Game{later}, Err: offline},
			[]string{"Can't get last night's games", "DEN||UTA||9:00 PM"}, nil},
		{"one couldn't be read", with(today(live), func(s *refresh.Scores) { s.TodaySkipped, s.LastNightSkipped = 1, 5 }),
			[]string{"1 game couldn't be read", "LAL|88|PHX|91|Q3 4:44"}, nil},
		{"more couldn't be read", with(today(later), func(s *refresh.Scores) { s.TodaySkipped, s.LastNightSkipped = 1, 1 }),
			[]string{"2 games couldn't be read", "DEN||UTA||9:00 PM"}, nil},
	}
	clock := func(t time.Time) string { return games.ClockText(t, time.UTC, false) }
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotToday, gotLastNight := popupRows(&tt.scores, now, clock)
			if got := lines(gotToday); !slices.Equal(got, tt.today) {
				t.Errorf("today: got %q, want %q", got, tt.today)
			}
			if got := lines(gotLastNight); !slices.Equal(got, tt.lastNight) {
				t.Errorf("last night: got %q, want %q", got, tt.lastNight)
			}
		})
	}

	if got, _ := popupRows(nil, now, clock); !slices.Equal(lines(got), []string{"Getting scores…"}) {
		t.Errorf("before the first refresh: got %q", lines(got))
	}
}

func TestJoinRows(t *testing.T) {
	some := func(text string, n int) []row { return slices.Repeat([]row{{text: text}}, n) }
	tests := []struct {
		name             string
		today, lastNight int
		most, mostTight  int
		want             []string
		tight            bool
	}{
		{"today only", 2, 0, 9, 12, []string{"t", "t"}, false},
		{"both", 2, 2, 9, 12, []string{"t", "t", "(Last night)", "n", "n"}, false},
		{"just fits", 2, 2, 5, 6, []string{"t", "t", "(Last night)", "n", "n"}, false},
		{"tight", 2, 2, 4, 5, []string{"t", "t", "(Last night)", "n", "n"}, true},
		{"cut", 2, 5, 4, 5, []string{"t", "t", "(Last night)", "n", "(+4 more)"}, true},
		{"room for the heading only", 2, 5, 3, 4, []string{"t", "t", "(Last night)", "(+5 more)"}, true},
		{"no room for last night", 2, 5, 2, 3, []string{"t", "t"}, false},
		{"today's are never cut", 4, 5, 1, 2, []string{"t", "t", "t", "t"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, tight := joinRows(some("t", tt.today), some("n", tt.lastNight), tt.most, tt.mostTight)
			if !slices.Equal(lines(got), tt.want) || tight != tt.tight {
				t.Errorf("got %q, tight %v; want %q, tight %v", lines(got), tight, tt.want, tt.tight)
			}
		})
	}
}
