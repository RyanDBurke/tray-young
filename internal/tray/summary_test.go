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

func TestSummary(t *testing.T) {
	now := time.Date(2026, time.December, 28, 20, 0, 0, 0, time.UTC)
	list := func(states ...games.State) (l []games.Game) {
		for _, s := range states {
			l = append(l, games.Game{State: s, Tipoff: now.Add(time.Hour)})
		}
		return l
	}
	const up, live, final = games.Upcoming, games.Live, games.Final
	offline := errors.New("offline")

	tests := []struct {
		name   string
		scores refresh.Scores
		on     bool
		want   string
	}{
		{"a busy night", refresh.Scores{TodayKnown: true, Today: list(up, live, final, up, live)}, true, "2 live, 1 final, 2 later"},
		{"all later", refresh.Scores{TodayKnown: true, Today: list(up, up)}, false, "2 later"},
		{"all final", refresh.Scores{TodayKnown: true, Today: list(final)}, false, "1 final"},
		{"called off", refresh.Scores{TodayKnown: true, Today: list(up, games.Postponed, games.Canceled)}, false, "1 later, 1 postponed, 1 canceled"},
		{"no games", refresh.Scores{TodayKnown: true}, false, "No games today"},
		{"last night's are over", refresh.Scores{TodayKnown: true, Today: list(up), LastNight: list(final)}, false, "1 later"},
		{"last night's still going", refresh.Scores{TodayKnown: true, Today: list(up), LastNight: list(live, final)}, true, "1 live from last night, 1 later"},
		{"last night's still going, none today", refresh.Scores{TodayKnown: true, LastNight: list(live)}, true, "1 live from last night, no games today"},
		{"last night's no longer shown", refresh.Scores{TodayKnown: true, Today: list(final), LastNight: list(live)}, false, "1 final"},
		{"out of date", refresh.Scores{TodayKnown: true, Today: list(live), Err: offline, Updated: now}, true, "1 live (as of 8:00 PM)"},
		{"only today's ever loaded", refresh.Scores{TodayKnown: true, Today: list(up), Err: offline}, false, "1 later"},
		{"never worked", refresh.Scores{Err: offline}, false, "Can't get today's games"},
	}
	clock := func(t time.Time) string { return games.ClockText(t, time.UTC, false) }
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := summary(tt.scores, now, clock, nil); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if got := gamesOn(tt.scores, now); got != tt.on {
				t.Errorf("games on: got %v, want %v", got, tt.on)
			}
		})
	}
}

func TestSummaryTeams(t *testing.T) {
	now := time.Date(2026, time.December, 28, 20, 0, 0, 0, time.UTC)
	clock := func(t time.Time) string { return games.ClockText(t, time.UTC, false) }
	game := func(g games.Game) games.Game {
		g.Away.Abbr, g.Home.Abbr, g.Tipoff = "LAL", "PHX", now.Add(time.Hour)
		return g
	}
	other := games.Game{Away: games.Team{Abbr: "DEN"}, Home: games.Team{Abbr: "UTA"}, State: games.Upcoming, Tipoff: now}
	tests := []struct {
		name, team string
		game       games.Game
		want       string
	}{
		{"live, away", "LAL", game(games.Game{State: games.Live, AwayScore: 88, HomeScore: 91, Period: 3, Clock: "4:44"}), "LAL 88, PHX 91, Q3 4:44. 1 live, 1 later"},
		{"final, home", "PHX", game(games.Game{State: games.Final, AwayScore: 119, HomeScore: 102, Period: 5}), "LAL 119, PHX 102, Final/OT. 1 final, 1 later"},
		{"later", "PHX", game(games.Game{State: games.Upcoming}), "LAL at PHX, 9:00 PM. 2 later"},
		{"no time yet", "PHX", game(games.Game{State: games.Upcoming, TipoffTBD: true}), "LAL at PHX, TBD. 2 later"},
		{"postponed", "LAL", game(games.Game{State: games.Postponed}), "LAL at PHX, Postponed. 1 later, 1 postponed"},
		{"not playing", "BOS", game(games.Game{State: games.Final}), "1 final, 1 later"},
	}
	for _, tt := range tests {
		s := refresh.Scores{TodayKnown: true, Today: []games.Game{other, tt.game}}
		if got := summary(s, now, clock, []string{tt.team}); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}

	if got := summary(refresh.Scores{Err: errors.New("offline")}, now, clock, []string{"LAL"}); got != "Can't get today's games" {
		t.Errorf("today's games aren't known: got %q", got)
	}

	// With more teams, the usual order, and a game between two of them once.
	s := refresh.Scores{TodayKnown: true, Today: []games.Game{other, game(games.Game{State: games.Live, AwayScore: 88, HomeScore: 91, Period: 3, Clock: "4:44"})}}
	if got, want := summary(s, now, clock, []string{"DEN", "LAL", "PHX"}), "LAL 88, PHX 91, Q3 4:44. DEN at UTA, 8:00 PM. 1 live, 1 later"; got != want {
		t.Errorf("three teams: got %q, want %q", got, want)
	}
}

// Windows cuts the text off after 127 characters, so games that don't fit are
// left out, and the counts always stay.
func TestSummaryFits(t *testing.T) {
	now := time.Date(2026, time.December, 28, 20, 0, 0, 0, time.UTC)
	clock := func(t time.Time) string { return games.ClockText(t, time.UTC, false) }
	var all []string
	var list []games.Game
	for i := 0; i < len(games.Teams); i += 2 {
		away, home := games.Teams[i].Team, games.Teams[i+1].Team
		all = append(all, away.Abbr)
		list = append(list, games.Game{Away: away, Home: home, State: games.Live, AwayScore: 100, HomeScore: 100, Period: 4, Clock: "12:00"})
	}
	usual := refresh.Scores{TodayKnown: true, Today: list}
	if got, want := summary(usual, now, clock, all), "ATL 100, BOS 100, Q4 12:00. BKN 100, CHA 100, Q4 12:00. CHI 100, CLE 100, Q4 12:00. DAL 100, DEN 100, Q4 12:00. 15 live"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	// Longer than any real one: 10 games in every state, and old scores. One
	// game still fits.
	worst := refresh.Scores{TodayKnown: true, Err: errors.New("offline"), Updated: now.Add(2 * time.Hour), Today: list[:10]}
	for _, state := range []games.State{games.Upcoming, games.Final, games.Postponed, games.Canceled} {
		worst.Today = append(worst.Today, slices.Repeat([]games.Game{{State: state}}, 10)...)
	}
	got := summary(worst, now, clock, all)
	if len(got) > 127 || !strings.HasPrefix(got, "ATL 100, ") || !strings.HasSuffix(got, "10 canceled (as of 10:00 PM)") {
		t.Errorf("%d characters: %q", len(got), got)
	}
}
