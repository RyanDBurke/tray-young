package games

import (
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestTeams(t *testing.T) {
	if len(Teams) != 30 {
		t.Errorf("got %d teams", len(Teams))
	}
	if !slices.IsSortedFunc(Teams, func(a, b TeamInfo) int { return strings.Compare(a.Name, b.Name) }) {
		t.Error("not in order by name")
	}
	seen := map[string]bool{}
	for _, team := range Teams {
		if seen[team.Abbr] || seen[team.Name] || len(team.Abbr) != 3 {
			t.Errorf("%s (%s) is there twice, or its abbreviation isn't 3 letters", team.Name, team.Abbr)
		}
		seen[team.Abbr], seen[team.Name] = true, true

		text := color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
		if team.BlackText {
			text = color.NRGBA{A: 0xFF}
		}
		// 4.5 is what WCAG, the web's accessibility standard, asks for.
		if got := contrast(text, team.Color); got < 4.5 {
			t.Errorf("%s: the text's contrast is only %.2f", team.Abbr, got)
		}
		if got, ok := FindTeam(team.Abbr); !ok || got != team {
			t.Errorf("finding %s: got %+v, %v", team.Abbr, got, ok)
		}
	}
	for _, abbr := range []string{"", "GS", "lal", "EAST"} {
		if got, ok := FindTeam(abbr); ok {
			t.Errorf("finding %q: got %+v", abbr, got)
		}
	}
}

// contrast is how far apart two colors' brightness is, from 1 to 21, as WCAG
// defines it.
func contrast(a, b color.NRGBA) float64 {
	brightness := func(c color.NRGBA) float64 {
		part := func(v uint8) float64 {
			s := float64(v) / 255
			if s <= 0.04045 {
				return s / 12.92
			}
			return math.Pow((s+0.055)/1.055, 2.4)
		}
		return 0.2126*part(c.R) + 0.7152*part(c.G) + 0.0722*part(c.B)
	}
	x, y := brightness(a), brightness(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}
