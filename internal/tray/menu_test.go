package tray

import (
	"slices"
	"testing"

	"github.com/RyanDBurke/tray-young/internal/games"
)

func TestTeamItems(t *testing.T) {
	for _, teams := range [][]string{nil, {"ATL"}, {"BOS", "GSW", "WAS"}} {
		items := teamItems(teams)
		if len(items) != 31 || items[0].text != "None" || items[0].checked != (len(teams) == 0) {
			t.Fatalf("%q: got %d items, the first %+v", teams, len(items), items[0])
		}
		for i, item := range items {
			if item.newColumn != (i == 16) {
				t.Errorf("%q, item %d: newColumn is %v", item.text, i, item.newColumn)
			}
			if i == 0 {
				continue
			}
			// Each item has to stand for the team it names.
			picked, ok := pickTeams(nil, item.id)
			if !ok || len(picked) != 1 {
				t.Fatalf("%q stands for %q, %v", item.text, picked, ok)
			}
			if info, _ := games.FindTeam(picked[0]); info.Name != item.text {
				t.Errorf("%q stands for %q", item.text, picked)
			}
			if full := len(teams) == maxTeams; item.off != (full && !item.checked) {
				t.Errorf("%q: %q has off %v", teams, item.text, item.off)
			}
			if item.checked != slices.Contains(teams, picked[0]) {
				t.Errorf("%q: %q has checked %v", teams, item.text, item.checked)
			}
		}
	}
}

func TestPickTeams(t *testing.T) {
	id := func(abbr string) uint32 {
		return menuNoTeam + 1 + uint32(slices.IndexFunc(games.Teams, func(t games.TeamInfo) bool { return t.Abbr == abbr }))
	}
	tests := []struct {
		name  string
		teams []string
		id    uint32
		want  []string
		ok    bool
	}{
		{"the first", nil, id("OKC"), []string{"OKC"}, true},
		{"another", []string{"OKC"}, id("BOS"), []string{"BOS", "OKC"}, true},
		{"one of them again", []string{"BOS", "DEN", "OKC"}, id("DEN"), []string{"BOS", "OKC"}, true},
		{"the only one again", []string{"OKC"}, id("OKC"), nil, true},
		{"one too many", []string{"BOS", "DEN", "OKC"}, id("ATL"), []string{"BOS", "DEN", "OKC"}, false},
		{"None", []string{"BOS", "OKC"}, menuNoTeam, nil, true},
		{"Quit", []string{"OKC"}, menuQuit, []string{"OKC"}, false},
		{"nothing", []string{"OKC"}, 0, []string{"OKC"}, false},
		{"after the last", []string{"OKC"}, menuNoTeam + 31, []string{"OKC"}, false},
	}
	for _, tt := range tests {
		before := slices.Clone(tt.teams)
		if got, ok := pickTeams(tt.teams, tt.id); !slices.Equal(got, tt.want) || ok != tt.ok {
			t.Errorf("%s: got %q, %v; want %q, %v", tt.name, got, ok, tt.want, tt.ok)
		}
		if !slices.Equal(tt.teams, before) {
			t.Errorf("%s: changed the list it was given", tt.name)
		}
	}
}

func TestRealTeams(t *testing.T) {
	if got, want := realTeams([]string{"OKC", "XYZ", "bos", "BOS", "OKC", ""}), []string{"BOS", "OKC"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := realTeams([]string{"OKC", "DEN", "BOS", "ATL"}), []string{"ATL", "BOS", "DEN"}; !slices.Equal(got, want) {
		t.Errorf("too many: got %q, want %q", got, want)
	}
}
