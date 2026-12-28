package games

import (
	"slices"
	"testing"
	"time"
)

func TestClockText(t *testing.T) {
	evening := utc("2026-12-29T00:30:00Z")
	tests := []struct {
		name   string
		at     time.Time
		zone   string
		hour24 bool
		want   string
	}{
		{"12-hour", evening, "America/New_York", false, "7:30 PM"},
		{"24-hour", evening, "America/New_York", true, "19:30"},
		{"another US zone", evening, "America/Los_Angeles", false, "4:30 PM"},
		{"after midnight abroad, 12-hour", evening, "Europe/London", false, "12:30 AM"},
		{"after midnight abroad, 24-hour", evening, "Europe/London", true, "00:30"},
		{"not a whole hour from UTC", evening, "Asia/Kolkata", true, "06:00"},
		// The US changes its clocks three weeks before the UK, so London is
		// four hours ahead of New York here, not five.
		{"US on summer time, UK not yet", utc("2026-03-15T19:30:00Z"), "Europe/London", true, "19:30"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ClockText(tt.at, mustLoadLocation(tt.zone), tt.hour24); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStatusText(t *testing.T) {
	tip := utc("2026-12-29T00:30:00Z")
	tests := []struct {
		game Game
		want string
	}{
		{Game{State: Live, Period: 3, Clock: "4:44"}, "Q3 4:44"},
		{Game{State: Live, Period: 4, Clock: "32.1"}, "Q4 32.1"},
		{Game{State: Live, Period: 1, Clock: "0.0"}, "End Q1"},
		{Game{State: Live, Period: 2, Clock: "0.0", Halftime: true}, "Halftime"},
		{Game{State: Live, Period: 5, Clock: "2:10"}, "OT 2:10"},
		{Game{State: Live, Period: 6, Clock: "1:05"}, "2OT 1:05"},
		{Game{State: Live, Period: 2}, "Q2"},
		{Game{State: Live, Clock: "12:00"}, "Live"},
		{Game{State: Final, Period: 4}, "Final"},
		{Game{State: Final}, "Final"},
		{Game{State: Final, Period: 5}, "Final/OT"},
		{Game{State: Final, Period: 7}, "Final/3OT"},
		{Game{State: Upcoming, Tipoff: tip}, "00:30"},
		{Game{State: Upcoming, Tipoff: tip, TipoffTBD: true}, "TBD"},
		{Game{State: Postponed, Tipoff: tip}, "Postponed"},
		{Game{State: Canceled, Tipoff: tip}, "Canceled"},
	}
	clock := func(at time.Time) string { return ClockText(at, time.UTC, true) }
	for _, tt := range tests {
		if got := tt.game.StatusText(clock); got != tt.want {
			t.Errorf("%+v: got %q, want %q", tt.game, got, tt.want)
		}
	}
}

func TestSorted(t *testing.T) {
	early, late := utc("2026-12-29T00:00:00Z"), utc("2026-12-29T03:00:00Z")
	game := func(name string, s State, tip time.Time) Game {
		return Game{Home: Team{Abbr: name}, State: s, Tipoff: tip}
	}
	tbd := game("tbd", Upcoming, early)
	tbd.TipoffTBD = true
	list := []Game{
		game("canceled", Canceled, early), game("postponed", Postponed, early),
		game("final", Final, early), tbd, game("late", Upcoming, late), game("early", Upcoming, early),
		game("late live", Live, late), game("live 1", Live, early), game("live 2", Live, early),
	}
	before := slices.Clone(list)
	usual := []string{"live 1", "live 2", "late live", "early", "late", "tbd", "final", "postponed", "canceled"}
	// A team's game comes first in any state, and the rest stay in order.
	for _, team := range append([]string{"not playing"}, usual...) {
		want := usual
		if i := slices.Index(usual, team); i >= 0 {
			want = append([]string{team}, slices.Delete(slices.Clone(usual), i, i+1)...)
		}
		var got []string
		for _, g := range Sorted(list, []string{team}) {
			got = append(got, g.Home.Abbr)
		}
		if !slices.Equal(got, want) {
			t.Errorf("team %q:\ngot  %q\nwant %q", team, got, want)
		}
	}
	// More teams' games keep the usual order, whatever order the teams are in.
	var got []string
	for _, g := range Sorted(list, []string{"postponed", "late", "live 2"}) {
		got = append(got, g.Home.Abbr)
	}
	if want := []string{"live 2", "late", "postponed", "live 1", "late live", "early", "tbd", "final", "canceled"}; !slices.Equal(got, want) {
		t.Errorf("three teams:\ngot  %q\nwant %q", got, want)
	}
	if got := Sorted(list, nil)[0].Home.Abbr; got != "live 1" {
		t.Errorf("no teams: got %q first", got)
	}
	if !slices.Equal(list, before) {
		t.Error("changed the list it was given")
	}
}

func TestHasAny(t *testing.T) {
	g := Game{Away: Team{Abbr: "LAL"}, Home: Team{Abbr: "PHX"}}
	tests := []struct {
		teams []string
		want  bool
	}{
		{nil, false}, {[]string{"BOS"}, false}, {[]string{"LAL"}, true}, {[]string{"BOS", "PHX"}, true}, {[]string{"PHX", "LAL"}, true},
	}
	for _, tt := range tests {
		if got := g.HasAny(tt.teams); got != tt.want {
			t.Errorf("%q: got %v, want %v", tt.teams, got, tt.want)
		}
	}
}

func TestOver(t *testing.T) {
	want := map[State]bool{Upcoming: false, Live: false, Final: true, Postponed: true, Canceled: true}
	for state, want := range want {
		if got := (Game{State: state}).Over(); got != want {
			t.Errorf("state %d: got %v, want %v", state, got, want)
		}
	}
}
