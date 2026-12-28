package espn

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RyanDBurke/tray-young/internal/games"
)

// The files in testdata are real responses, cut down to the parts that matter.

func sample(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func utc(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestParseSamples(t *testing.T) {
	tests := []struct {
		name, file string
		count      int
		index      int // which game to compare
		want       games.Game
	}{
		{"upcoming", "upcoming.json", 4, 0, games.Game{
			Away: games.Team{Abbr: "NOP", Name: "New Orleans Pelicans"}, Home: games.Team{Abbr: "TOR", Name: "Toronto Raptors"},
			State: games.Upcoming, Tipoff: utc("2026-12-29T00:30:00Z"),
		}},
		{"live", "live.json", 12, 6, games.Game{
			Away: games.Team{Abbr: "POR", Name: "Portland Trail Blazers"}, Home: games.Team{Abbr: "DET", Name: "Detroit Pistons"},
			State: games.Live, Tipoff: utc("2026-12-28T00:00:00Z"),
			AwayScore: 91, HomeScore: 102, Period: 4, Clock: "2:02",
		}},
		{"halftime", "live.json", 12, 8, games.Game{
			Away: games.Team{Abbr: "IND", Name: "Indiana Pacers"}, Home: games.Team{Abbr: "DEN", Name: "Denver Nuggets"},
			State: games.Live, Tipoff: utc("2026-12-28T01:00:00Z"),
			AwayScore: 42, HomeScore: 58, Period: 2, Clock: "0.0", Halftime: true,
		}},
		{"final, with a clock of 12:00", "live.json", 12, 3, games.Game{
			Away: games.Team{Abbr: "BKN", Name: "Brooklyn Nets"}, Home: games.Team{Abbr: "NYK", Name: "New York Knicks"},
			State: games.Final, Tipoff: utc("2026-12-27T23:00:00Z"),
			AwayScore: 106, HomeScore: 115, Period: 4,
		}},
		{"final in overtime", "overtime.json", 5, 4, games.Game{
			Away: games.Team{Abbr: "MIN", Name: "Minnesota Timberwolves"}, Home: games.Team{Abbr: "DEN", Name: "Denver Nuggets"},
			State: games.Final, Tipoff: utc("2025-12-26T03:30:00Z"),
			AwayScore: 138, HomeScore: 142, Period: 5,
		}},
		{"postponed", "postponed.json", 7, 0, games.Game{
			Away: games.Team{Abbr: "HOU", Name: "Houston Rockets"}, Home: games.Team{Abbr: "ATL", Name: "Atlanta Hawks"},
			State: games.Postponed, Tipoff: utc("2025-01-11T20:00:00Z"),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list, skipped, err := parse(sample(t, tt.file))
			if err != nil || skipped != 0 || len(list) != tt.count {
				t.Fatalf("got %d games, %d skipped, error %v; want %d games", len(list), skipped, err, tt.count)
			}
			if got := list[tt.index]; got != tt.want {
				t.Errorf("got  %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

// The user's team is found in the games by its abbreviation, so the app's list
// of teams has to match the feed's.
func TestTeamsAreKnown(t *testing.T) {
	for _, file := range []string{"upcoming.json", "live.json", "overtime.json", "postponed.json"} {
		list, _, err := parse(sample(t, file))
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range list {
			for _, team := range []games.Team{g.Away, g.Home} {
				if known, _ := games.FindTeam(team.Abbr); known.Team != team {
					t.Errorf("%s: got %+v, but the app's list has %+v", file, team, known.Team)
				}
			}
		}
	}
}

func TestUsualAbbr(t *testing.T) {
	tests := map[string]string{
		"GS": "GSW", "NO": "NOP", "NY": "NYK", "SA": "SAS", "UTAH": "UTA", "WSH": "WAS",
		"LAL": "LAL", "STARS": "STARS",
	}
	for feed, want := range tests {
		if got := usualAbbr(feed); got != want {
			t.Errorf("%s: got %s, want %s", feed, got, want)
		}
	}
}

func TestParseNoGames(t *testing.T) {
	list, skipped, err := parse(sample(t, "no-games.json"))
	if len(list) != 0 || skipped != 0 || err != nil {
		t.Errorf("got %v, %d skipped, error %v; want nothing", list, skipped, err)
	}
}

// oneGame is a made-up response with one game, for cases with no real sample.
func oneGame(date, timeValid, status, awayScore string) string {
	return `{"events":[{"date":"` + date + `","competitions":[{"timeValid":` + timeValid + `,"competitors":[
		{"homeAway":"home","team":{"abbreviation":"WSH"},"score":"101"},
		{"homeAway":"away","team":{"abbreviation":"BOS"},"score":` + awayScore + `}],
		"status":` + status + `}]}]}`
}

const (
	date       = "2026-12-28T00:30Z"
	overtime2  = `{"displayClock":"32.1","period":6,"type":{"name":"STATUS_IN_PROGRESS","state":"in"}}`
	scheduled  = `{"type":{"name":"STATUS_SCHEDULED","state":"pre"}}`
	canceled   = `{"type":{"name":"STATUS_CANCELED","state":"post","completed":false}}`
	suspended  = `{"type":{"name":"STATUS_SUSPENDED","state":"post","completed":false}}`
	unknown    = `{"type":{"name":"STATUS_NEW","state":"new"}}`
	quotedZero = `"0"`
)

func TestParseMadeUp(t *testing.T) {
	tests := []struct {
		name, body string
		ok         func(games.Game) bool
	}{
		{"live in double overtime", oneGame(date, "true", overtime2, `"99"`), func(g games.Game) bool {
			return g.State == games.Live && g.Period == 6 && g.Clock == "32.1" && g.AwayScore == 99 && g.HomeScore == 101
		}},
		{"score without quotes", oneGame(date, "true", overtime2, `99`), func(g games.Game) bool { return g.AwayScore == 99 }},
		{"tip-off time not set", oneGame(date, "false", scheduled, quotedZero), func(g games.Game) bool { return g.TipoffTBD }},
		{"time with seconds", oneGame("2026-12-28T00:30:00Z", "true", scheduled, quotedZero), func(g games.Game) bool {
			return g.Tipoff.Equal(utc("2026-12-28T00:30:00Z")) && !g.TipoffTBD
		}},
		{"upcoming without a score", oneGame(date, "true", scheduled, "null"), func(g games.Game) bool { return g.State == games.Upcoming }},
		{"canceled", oneGame(date, "true", canceled, quotedZero), func(g games.Game) bool { return g.State == games.Canceled }},
		{"suspended", oneGame(date, "true", suspended, quotedZero), func(g games.Game) bool { return g.State == games.Postponed }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list, _, err := parse([]byte(tt.body))
			if err != nil {
				t.Fatal(err)
			}
			if !tt.ok(list[0]) {
				t.Errorf("got %+v", list[0])
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct{ name, body string }{
		{"empty", ""},
		{"a web page", "<!DOCTYPE html>"},
		{"cut off", `{"events":[{"date":`},
		{"null", "null"},
		{"no list of games", `{"message":"moved"}`},
		{"unknown state", oneGame(date, "true", unknown, quotedZero)},
		{"bad date", oneGame("soon", "true", scheduled, quotedZero)},
		{"live without a score", oneGame(date, "true", overtime2, "null")},
		{"live with a strange score", oneGame(date, "true", overtime2, `{"value":99}`)},
		{"no teams", `{"events":[{"date":"` + date + `","competitions":[{"status":` + scheduled + `}]}]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if list, _, err := parse([]byte(tt.body)); err == nil {
				t.Errorf("no error; got %+v", list)
			}
		})
	}
}

func TestParseSkipsOnlyTheOddGame(t *testing.T) {
	body := strings.Replace(string(sample(t, "live.json")), `"homeAway": "home"`, `"homeAway": 7`, 1)
	list, skipped, err := parse([]byte(body))
	if len(list) != 11 || skipped != 1 || err != nil {
		t.Errorf("got %d games, %d skipped, error %v; want 11, 1 and none", len(list), skipped, err)
	}
}

// TestParseNeverPanics swaps every value in real responses, one at a time, for
// ones of the wrong kind. The results don't matter, only that nothing crashes.
func TestParseNeverPanics(t *testing.T) {
	for _, file := range []string{"upcoming.json", "overtime.json", "postponed.json", "networks.json"} {
		var root any
		if err := json.Unmarshal(sample(t, file), &root); err != nil {
			t.Fatal(err)
		}
		tried := 0
		try := func() {
			b, err := json.Marshal(root)
			if err != nil {
				t.Fatal(err)
			}
			parse(b)
			tried++
		}
		odd := []any{nil, "", "x", -1.5, true, []any{}, []any{nil}, map[string]any{}}
		var walk func(v any)
		walk = func(v any) {
			switch v := v.(type) {
			case map[string]any:
				for k, old := range v {
					for _, o := range odd {
						v[k] = o
						try()
					}
					delete(v, k)
					try()
					v[k] = old
					walk(old)
				}
			case []any:
				for i, old := range v {
					for _, o := range odd {
						v[i] = o
						try()
					}
					v[i] = old
				}
				if len(v) > 0 {
					walk(v[0]) // the others have the same fields
				}
			}
		}
		walk(root)
		if tried < 100 {
			t.Errorf("%s: only tried %d changes", file, tried)
		}
	}
}

func TestNetworks(t *testing.T) {
	list, skipped, err := parse(sample(t, "networks.json"))
	if err != nil || skipped != 0 {
		t.Fatalf("%d skipped, error %v", skipped, err)
	}
	want := []string{
		"ABC/ESPN",
		"NBA TV", // and local channels
		"NBC",
		"League Pass",
		"", // only a local channel
		"", // none yet
	}
	if len(list) != len(want) {
		t.Fatalf("got %d games, want %d", len(list), len(want))
	}
	for i, g := range list {
		if g.Network != want[i] {
			t.Errorf("%s at %s: got %q, want %q", g.Away.Abbr, g.Home.Abbr, g.Network, want[i])
		}
	}
}

// Whatever the feed says about networks, the game is still shown.
func TestOddNetworks(t *testing.T) {
	const national = `{"market":"national","names":["NBC"]}`
	tests := []struct{ name, broadcasts, want string }{
		{"as usual", `[` + national + `]`, "NBC"},
		{"missing", "", ""},
		{"null", `null`, ""},
		{"text", `"NBC"`, ""},
		{"an object", `{"names":["NBC"]}`, ""},
		{"no names", `[{"market":"national"}]`, ""},
		{"empty names", `[{"market":"national","names":["",""]}]`, ""},
		{"one name is empty", `[{"market":"national","names":["","ESPN"]}]`, "ESPN"},
		{"names of the wrong kind", `[{"market":"national","names":7}]`, ""},
		{"the same one twice", `[` + national + `,` + national + `]`, "NBC"},
		{"national and League Pass", `[{"market":"away","names":["NBA League Pass"]},` + national + `]`, "NBC"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := oneGame(date, "true", scheduled, quotedZero)
			if tt.broadcasts != "" {
				body = strings.Replace(body, `"timeValid"`, `"broadcasts":`+tt.broadcasts+`,"timeValid"`, 1)
			}
			list, skipped, err := parse([]byte(body))
			if err != nil || skipped != 0 || len(list) != 1 {
				t.Fatalf("got %d games, %d skipped, error %v", len(list), skipped, err)
			}
			if list[0].Network != tt.want {
				t.Errorf("got %q, want %q", list[0].Network, tt.want)
			}
		})
	}
}
