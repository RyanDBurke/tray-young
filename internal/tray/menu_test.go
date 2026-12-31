package tray

import (
	"image"
	"slices"
	"testing"

	"github.com/RyanDBurke/tray-young/internal/games"
	"github.com/RyanDBurke/tray-young/internal/win"
)

func teamItem(t *testing.T, abbr string) menuItem {
	t.Helper()
	i := slices.IndexFunc(games.Teams, func(t games.TeamInfo) bool { return t.Abbr == abbr })
	if i < 0 {
		t.Fatalf("there's no team %q", abbr)
	}
	return menuItem(i)
}

func TestTeamCount(t *testing.T) {
	if len(games.Teams) != teamCount {
		t.Errorf("the menu has room for %d teams, and there are %d", teamCount, len(games.Teams))
	}
}

func TestPickItem(t *testing.T) {
	bos, den, okc := teamItem(t, "BOS"), teamItem(t, "DEN"), teamItem(t, "OKC")
	tests := []struct {
		name  string
		teams []string
		item  menuItem
		want  []string
		ok    bool
	}{
		{"the first", nil, okc, []string{"OKC"}, true},
		{"another", []string{"OKC"}, bos, []string{"BOS", "OKC"}, true},
		{"one of them again", []string{"BOS", "DEN", "OKC"}, den, []string{"BOS", "OKC"}, true},
		{"the only one again", []string{"OKC"}, okc, nil, true},
		{"one too many", []string{"BOS", "DEN", "OKC"}, 0, []string{"BOS", "DEN", "OKC"}, false},
		{"Clear teams", []string{"BOS", "OKC"}, clearItem, nil, true},
		{"Clear teams without any", nil, clearItem, nil, false},
		{"Start with Windows", []string{"OKC"}, startItem, []string{"OKC"}, false},
		{"why?", []string{"OKC"}, whyItem, []string{"OKC"}, false},
		{"a size", []string{"OKC"}, sizeItem, []string{"OKC"}, false},
		{"See games", []string{"OKC"}, gamesItem, []string{"OKC"}, false},
		{"the update", []string{"OKC"}, updateItem, []string{"OKC"}, false},
		{"Quit app", []string{"OKC"}, quitItem, []string{"OKC"}, false},
		{"nothing", []string{"OKC"}, noItem, []string{"OKC"}, false},
	}
	for _, tt := range tests {
		before := slices.Clone(tt.teams)
		if got, ok := pickItem(tt.teams, tt.item); !slices.Equal(got, tt.want) || ok != tt.ok {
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

func TestSwitchParts(t *testing.T) {
	for _, dpi := range everyDPI() {
		row := layOutMenu(len(sizes), false, dpi).items[startItem]
		track, off := switchParts(row, false, dpi)
		same, on := switchParts(row, true, dpi)
		if track != same || !track.In(row) {
			t.Errorf("%d DPI: the switch is at %v when off and %v when on, in %v", dpi, track, same, row)
		}
		if !off.In(track) || !on.In(track) || off.Empty() || off.Size() != on.Size() {
			t.Errorf("%d DPI: the knob is at %v when off and %v when on, in %v", dpi, off, on, track)
		}
		if off.Overlaps(on) || off.Min.X >= on.Min.X {
			t.Errorf("%d DPI: the knob is at %v when off and %v when on, which look alike", dpi, off, on)
		}
	}
}

func TestLayOutMenu(t *testing.T) {
	for update, want := range map[bool]image.Point{false: {X: 372, Y: 390}, true: {X: 372, Y: 430}} {
		if got := layOutMenu(len(sizes), update, 96).size; got != want {
			t.Errorf("the size is %v, want %v", got, want)
		}
		for _, dpi := range everyDPI() {
			testLayOutMenu(t, update, dpi)
		}
	}
}

func testLayOutMenu(t *testing.T, update bool, dpi int) {
	t.Helper()
	l := layOutMenu(len(sizes), update, dpi)
	inside := image.Rectangle{Max: l.size}.Inset(scale(pad, dpi))
	for i, box := range l.items {
		if menuItem(i) == updateItem && !update {
			if !box.Empty() {
				t.Errorf("%d DPI: there's an update button at %v", dpi, box)
			}
			continue
		}
		if box.Empty() || !box.In(inside) || box.Overlaps(l.head) {
			t.Errorf("%d DPI: item %d is at %v, in %v", dpi, i, box, inside)
		}
		for j, other := range l.items[:i] {
			if menuItem(i) == whyItem && menuItem(j) == startItem {
				continue // it's in that row; see TestWhyInItsRow
			}
			if box.Overlaps(other) {
				t.Errorf("%d DPI: items %d and %d overlap", dpi, j, i)
			}
		}
		for _, at := range []image.Point{box.Min, box.Max.Sub(image.Pt(1, 1)), box.Min.Add(box.Max).Div(2)} {
			if menuItem(i) == startItem && at.In(l.items[whyItem]) {
				continue
			}
			if got := l.itemAt(at); got != menuItem(i) {
				t.Errorf("%d DPI: %v is on item %d, want %d", dpi, at, got, i)
			}
		}
	}
	for i := range sizes {
		box, ball := l.items[sizeItem+menuItem(i)], ballSize(i, dpi)
		if !box.In(l.sizes) {
			t.Errorf("%d DPI: size %d isn't in the row with the sizes", dpi, i)
		}
		if ball >= box.Dx() || ball >= box.Dy() {
			t.Errorf("%d DPI: basketball %d is %d wide, in %v", dpi, i, ball, box)
		}
		if i > 0 && ball <= ballSize(i-1, dpi) {
			t.Errorf("%d DPI: basketball %d isn't bigger than the one before it", dpi, i)
		}
	}
	for _, item := range []menuItem{clearItem, gamesItem, quitItem} {
		if !l.items[item].In(l.bar) {
			t.Errorf("%d DPI: item %d isn't in the bar", dpi, item)
		}
	}
	for _, at := range []image.Point{{}, {-1, -1}, l.size, l.head.Min, {l.items[0].Max.X, l.items[0].Min.Y}} {
		if got := l.itemAt(at); got != noItem {
			t.Errorf("%d DPI: %v is on item %d, want none", dpi, at, got)
		}
	}
}

// The basketballs fill the row, however many there are. The rest of the menu stays the
// same, and the mouse is never on a size that isn't shown.
func TestLayOutSizes(t *testing.T) {
	for _, dpi := range everyDPI() {
		all := layOutMenu(len(sizes), false, dpi)
		first, last := all.items[sizeItem], all.items[updateItem-1]
		for shown := 1; shown <= len(sizes); shown++ {
			l := layOutMenu(shown, false, dpi)
			if l.size != all.size {
				t.Errorf("%d DPI, %d sizes: the menu is %v, want %v", dpi, shown, l.size, all.size)
			}
			for i, box := range l.items {
				item := menuItem(i)
				if _, isSize := sizeOf(item); !isSize {
					if box != all.items[i] {
						t.Errorf("%d DPI, %d sizes: item %d is at %v, want %v", dpi, shown, i, box, all.items[i])
					}
				} else if isShown := i < int(sizeItem)+shown; box.Empty() == isShown {
					t.Errorf("%d DPI, %d sizes: item %d is at %v", dpi, shown, i, box)
				}
			}
			if got := l.items[sizeItem].Min; got != first.Min {
				t.Errorf("%d DPI, %d sizes: the first is at %v, want %v", dpi, shown, got, first.Min)
			}
			if got := l.items[int(sizeItem)+shown-1].Max; got != last.Max {
				t.Errorf("%d DPI, %d sizes: the last ends at %v, want %v", dpi, shown, got, last.Max)
			}
			for x := l.sizes.Min.X; x < l.sizes.Max.X; x++ {
				item := l.itemAt(image.Pt(x, (l.sizes.Min.Y+l.sizes.Max.Y)/2))
				if item != noItem && (item < sizeItem || int(item) >= int(sizeItem)+shown) {
					t.Fatalf("%d DPI, %d sizes: the mouse is on item %d", dpi, shown, item)
				}
			}
		}
	}
}

// A click too many on the gear can't quit the app or clear the teams, wherever the
// icon is. With the taskbar at the bottom, the gear and See games are in the same
// place, and so are the bars they're in.
func TestMenuAndPopupLineUp(t *testing.T) {
	for _, update := range []bool{false, true} {
		testMenuAndPopupLineUp(t, update)
	}
}

func testMenuAndPopupLineUp(t *testing.T, update bool) {
	t.Helper()
	bottomTaskbar := 0
	forEachScreen(func(name string, dpi int, icon, work image.Rectangle) {
		// The menu's buttons are always at its bottom, and the days may not be.
		atBottom := icon.Min.Y >= work.Max.Y
		if atBottom {
			bottomTaskbar++
		}
		gap := scale(screenGap, dpi)
		m := layOutMenu(len(sizes), update, dpi)
		menuAt, _ := place(m.size, icon, work, gap)
		rows := roomForRows(work.Dy()-2*gap, dpi)
		room, daysOnTop := place(roomSize(rows, dpi), icon, work, gap)
		for _, v := range []view{night(0, 0, ""), night(4, 1, ""), night(15, 3, "old")} {
			l := layOut(v.fit(rows), daysOnTop, dpi)
			popupAt := shorten(room, l.size.Y, daysOnTop)
			gear := l.gear.Add(popupAt.Min)
			for _, item := range []menuItem{quitItem, clearItem} {
				if button := m.items[item].Add(menuAt.Min); gear.Overlaps(button) {
					t.Errorf("%s, %d games: the gear at %v is over button %d at %v", name, len(v.tiles), gear, item, button)
				}
			}
			if !atBottom {
				continue
			}
			if button := m.items[gamesItem].Add(menuAt.Min); !gear.In(button) {
				t.Errorf("%s, %d games: the gear is at %v, and See games at %v", name, len(v.tiles), gear, button)
			}
			if buttons, days := m.bar.Add(menuAt.Min), l.picker.Add(popupAt.Min); buttons != days {
				t.Errorf("%s, %d games: the menu's buttons are at %v, and the days at %v", name, len(v.tiles), buttons, days)
			}
		}
	})
	if bottomTaskbar == 0 {
		t.Error("no screen has the taskbar at the bottom")
	}
}

// Wherever the icon is, the whole menu is on the screen and clear of the icon.
func TestMenuFits(t *testing.T) {
	forEachScreen(func(name string, dpi int, icon, work image.Rectangle) {
		for _, update := range []bool{false, true} {
			size := layOutMenu(len(sizes), update, dpi).size
			at, _ := place(size, icon, work, scale(screenGap, dpi))
			if at.Size() != size || !at.In(work) || at.Overlaps(icon) {
				t.Errorf("%s: %v isn't on the screen %v, or covers the icon %v", name, at, work, icon)
			}
		}
	})
}

func TestKeyItem(t *testing.T) {
	tests := []struct {
		name string
		from menuItem
		key  int
		back bool
		want menuItem

		update bool
	}{
		{"the first key", noItem, win.VK_DOWN, false, 0, false},
		{"Tab first", noItem, win.VK_TAB, false, 0, false},
		{"another key first", noItem, 'A', false, noItem, false},
		{"another key", 7, 'A', false, 7, false},
		{"right", 0, win.VK_RIGHT, false, 1, false},
		{"right at the end of a row", 4, win.VK_RIGHT, false, 4, false},
		{"left", 6, win.VK_LEFT, false, 5, false},
		{"left at the start of a row", 5, win.VK_LEFT, false, 5, false},
		{"down", 3, win.VK_DOWN, false, 8, false},
		{"up", 8, win.VK_UP, false, 3, false},
		{"up from the top", 3, win.VK_UP, false, 3, false},
		{"down from the first of the last row", 25, win.VK_DOWN, false, startItem, false},
		{"down from the last team", 29, win.VK_DOWN, false, startItem, false},
		{"right from the last team", 29, win.VK_RIGHT, false, 29, false},
		{"up to the teams", startItem, win.VK_UP, false, 25, false},
		{"left in the row", startItem, win.VK_LEFT, false, startItem, false},
		{"right to why?", startItem, win.VK_RIGHT, false, whyItem, false},
		{"left from why?", whyItem, win.VK_LEFT, false, startItem, false},
		{"right in the row", whyItem, win.VK_RIGHT, false, whyItem, false},
		{"up from why?", whyItem, win.VK_UP, false, 25, false},
		{"down from why?", whyItem, win.VK_DOWN, false, sizeItem, false},
		{"down to the size", startItem, win.VK_DOWN, false, sizeItem, false},
		{"to a bigger size", sizeItem, win.VK_RIGHT, false, sizeItem + 1, false},
		{"to a smaller size", sizeItem + 1, win.VK_LEFT, false, sizeItem, false},
		{"left of the smallest size", sizeItem, win.VK_LEFT, false, sizeItem, false},
		{"right of the biggest size", sizeItem + sizeCount - 1, win.VK_RIGHT, false, sizeItem + sizeCount - 1, false},
		{"up from a size", sizeItem + 3, win.VK_UP, false, startItem, false},
		{"down to the buttons", sizeItem + 3, win.VK_DOWN, false, gamesItem, false},
		{"right from the last button", gamesItem, win.VK_RIGHT, false, gamesItem, false},
		{"to the middle button", gamesItem, win.VK_LEFT, false, clearItem, false},
		{"to the left button", clearItem, win.VK_LEFT, false, quitItem, false},
		{"left from the first button", quitItem, win.VK_LEFT, false, quitItem, false},
		{"back to the right", quitItem, win.VK_RIGHT, false, clearItem, false},
		{"up from the buttons", quitItem, win.VK_UP, false, sizeItem, false},
		{"down from the bottom", quitItem, win.VK_DOWN, false, quitItem, false},
		{"Tab", 29, win.VK_TAB, false, startItem, false},
		{"Tab to why?", startItem, win.VK_TAB, false, whyItem, false},
		{"Tab from why?", whyItem, win.VK_TAB, false, sizeItem, false},
		{"Tab from the end", gamesItem, win.VK_TAB, false, 0, false},
		{"Shift+Tab", startItem, win.VK_TAB, true, 29, false},
		{"Shift+Tab from the start", 0, win.VK_TAB, true, gamesItem, false},
		{"down to the update", sizeItem + 3, win.VK_DOWN, false, updateItem, true},
		{"down from the update", updateItem, win.VK_DOWN, false, gamesItem, true},
		{"up from the update", updateItem, win.VK_UP, false, sizeItem, true},
		{"left on the update", updateItem, win.VK_LEFT, false, updateItem, true},
		{"right on the update", updateItem, win.VK_RIGHT, false, updateItem, true},
		{"up to the update", clearItem, win.VK_UP, false, updateItem, true},
		{"Tab to the update", updateItem - 1, win.VK_TAB, false, updateItem, true},
		{"Tab from the update", updateItem, win.VK_TAB, false, quitItem, true},
		{"Tab without an update", updateItem - 1, win.VK_TAB, false, quitItem, false},
		{"Shift+Tab without an update", quitItem, win.VK_TAB, true, updateItem - 1, false},
	}
	for _, tt := range tests {
		if got := keyItem(tt.from, tt.key, tt.back, len(sizes), tt.update); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

// The arrows alone reach everything that's shown, and so does Tab, either way. No key
// leaves the menu or goes to a size that isn't shown.
func TestKeysReachEverything(t *testing.T) {
	for _, update := range []bool{false, true} {
		testKeysReachEverything(t, update)
	}
}

func testKeysReachEverything(t *testing.T, update bool) {
	t.Helper()
	type press struct {
		key  int
		back bool
	}
	for shown := 1; shown <= len(sizes); shown++ {
		for name, presses := range map[string][]press{
			"the arrows": {{win.VK_LEFT, false}, {win.VK_RIGHT, false}, {win.VK_UP, false}, {win.VK_DOWN, false}},
			"Tab":        {{win.VK_TAB, false}},
			"Shift+Tab":  {{win.VK_TAB, true}},
		} {
			seen := map[menuItem]bool{}
			next := []menuItem{0}
			for len(next) > 0 {
				from := next[0]
				next = next[1:]
				if from < 0 || from >= itemCount || from >= sizeItem+menuItem(shown) && from < updateItem || from == updateItem && !update {
					t.Fatalf("%d sizes: %s: a key goes to item %d", shown, name, from)
				}
				if seen[from] {
					continue
				}
				seen[from] = true
				for _, p := range presses {
					next = append(next, keyItem(from, p.key, p.back, shown, update))
				}
			}
			want := int(itemCount) - len(sizes) + shown
			if !update {
				want--
			}
			if len(seen) != want {
				t.Errorf("%d sizes: %s: reached %d of %d items", shown, name, len(seen), want)
			}
		}
	}
}
