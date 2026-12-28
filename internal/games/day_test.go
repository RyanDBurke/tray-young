package games

import (
	"testing"
	"time"
)

func utc(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestDay(t *testing.T) {
	tests := []struct{ name, now, want string }{
		{"evening", "2026-12-27T19:30:00-05:00", "2026-12-27"},
		{"just before midnight", "2026-12-27T23:59:59-05:00", "2026-12-27"},
		{"after midnight", "2026-12-28T00:30:00-05:00", "2026-12-27"},
		{"just before 3 AM", "2026-12-28T02:59:59-05:00", "2026-12-27"},
		{"3 AM", "2026-12-28T03:00:00-05:00", "2026-12-28"},
		{"first of the month", "2026-12-01T01:00:00-05:00", "2026-11-30"},
		{"first of the year", "2027-01-01T01:00:00-05:00", "2026-12-31"},

		// March 14, 2027: the clock goes from 1:59 EST to 3:00 EDT.
		{"before the clocks go forward", "2027-03-14T01:59:59-05:00", "2027-03-13"},
		{"as the clocks go forward", "2027-03-14T03:00:00-04:00", "2027-03-14"},

		// November 7, 2027: 1:00 to 1:59 happens twice, first in EDT.
		{"before the clocks go back", "2027-11-07T01:30:00-04:00", "2027-11-06"},
		{"after the clocks go back", "2027-11-07T01:30:00-05:00", "2027-11-06"},
		{"just before 3 AM EST", "2027-11-07T02:59:59-05:00", "2027-11-06"},
		{"3 AM EST", "2027-11-07T03:00:00-05:00", "2027-11-07"},

		// The user's own date makes no difference.
		{"Tokyo, already tomorrow", "2026-12-28T16:59:59+09:00", "2026-12-27"},
		{"Tokyo, 3 AM Eastern", "2026-12-28T17:00:00+09:00", "2026-12-28"},
		{"London, just before 3 AM Eastern", "2026-12-28T07:59:59Z", "2026-12-27"},
		{"London, 3 AM Eastern", "2026-12-28T08:00:00Z", "2026-12-28"},
		{"Honolulu, still yesterday", "2026-12-27T22:00:00-10:00", "2026-12-28"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Day(utc(tt.now))
			if s := got.Format(time.DateOnly); s != tt.want {
				t.Errorf("got %s, want %s", s, tt.want)
			}
			if got.Hour() != 0 || got.Location() != eastern {
				t.Errorf("got %v, want midnight Eastern", got)
			}
		})
	}
}

func TestShowLastNight(t *testing.T) {
	now := utc("2026-12-28T19:00:00-05:00")
	game := func(s State, untilTipoff time.Duration) Game {
		return Game{State: s, Tipoff: now.Add(untilTipoff)}
	}
	tbd := game(Upcoming, -time.Hour)
	tbd.TipoffTBD = true

	tests := []struct {
		name  string
		today []Game
		want  bool
	}{
		{"no games today", nil, true},
		{"before the first tip-off", []Game{game(Upcoming, 3*time.Hour), game(Upcoming, time.Second)}, true},
		{"at the first tip-off", []Game{game(Upcoming, 3*time.Hour), game(Upcoming, 0)}, false},
		{"live before its tip-off time", []Game{game(Upcoming, time.Hour), game(Live, time.Minute)}, false},
		{"a game is already final", []Game{game(Final, -3*time.Hour), game(Upcoming, time.Hour)}, false},
		{"the first game was postponed", []Game{game(Postponed, -time.Hour), game(Upcoming, time.Hour)}, true},
		{"the only game was canceled", []Game{game(Canceled, -time.Hour)}, true},
		{"the only game has no time yet", []Game{tbd}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ShowLastNight(tt.today, now); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNextDay(t *testing.T) {
	tests := []struct{ name, now, want string }{
		{"evening", "2026-12-27T19:30:00-05:00", "2026-12-28T03:00:00-05:00"},
		{"after midnight", "2026-12-28T00:30:00-05:00", "2026-12-28T03:00:00-05:00"},
		{"just before 3 AM", "2026-12-28T02:59:59-05:00", "2026-12-28T03:00:00-05:00"},
		{"3 AM", "2026-12-28T03:00:00-05:00", "2026-12-29T03:00:00-05:00"},
		{"last of the year", "2026-12-31T12:00:00-05:00", "2027-01-01T03:00:00-05:00"},
		{"the clocks go forward tonight", "2027-03-13T22:00:00-05:00", "2027-03-14T03:00:00-04:00"},
		{"the clocks go back tonight", "2027-11-06T22:00:00-04:00", "2027-11-07T03:00:00-05:00"},
		{"Tokyo", "2026-12-28T12:00:00+09:00", "2026-12-28T17:00:00+09:00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NextDay(utc(tt.now)); !got.Equal(utc(tt.want)) {
				t.Errorf("got %v, want %s", got, tt.want)
			}
		})
	}
}
