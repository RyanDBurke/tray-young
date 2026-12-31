package tray

import (
	"fmt"
	"image"
	"slices"
	"testing"
)

// night is a view with some games, the first of them of the user's teams, on a
// screen with room for everything.
func night(count, mine int, message string) view {
	v := view{message: message}
	for i := range count {
		v.tiles = append(v.tiles, tile{mine: i < mine})
	}
	if count == 0 {
		v.empty = "No games today"
	}
	return v.fit(fullRows)
}

func TestLayOut(t *testing.T) {
	tests := []struct {
		name                string
		v                   view
		height              int // at 100% scaling
		wide                int
		lastColumn, lastRow int
	}{
		{"none", night(0, 0, ""), 8 + 96 + 8 + 32 + 8, 0, 0, 0},
		{"one", night(1, 0, ""), 8 + 46 + 8 + 32 + 8, 0, 0, 0},
		{"one of the user's", night(1, 1, ""), 8 + 46 + 8 + 32 + 8, 1, 0, 0},
		{"two", night(2, 0, ""), 8 + 46 + 8 + 32 + 8, 0, 1, 0},
		{"one of two is the user's", night(2, 1, ""), 8 + 96 + 8 + 32 + 8, 1, 0, 1},
		{"two of the user's", night(3, 2, ""), 8 + 146 + 8 + 32 + 8, 2, 0, 2},
		{"a message", night(2, 0, "Scores from 8:00 PM"), 8 + 16 + 8 + 46 + 8 + 32 + 8, 0, 1, 0},
		{"a full day", night(15, 0, ""), 452, 0, 0, 7},
		{"a full day with one of the user's", night(15, 1, "Scores from 8:00 PM"), 476, 1, 1, 7},
		{"a full day with three of the user's", night(15, 3, "Scores from 8:00 PM"), 526, 3, 1, 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := layOut(tt.v, false, 96)
			if l.size != image.Pt(372, tt.height) {
				t.Errorf("size: got %v, want 372 by %d", l.size, tt.height)
			}
			if len(l.tiles) != len(tt.v.tiles) {
				t.Fatalf("got %d tiles, want %d", len(l.tiles), len(tt.v.tiles))
			}
			for i, box := range l.tiles {
				width := 176
				if i < tt.wide {
					width = 356
				}
				if box.Size() != image.Pt(width, 46) {
					t.Errorf("tile %d is %v, want it %d wide", i, box.Size(), width)
				}
			}
			if n := len(l.tiles); n > 0 {
				last := l.tiles[n-1].Min.Sub(l.tiles[0].Min)
				if want := image.Pt(tt.lastColumn*180, tt.lastRow*50); last != want {
					t.Errorf("the last tile is %v from the first, want %v", last, want)
				}
			}
		})
	}
}

// Nothing overlaps or leaves the popup, at any scaling.
func TestLayOutParts(t *testing.T) {
	for _, dpi := range everyDPI() {
		for _, v := range []view{night(0, 0, ""), night(0, 0, "old"), night(1, 1, ""), night(6, 1, "old"), night(15, 0, "old"), night(15, 1, ""), night(15, 3, "")} {
			for _, onTop := range []bool{false, true} {
				l := layOut(v, onTop, dpi)
				parts := append([]image.Rectangle{l.picker}, l.tiles...)
				for _, box := range []image.Rectangle{l.message, l.empty} {
					if !box.Empty() {
						parts = append(parts, box)
					}
				}
				inside := image.Rectangle{Max: l.size}.Inset(scale(pad, dpi))
				for i, a := range parts {
					if a.Empty() || !a.In(inside) {
						t.Errorf("%d DPI, %d games: %v isn't inside %v", dpi, len(v.tiles), a, inside)
					}
					for _, b := range parts[:i] {
						if a.Overlaps(b) {
							t.Errorf("%d DPI, %d games: %v overlaps %v", dpi, len(v.tiles), a, b)
						}
					}
				}
				if (v.message == "") != l.message.Empty() || (v.empty == "") != l.empty.Empty() {
					t.Errorf("%d DPI: the message is at %v and the text for no games at %v", dpi, l.message, l.empty)
				}
				if most := roomSize(fullRows, dpi); l.size.X != most.X || l.size.Y > most.Y {
					t.Errorf("%d DPI, %d games: %v is more than a full day's %v", dpi, len(v.tiles), l.size, most)
				}
			}
		}
	}
}

