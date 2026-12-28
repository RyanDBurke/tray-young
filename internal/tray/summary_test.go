package tray

import (
	"errors"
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
			if got := summary(tt.scores, now, clock); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if got := gamesOn(tt.scores, now); got != tt.on {
				t.Errorf("games on: got %v, want %v", got, tt.on)
			}
		})
	}
}
