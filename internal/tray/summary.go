package tray

import (
	"fmt"
	"strings"
	"time"

	"github.com/RyanDBurke/tray-young/internal/games"
	"github.com/RyanDBurke/tray-young/internal/refresh"
)

// gamesOn reports whether any game is on now, including one of last night's
// that ran past 3 AM.
func gamesOn(s refresh.Scores, now time.Time) bool {
	return count(s.Today, games.Live) > 0 || lastNightLive(s, now) > 0
}

// summary is the day in a few words, such as "2 live, 1 final, 2 later". It's
// the icon's hover text and what screen readers say. clock turns a time into
// what the user reads, such as "7:30 PM".
func summary(s refresh.Scores, now time.Time, clock func(time.Time) string) string {
	if !s.TodayKnown {
		return "Can't get today's games"
	}
	var parts []string
	add := func(n int, what string) {
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, what))
		}
	}
	add(lastNightLive(s, now), "live from last night")
	add(count(s.Today, games.Live), "live")
	add(count(s.Today, games.Final), "final")
	add(count(s.Today, games.Upcoming), "later")
	add(count(s.Today, games.Postponed), "postponed")
	add(count(s.Today, games.Canceled), "canceled")

	if len(s.Today) == 0 {
		parts = append(parts, "no games today")
	}
	text := strings.Join(parts, ", ")
	if s.Err != nil && !s.Updated.IsZero() { // zero if only today's games ever loaded
		text += " (as of " + clock(s.Updated) + ")"
	}
	return strings.ToUpper(text[:1]) + text[1:]
}

func lastNightLive(s refresh.Scores, now time.Time) int {
	if !games.ShowLastNight(s.Today, now) {
		return 0
	}
	return count(s.LastNight, games.Live)
}

func count(list []games.Game, state games.State) (n int) {
	for _, g := range list {
		if g.State == state {
			n++
		}
	}
	return n
}
