package tray

import (
	"slices"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/games"
	"github.com/RyanDBurke/tray-young/internal/settings"
	"github.com/RyanDBurke/tray-young/internal/win"
)

// The IDs of the menu's items. 0 means that nothing was picked.
const (
	menuQuit   = 1
	menuNoTeam = 100 // clears them all; the teams follow, in the order of games.Teams
)

// menuItem is one line of the My teams menu.
type menuItem struct {
	id        uint32
	text      string
	checked   bool
	newColumn bool // it starts the second column
}

// teamItems is the My teams menu: None, then every team, in two columns so that
// it fits on the screen. The ones in teams are checked.
func teamItems(teams []string) []menuItem {
	items := []menuItem{{id: menuNoTeam, text: "None", checked: len(teams) == 0}}
	for i, t := range games.Teams {
		items = append(items, menuItem{id: menuNoTeam + 1 + uint32(i), text: t.Name, checked: slices.Contains(teams, t.Abbr)})
	}
	items[(len(items)+1)/2].newColumn = true
	return items
}

// pickTeams returns the user's teams after a menu item is picked: a team is added
// or, if it was there, removed, and None removes them all. It reports false if
// the item isn't in the My teams menu.
func pickTeams(teams []string, id uint32) (now []string, ok bool) {
	if id == menuNoTeam {
		return nil, true
	}
	if id < menuNoTeam || id > menuNoTeam+uint32(len(games.Teams)) {
		return teams, false
	}
	abbr := games.Teams[id-menuNoTeam-1].Abbr
	if slices.Contains(teams, abbr) {
		return slices.DeleteFunc(slices.Clone(teams), func(t string) bool { return t == abbr }), true
	}
	return realTeams(append(slices.Clone(teams), abbr)), true
}

// realTeams returns the teams that exist, each once, in the order of
// games.Teams. What's in the registry could be anything.
func realTeams(abbrs []string) (teams []string) {
	for _, t := range games.Teams {
		if slices.Contains(abbrs, t.Abbr) {
			teams = append(teams, t.Abbr)
		}
	}
	return teams
}

// showMenu shows the menu at the mouse pointer and does what's picked.
func (t *tray) showMenu() {
	t.closePopup()
	t.menuOpen = true
	defer func() { t.menuOpen = false }()

	menu, err := win.CreatePopupMenu()
	if err != nil {
		return
	}
	defer win.DestroyMenu(menu)
	_ = addTeamMenu(menu, t.teams) // if it fails, the user can still quit
	if win.AppendMenu(menu, win.MF_STRING, menuQuit, "Quit") != nil {
		return
	}
	at, err := win.GetCursorPos()
	if err != nil {
		return
	}
	_ = win.FollowMenuTheme() // if it fails, the menu is light

	// The menu only closes on a click elsewhere if the window is in front
	// first, and gets a message afterward.
	win.SetForegroundWindow(t.hwnd)
	const flags = win.TPM_RETURNCMD | win.TPM_NONOTIFY | win.TPM_RIGHTBUTTON | win.TPM_BOTTOMALIGN
	picked := win.TrackPopupMenu(menu, flags, at, t.hwnd)
	win.PostMessage(t.hwnd, win.WM_NULL, 0, 0)

	if picked == menuQuit {
		win.DestroyWindow(t.hwnd)
	} else if teams, ok := pickTeams(t.teams, picked); ok {
		t.teams = teams
		_ = settings.SetTeams(teams) // if it fails, the choice lasts until the app quits
		t.update()
	}
}

// addTeamMenu adds the My teams menu to menu, with teams checked.
func addTeamMenu(menu windows.Handle, teams []string) error {
	submenu, err := win.CreatePopupMenu()
	if err != nil {
		return err
	}
	for _, item := range teamItems(teams) {
		flags := uint32(win.MF_STRING)
		if item.checked {
			flags |= win.MF_CHECKED
		}
		if item.newColumn {
			flags |= win.MF_MENUBREAK
		}
		if err := win.AppendMenu(submenu, flags, uintptr(item.id), item.text); err != nil {
			win.DestroyMenu(submenu)
			return err
		}
	}
	// From here on, menu owns submenu and frees it.
	if err := win.AppendMenu(menu, win.MF_POPUP, uintptr(submenu), "My teams"); err != nil {
		win.DestroyMenu(submenu)
		return err
	}
	return nil
}
