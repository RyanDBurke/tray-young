package tray

import (
	"image"
	"slices"
	"testing"
	"unicode/utf8"
)

// textWidth pretends every letter is 7 pixels wide at 100% scaling.
func textWidth(dpi int) func(string) int {
	return func(s string) int { return utf8.RuneCountInString(s) * scale(7, dpi) }
}

func TestLayOut(t *testing.T) {
	game := row{cells: [columns]string{"LAL", "88", "PHX", "102", "Q3 4:44"}}
	l := layOut([]row{game}, false, 15, 96, textWidth(96)).withRows(2, false)
	if want := image.Pt(l.left[colStatus]+l.width[colStatus]+sidePad, 2*23+daysGap+23+2*edgePad); l.size != want {
		t.Errorf("size: got %v, want %v", l.size, want)
	}
	for col := 1; col < columns; col++ {
		if end := l.left[col-1] + l.width[col-1]; l.left[col] < end+scoreGap {
			t.Errorf("column %d starts at %d, too close to the one before, which ends at %d", col, l.left[col], end)
		}
	}
	// A team has its color on both sides of its abbreviation.
	if got := l.width[colAway]; got != 3*7+2*chipPad || l.width[colHome] != got {
		t.Errorf("the teams are %d and %d wide", got, l.width[colHome])
	}
	// Every day is as wide, whatever its games are and whether it has any.
	for name, rows := range map[string][]row{
		"no games": {{text: "No games yesterday"}},
		"loading":  {{text: "Getting yesterday's games…"}},
		"failed":   {{text: "Can't get yesterday's games"}},
		"shorter":  {{cells: [columns]string{"LAL", "8", "PHX", "9", "Q3"}}},
		"longer":   {{cells: [columns]string{"LAL", "120", "PHX", "118", "Final/2OT"}}},
	} {
		if got := layOut(rows, false, 15, 96, textWidth(96)); got.size.X != l.size.X {
			t.Errorf("%s: %d wide, want %d", name, got.size.X, l.size.X)
		}
	}
	// It grows for a text that's wider than usual.
	if got := layOut([]row{{text: string(make([]byte, 100))}}, false, 15, 96, textWidth(96)); got.size.X != 100*7+2*sidePad {
		t.Errorf("long text: %d wide", got.size.X)
	}
}

func TestDays(t *testing.T) {
	base := layOut(nil, false, 15, 96, textWidth(96))
	for _, onTop := range []bool{false, true} {
		l := base.withRows(4, onTop)
		rows := image.Rect(0, l.top, l.size.X, l.top+4*l.rowHeight)
		for i, box := range l.days {
			middle := box.Min.Add(box.Max).Div(2)
			if day, ok := l.dayAt(middle); !ok || day != whichDay(i) {
				t.Errorf("on top %v: clicking %s gives %v, %v", onTop, dayNames[i], day, ok)
			}
			if box.Overlaps(rows) || !box.In(image.Rectangle{Max: l.size}) {
				t.Errorf("on top %v: %s is at %v, rows at %v, size %v", onTop, dayNames[i], box, rows, l.size)
			}
			if (box.Max.Y <= rows.Min.Y) != onTop {
				t.Errorf("on top %v: %s is on the wrong side", onTop, dayNames[i])
			}
			if box.Dx() < 7*len(dayNames[i])+2*dayPad {
				t.Errorf("%s doesn't fit in %v", dayNames[i], box)
			}
		}
		for _, at := range []image.Point{{l.size.X / 2, l.top + 1}, {l.size.X / 2, 1}, {1, l.days[0].Min.Y + 1}, {-5, -5}} {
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

// Wherever the icon is, the popup is all on the screen and clear of the icon,
// has every game of a full day, and keeps the day selector in the same place
// whichever day is shown.
func TestPopupFits(t *testing.T) {
	textHeights := map[int]int{96: 15, 120: 20, 144: 25, 168: 30, 192: 32, 240: 41, 288: 48} // measured
	screens := []struct {
		size   image.Point
		maxDPI int
	}{
		{image.Pt(1366, 768), 120}, {image.Pt(1920, 1080), 192}, {image.Pt(2560, 1440), 240}, {image.Pt(3840, 2160), 288},
	}
	game := row{cells: [columns]string{"LAL", "120", "PHX", "118", "Final/2OT"}}
	// Two lines above the games, for what can go wrong.
	full := append([]row{{text: "Scores from 8:15 PM"}, {text: "1 game couldn't be read"}}, slices.Repeat([]row{game}, 15)...)

	for _, screen := range screens {
		for dpi, textHeight := range textHeights {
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
				gap := scale(screenGap, dpi)
				most, tight := roomForRows(at.work.Dy()-2*gap, textHeight, dpi)
				if most != fullDay {
					t.Errorf("%v at %d DPI, %s: room for only %d rows", screen.size, dpi, name, most)
				}
				var selector image.Rectangle // on the screen
				for _, rows := range [][]row{full, full[2:], full[:7], full[2:3], {{text: "No games today"}}} {
					l := layOut(rows, tight, textHeight, dpi, textWidth(dpi))
					room, daysOnTop := place(l.withRows(most, false).size, at.icon, at.work, gap)
					l = l.withRows(len(rows), daysOnTop)
					got := shorten(room, l.size.Y, daysOnTop)

					if !got.In(at.work) || got.Overlaps(at.icon) {
						t.Errorf("%v at %d DPI, %s, %d rows: %v isn't on the screen or covers the icon", screen.size, dpi, name, len(rows), got)
					}
					if got.Size() != l.size {
						t.Errorf("%v at %d DPI, %s, %d rows: the size is %v, want %v", screen.size, dpi, name, len(rows), got.Size(), l.size)
					}
					days := l.days[0].Union(l.days[2]).Add(got.Min)
					if selector.Empty() {
						selector = days
					}
					if days != selector {
						t.Errorf("%v at %d DPI, %s, %d rows: the selector moved from %v to %v", screen.size, dpi, name, len(rows), selector, days)
					}
				}
			}
		}
	}
}

// On a screen too small for a full day, the selector is still on it.
func TestPopupOnATinyScreen(t *testing.T) {
	const dpi, textHeight = 288, 48
	icon, work := image.Rect(800, 624, 944, 768), image.Rect(0, 0, 1366, 624)
	gap := scale(screenGap, dpi)
	most, tight := roomForRows(work.Dy()-2*gap, textHeight, dpi)
	if most < 1 || most >= fullDay || !tight {
		t.Fatalf("room for %d rows, tight %v", most, tight)
	}
	l := layOut(nil, tight, textHeight, dpi, textWidth(dpi)).withRows(most, false)
	if room, _ := place(l.size, icon, work, gap); !room.In(work) || room.Overlaps(icon) {
		t.Errorf("%v isn't on the screen %v", room, work)
	}
}
