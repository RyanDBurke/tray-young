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
	return count(s.Today.Games, games.Live) > 0 || lastNightLive(s, now) > 0
}

// maxSummary is how many characters Windows shows of an icon's text.
const maxSummary = 127

// summary is the day in a few words, such as "2 live, 1 final, 2 later". It's
// the icon's hover text and what screen readers say. clock turns a time into
// what the user reads, such as "7:30 PM". Today's games of
// the user's teams come first, as many as fit.
func summary(s refresh.Scores, now time.Time, clock func(time.Time) string, teams []string) string {
	if s.Today.Loading() {
		return "Getting today's games…"
	}
	if !s.Today.Known {
		return "Can't get today's games"
	}
	var parts []string
	add := func(n int, what string) {
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, what))
		}
	}
	add(lastNightLive(s, now), "live from last night")
	add(count(s.Today.Games, games.Live), "live")
	add(count(s.Today.Games, games.Final), "final")
	add(count(s.Today.Games, games.Upcoming), "later")
	add(count(s.Today.Games, games.Postponed), "postponed")
	add(count(s.Today.Games, games.Canceled), "canceled")

	if len(s.Today.Games) == 0 {
		parts = append(parts, "no games today")
	}
	text := strings.Join(parts, ", ")
	if s.Today.Err != nil {
		text += " (as of " + clock(s.Today.Updated) + ")"
	}
	text = strings.ToUpper(text[:1]) + text[1:]
	var first string
	for _, g := range games.Sorted(s.Today.Games, teams) {
		next := gameText(g, clock) + ". "
		if !g.HasAny(teams) || len(first)+len(next)+len(text) > maxSummary {
			break
		}
		first += next
	}
	return first + text
}

// gameText is one game in a few words: "LAL 88, PHX 91, Q3 4:44", or "LAL at
// PHX, 7:30 PM" without a score.
func gameText(g games.Game, clock func(time.Time) string) string {
	if g.State == games.Live || g.State == games.Final {
		return fmt.Sprintf("%s %d, %s %d, %s", g.Away.Abbr, g.AwayScore, g.Home.Abbr, g.HomeScore, g.StatusText(clock))
	}
	return fmt.Sprintf("%s at %s, %s", g.Away.Abbr, g.Home.Abbr, g.StatusText(clock))
}

// lastNightLive is how many of last night's games are still on. Once today's have
// started, one that the feed never finished doesn't count.
func lastNightLive(s refresh.Scores, now time.Time) int {
	if games.AnyStarted(s.Today.Games, now) {
		return 0
	}
	return count(s.Yesterday.Games, games.Live)
}

func count(list []games.Game, state games.State) (n int) {
	for _, g := range list {
		if g.State == state {
			n++
		}
	}
	return n
}
