package espn

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/RyanDBurke/tray-young/internal/games"
)

// The parts of the feed the app reads. Go ignores the rest.

type scoreboard struct {
	// Each event is decoded by itself, so an odd one can't spoil the others.
	Events []json.RawMessage `json:"events"`
}

type event struct {
	Date         string        `json:"date"`
	Competitions []competition `json:"competitions"` // always one, for the NBA
}

type competition struct {
	TimeValid   *bool           `json:"timeValid"`  // a pointer, to tell false from missing
	Broadcasts  json.RawMessage `json:"broadcasts"` // see network
	Competitors []competitor    `json:"competitors"`
	Status      struct {
		DisplayClock string `json:"displayClock"`
		Period       int    `json:"period"`
		Type         struct {
			Name      string `json:"name"`  // such as STATUS_HALFTIME
			State     string `json:"state"` // pre, in or post
			Completed bool   `json:"completed"`
		} `json:"type"`
	} `json:"status"`
}

type competitor struct {
	HomeAway string `json:"homeAway"`
	Team     struct {
		Abbreviation string `json:"abbreviation"`
		DisplayName  string `json:"displayName"`
	} `json:"team"`
	Score json.RawMessage `json:"score"` // a number in quotes; see parseScore
}

// parse reads a scoreboard response. See Client.Games for the results.
func parse(body []byte) (list []games.Game, skipped int, err error) {
	var sb scoreboard
	if err := json.Unmarshal(body, &sb); err != nil {
		return nil, 0, fmt.Errorf("espn: reading the scoreboard: %w", err)
	}
	// A day without games has an empty list. No list at all means the feed
	// has changed, which mustn't look like a day without games.
	if sb.Events == nil {
		return nil, 0, errors.New("espn: the scoreboard has no list of games")
	}
	var firstErr error
	for _, raw := range sb.Events {
		g, err := parseGame(raw)
		if err != nil {
			skipped++
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		list = append(list, g)
	}
	if len(list) == 0 && firstErr != nil {
		return nil, 0, fmt.Errorf("espn: none of the %d games could be read; the first: %w", skipped, firstErr)
	}
	return list, skipped, nil
}

// parseGame reads one event. It fails rather than guess at anything the user
// would see, such as a missing score.
func parseGame(raw json.RawMessage) (games.Game, error) {
	var g games.Game
	var e event
	if err := json.Unmarshal(raw, &e); err != nil {
		return g, err
	}
	if len(e.Competitions) == 0 {
		return g, errors.New("no competition")
	}
	c := e.Competitions[0]

	var err error
	if g.Tipoff, err = parseTime(e.Date); err != nil {
		return g, err
	}
	g.TipoffTBD = c.TimeValid != nil && !*c.TimeValid
	g.Network = network(c.Broadcasts)

	if g.State, err = parseState(c.Status.Type.State, c.Status.Type.Name, c.Status.Type.Completed); err != nil {
		return g, err
	}

	var away, home *competitor
	for i := range c.Competitors {
		switch c.Competitors[i].HomeAway {
		case "away":
			away = &c.Competitors[i]
		case "home":
			home = &c.Competitors[i]
		}
	}
	if away == nil || home == nil || away.Team.Abbreviation == "" || home.Team.Abbreviation == "" {
		return g, errors.New("a team is missing")
	}
	g.Away = games.Team{Abbr: usualAbbr(away.Team.Abbreviation), Name: away.Team.DisplayName}
	g.Home = games.Team{Abbr: usualAbbr(home.Team.Abbreviation), Name: home.Team.DisplayName}

	// Other games have a score of 0-0, which means nothing.
	if g.State == games.Live || g.State == games.Final {
		if g.AwayScore, err = parseScore(away.Score); err != nil {
			return g, err
		}
		if g.HomeScore, err = parseScore(home.Score); err != nil {
			return g, err
		}
		g.Period = c.Status.Period
	}
	// A finished game's clock is unreliable: some say 12:00.
	if g.State == games.Live {
		g.Clock = c.Status.DisplayClock
		g.Halftime = c.Status.Type.Name == "STATUS_HALFTIME"
	}
	return g, nil
}

// network returns where to watch a game, for games.Game. Anything odd counts as
// not known, since a game is worth showing without it. Local channels are left
// out.
func network(raw json.RawMessage) string {
	var broadcasts []struct {
		Market string   `json:"market"` // national, home or away
		Names  []string `json:"names"`
	}
	// If this fails, it has still read what it could.
	_ = json.Unmarshal(raw, &broadcasts)

	var national []string
	leaguePass := false
	for _, b := range broadcasts {
		for _, name := range b.Names {
			switch {
			case name == "NBA League Pass": // listed as if it were the away team's
				leaguePass = true
			case b.Market == "national" && name != "" && !slices.Contains(national, name):
				national = append(national, name)
			}
		}
	}
	if len(national) == 0 && leaguePass {
		return games.LeaguePass
	}
	return strings.Join(national, "/")
}

// usualAbbrs has the teams whose abbreviation in the feed isn't the usual
// 3-letter one.
var usualAbbrs = map[string]string{
	"GS":   "GSW",
	"NO":   "NOP",
	"NY":   "NYK",
	"SA":   "SAS",
	"UTAH": "UTA",
	"WSH":  "WAS",
}

// usualAbbr returns a team's usual abbreviation, given the feed's. One it
// doesn't know, such as an All-Star team's, stays as it is.
func usualAbbr(feed string) string {
	if abbr, ok := usualAbbrs[feed]; ok {
		return abbr
	}
	return feed
}

// parseState works out a game's state. The feed counts a postponed game as
// "post", like a final, but not as completed.
func parseState(state, name string, completed bool) (games.State, error) {
	switch {
	case strings.HasPrefix(name, "STATUS_CANCEL"):
		return games.Canceled, nil
	case name == "STATUS_POSTPONED", state == "post" && !completed:
		return games.Postponed, nil
	case state == "pre":
		return games.Upcoming, nil
	case state == "in":
		return games.Live, nil
	case state == "post":
		return games.Final, nil
	}
	return 0, fmt.Errorf("unknown state %q (%q)", state, name)
}

// parseTime reads a tip-off time. The feed leaves out the seconds
// ("2026-12-28T00:30Z"), which Go's standard format doesn't allow.
func parseTime(s string) (time.Time, error) {
	t, err := time.Parse("2006-01-02T15:04Z07:00", s)
	if err != nil {
		t, err = time.Parse(time.RFC3339, s)
	}
	return t.UTC(), err
}

// parseScore reads a score with or without quotes, as either is easy for the
// feed to switch to.
func parseScore(raw json.RawMessage) (int, error) {
	n, err := strconv.Atoi(strings.Trim(string(raw), `"`))
	if err != nil || n < 0 {
		return 0, fmt.Errorf("bad score %q", raw)
	}
	return n, nil
}
