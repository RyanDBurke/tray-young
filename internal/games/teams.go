package games

import "image/color"

// TeamInfo is a team the user can pick, and how to show it.
type TeamInfo struct {
	Team
	Color     color.NRGBA
	BlackText bool // text on Color is black, not white, so that it can be read
}

// Teams is every NBA team, by name. It's built in, so that it's there without a
// connection and every color has been checked. The colors were ESPN's in
// December 2026, but ESPN changes them now and then.
var Teams = []TeamInfo{
	{Team{"ATL", "Atlanta Hawks"}, rgb(0xC8102E), false},
	{Team{"BOS", "Boston Celtics"}, rgb(0x008348), false},
	{Team{"BKN", "Brooklyn Nets"}, rgb(0x000000), false},
	{Team{"CHA", "Charlotte Hornets"}, rgb(0x008CA8), true},
	{Team{"CHI", "Chicago Bulls"}, rgb(0xCE1141), false},
	{Team{"CLE", "Cleveland Cavaliers"}, rgb(0x860038), false},
	{Team{"DAL", "Dallas Mavericks"}, rgb(0x0064B1), false},
	{Team{"DEN", "Denver Nuggets"}, rgb(0x0E2240), false},
	{Team{"DET", "Detroit Pistons"}, rgb(0x1D428A), false},
	{Team{"GSW", "Golden State Warriors"}, rgb(0xFDB927), true},
	{Team{"HOU", "Houston Rockets"}, rgb(0xCE0E2D), false},
	{Team{"IND", "Indiana Pacers"}, rgb(0x0C2340), false},
	{Team{"LAC", "LA Clippers"}, rgb(0x12173F), false},
	{Team{"LAL", "Los Angeles Lakers"}, rgb(0x552583), false},
	{Team{"MEM", "Memphis Grizzlies"}, rgb(0x5D76A9), true},
	{Team{"MIA", "Miami Heat"}, rgb(0x98002E), false},
	{Team{"MIL", "Milwaukee Bucks"}, rgb(0x00471B), false},
	{Team{"MIN", "Minnesota Timberwolves"}, rgb(0x266092), false},
	{Team{"NOP", "New Orleans Pelicans"}, rgb(0x0A2240), false},
	{Team{"NYK", "New York Knicks"}, rgb(0x1D428A), false},
	{Team{"OKC", "Oklahoma City Thunder"}, rgb(0x007AC1), false},
	{Team{"ORL", "Orlando Magic"}, rgb(0x0150B5), false},
	{Team{"PHI", "Philadelphia 76ers"}, rgb(0x1D428A), false},
	{Team{"PHX", "Phoenix Suns"}, rgb(0x29127A), false},
	{Team{"POR", "Portland Trail Blazers"}, rgb(0xE03A3E), true},
	{Team{"SAC", "Sacramento Kings"}, rgb(0x5A2D81), false},
	{Team{"SAS", "San Antonio Spurs"}, rgb(0x000000), false},
	{Team{"TOR", "Toronto Raptors"}, rgb(0xD91244), false},
	{Team{"UTA", "Utah Jazz"}, rgb(0x4E008E), false},
	{Team{"WAS", "Washington Wizards"}, rgb(0xE31837), false},
}

// FindTeam returns the team with an abbreviation. It reports false for any
// other, such as an All-Star team's.
func FindTeam(abbr string) (TeamInfo, bool) {
	for _, t := range Teams {
		if t.Abbr == abbr {
			return t, true
		}
	}
	return TeamInfo{}, false
}

func rgb(c uint32) color.NRGBA {
	return color.NRGBA{R: uint8(c >> 16), G: uint8(c >> 8), B: uint8(c), A: 0xFF}
}