func TestDays(t *testing.T) {
	for _, onTop := range []bool{false, true} {
		l := layOut(night(4, 0, ""), onTop, 96)
		for i, box := range l.days {
			middle := box.Min.Add(box.Max).Div(2)
			if day, ok := l.dayAt(middle); !ok || day != whichDay(i) {
				t.Errorf("on top %v: clicking %s gives %v, %v", onTop, dayNames[i], day, ok)
			}
			if !box.In(l.picker) || box.Dy() != 32 {
				t.Errorf("on top %v: %s is at %v, in %v", onTop, dayNames[i], box, l.picker)
			}
		}
		if !l.gear.In(l.picker) || l.gear.Size() != image.Pt(32, 32) || l.gear.Min.X != l.days[tomorrow].Max.X+buttonsGap {
			t.Errorf("on top %v: the gear is at %v, in %v", onTop, l.gear, l.picker)
		}
		if (l.picker.Max.Y <= l.tiles[0].Min.Y) != onTop {
			t.Errorf("on top %v: the days are at %v", onTop, l.picker)
		}
		for _, at := range []image.Point{l.tiles[0].Min, {l.size.X / 2, 1}, {1, l.days[0].Min.Y + 1}, {-5, -5}, l.gear.Min} {
			if day, ok := l.dayAt(at); ok {
				t.Errorf("on top %v: clicking at %v gives %s", onTop, at, dayNames[day])
			}
		}
	}
	if _, ok := (layout{}).dayAt(image.Point{}); ok {
		t.Error("a closed popup has days")
	}
}

func TestPlace(t *testing.T) {
	full := image.Pt(200, 300)
	bottom, top := image.Rect(0, 0, 1920, 1032), image.Rect(0, 48, 1920, 1080)
	left, right := image.Rect(62, 0, 1920, 1080), image.Rect(0, 0, 1858, 1080)
	tests := []struct {
		name       string
		icon, work image.Rectangle
		want       image.Point
		daysOnTop  bool
	}{
		{"taskbar at the bottom", image.Rect(1500, 1032, 1532, 1080), bottom, image.Pt(1416, 724), false},
		{"near the corner", image.Rect(1880, 1032, 1912, 1080), bottom, image.Pt(1712, 724), false},
		{"taskbar at the top", image.Rect(1500, 0, 1532, 48), top, image.Pt(1416, 56), true},
		{"taskbar on the left", image.Rect(0, 800, 62, 832), left, image.Pt(70, 532), false},
		{"taskbar on the left, icon near the top", image.Rect(0, 100, 62, 132), left, image.Pt(70, 100), true},
		{"taskbar on the right", image.Rect(1858, 1000, 1920, 1032), right, image.Pt(1650, 732), false},
		{"overflow area", image.Rect(1500, 950, 1532, 982), bottom, image.Pt(1416, 642), false},
		{"overflow area under a top taskbar", image.Rect(1500, 100, 1532, 132), top, image.Pt(1416, 140), true},
		{"a screen to the left", image.Rect(-420, 1032, -388, 1080), image.Rect(-1920, 0, 0, 1032), image.Pt(-504, 724), false},
	}
	for _, tt := range tests {
		got, daysOnTop := place(full, tt.icon, tt.work, screenGap)
		if got.Min != tt.want || got.Size() != full || daysOnTop != tt.daysOnTop {
			t.Errorf("%s: got %v, days on top %v; want it at %v, %v", tt.name, got, daysOnTop, tt.want, tt.daysOnTop)
		}
	}
}

// windowsDPI is Windows' own scalings, from 100% to 300%.
var windowsDPI = []int{96, 120, 144, 168, 192, 240, 288}

// everyDPI returns every scaling that the popup and the menu can be drawn at: each
// size, at each of Windows' scalings.
func everyDPI() (all []int) {
	for _, dpi := range windowsDPI {
		for _, size := range sizes {
			all = append(all, sizedDPI(size, dpi))
		}
	}
	slices.Sort(all)
	return slices.Compact(all)
}

// forEachScreen calls test for the usual screens at each scaling they're used at,
// with the taskbar on any side and with the icon in the overflow area, and with each
// size that can be picked there. dpi is the scaling with that size.
func forEachScreen(test func(name string, dpi int, icon, work image.Rectangle)) {
	for _, screen := range []struct {
		size   image.Point
		maxDPI int
	}{
		{image.Pt(1366, 768), 120}, {image.Pt(1920, 1080), 192}, {image.Pt(2560, 1440), 240}, {image.Pt(3840, 2160), 288},
	} {
		for _, dpi := range windowsDPI {
			if dpi > screen.maxDPI {
				continue
			}
			bar, w, h := scale(48, dpi), screen.size.X, screen.size.Y
			for name, at := range map[string]struct{ icon, work image.Rectangle }{
				"bottom":     {image.Rect(w-300, h-bar, w-300+bar, h), image.Rect(0, 0, w, h-bar)},
				"top":        {image.Rect(w-300, 0, w-300+bar, bar), image.Rect(0, bar, w, h)},
				"left":       {image.Rect(0, h-200, bar, h-200+bar), image.Rect(bar, 0, w, h)},
				"right":      {image.Rect(w-bar, h-200, w, h-200+bar), image.Rect(0, 0, w-bar, h)},
				"right, top": {image.Rect(w-bar, 200, w, 200+bar), image.Rect(0, 0, w-bar, h)},
				"overflow":   {image.Rect(w-400, h-3*bar, w-400+bar, h-2*bar), image.Rect(0, 0, w, h-bar)},
			} {
				for _, size := range sizes {
					if chooseSize(size, dpi, at.work).now == size {
						test(fmt.Sprintf("%v at %d DPI, %s, %d%%", screen.size, dpi, name, size), sizedDPI(size, dpi), at.icon, at.work)
					}
				}
			}
		}
	}
}

// Wherever the icon is, the popup is all on the screen and clear of the icon,
// has every game of a full day, and keeps the day selector in the same place
// whichever day is shown.
func TestPopupFits(t *testing.T) {
	const message = "Scores from 8:15 PM. 1 game couldn't be read"
	forEachScreen(func(name string, dpi int, icon, work image.Rectangle) {
		gap := scale(screenGap, dpi)
		rows := roomForRows(work.Dy()-2*gap, dpi)
		// A row for each of the user's games on a full day takes 526 pixels at
		// 100%, and the gaps 16. The usual 1080p at 200% and 1440p at 250% have
		// less. Rounding each part down can save a few.
		const need, rounding = 526 + 16, 12
		if high := work.Dy() * 96 / dpi; high >= need && rows < fullRows || high < need-rounding && rows == fullRows {
			t.Errorf("%s: room for %d rows", name, rows)
		}
		var selector image.Rectangle // on the screen
		for _, v := range []view{
			night(15, 0, message), night(15, 1, message), night(15, 2, message), night(15, 3, message),
			night(15, 1, ""), night(7, 0, ""), night(1, 0, ""), night(0, 0, ""),
		} {
			v = v.fit(rows)
			if n := len(v.tiles); n > 0 && v.tiles[n-1].more != "" {
				t.Errorf("%s: no room for %d games in %d rows", name, len(v.tiles), rows)
			}
			room, daysOnTop := place(roomSize(rows, dpi), icon, work, gap)
			l := layOut(v, daysOnTop, dpi)
			got := shorten(room, l.size.Y, daysOnTop)

			if !got.In(work) || got.Overlaps(icon) {
				t.Errorf("%s, %d games: %v isn't on the screen or covers the icon", name, len(v.tiles), got)
			}
			if got.Size() != l.size {
				t.Errorf("%s, %d games: the size is %v, want %v", name, len(v.tiles), got.Size(), l.size)
			}
			days := l.picker.Add(got.Min)
			if selector.Empty() {
				selector = days
			}
			if days != selector {
				t.Errorf("%s, %d games: the selector moved from %v to %v", name, len(v.tiles), selector, days)
			}
		}
	})
}

// On a screen too small for a full day, the selector is still on it.
func TestPopupOnATinyScreen(t *testing.T) {
	const dpi = 288
	icon, work := image.Rect(800, 624, 944, 768), image.Rect(0, 0, 1366, 624)
	gap := scale(screenGap, dpi)
	rows := roomForRows(work.Dy()-2*gap, dpi)
	if rows < leastRows || rows >= fullRows {
		t.Fatalf("room for %d rows", rows)
	}
	v := night(15, 1, "Scores from 8:15 PM").fit(rows)
	room, daysOnTop := place(roomSize(rows, dpi), icon, work, gap)
	got := shorten(room, layOut(v, daysOnTop, dpi).size.Y, daysOnTop)
	if !got.In(work) || got.Overlaps(icon) {
		t.Errorf("%v isn't on the screen %v", got, work)
	}
}
