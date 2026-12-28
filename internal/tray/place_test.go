package tray

import (
	"image"
	"slices"
	"testing"
)

// textWidth pretends every letter is 7 pixels wide at 100% scaling.
func textWidth(dpi int) func(string) int {
	return func(s string) int { return len(s) * scale(7, dpi) }
}

func TestLayOut(t *testing.T) {
	game := row{cells: [columns]string{"LAL", "88", "PHX", "102", "Q3 4:44"}}
	l := layOut([]row{game, {text: "Last night"}}, false, 15, 96, textWidth(96))
	if want := image.Pt(l.left[colStatus]+l.width[colStatus]+sidePad, 2*23+2*edgePad); l.size != want {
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
	// A clock or a score getting shorter mustn't change the size.
	shorter := row{cells: [columns]string{"LAL", "8", "PHX", "9", "Q3"}}
	if got := layOut([]row{shorter, {text: "Last night"}}, false, 15, 96, textWidth(96)); got.size != l.size {
		t.Errorf("with shorter texts: got %v, want %v", got.size, l.size)
	}
	// Without games, it's only as wide as the text.
	if got := layOut([]row{{text: "No games today"}}, true, 15, 96, textWidth(96)); got.size != image.Pt(14*7+2*sidePad, 19+2*edgePad) {
		t.Errorf("text only: got %v", got.size)
	}
}

func TestPlace(t *testing.T) {
	size := image.Pt(200, 300)
	bottom, top := image.Rect(0, 0, 1920, 1032), image.Rect(0, 48, 1920, 1080)
	left, right := image.Rect(62, 0, 1920, 1080), image.Rect(0, 0, 1858, 1080)
	tests := []struct {
		name       string
		icon, work image.Rectangle
		want       image.Point
	}{
		{"taskbar at the bottom", image.Rect(1500, 1032, 1532, 1080), bottom, image.Pt(1416, 724)},
		{"near the corner", image.Rect(1880, 1032, 1912, 1080), bottom, image.Pt(1712, 724)},
		{"taskbar at the top", image.Rect(1500, 0, 1532, 48), top, image.Pt(1416, 56)},
		{"taskbar on the left", image.Rect(0, 800, 62, 832), left, image.Pt(70, 666)},
		{"taskbar on the right", image.Rect(1858, 1000, 1920, 1032), right, image.Pt(1650, 772)},
		{"overflow area", image.Rect(1500, 950, 1532, 982), bottom, image.Pt(1416, 642)},
		{"overflow area under a top taskbar", image.Rect(1500, 100, 1532, 132), top, image.Pt(1416, 140)},
		{"a screen to the left", image.Rect(-420, 1032, -388, 1080), image.Rect(-1920, 0, 0, 1032), image.Pt(-504, 724)},
	}
	for _, tt := range tests {
		if got := place(size, tt.icon, tt.work, screenGap); got.Min != tt.want || got.Size() != size {
			t.Errorf("%s: got %v, want it at %v", tt.name, got, tt.want)
		}
	}
}

// Wherever the icon is, the popup is all on the screen and clear of the icon,
// and has all of today's games. It has last night's too on the busiest nights
// of a real season, which have 20 games in all.
func TestPopupFits(t *testing.T) {
	textHeights := map[int]int{96: 15, 120: 20, 144: 25, 168: 30, 192: 32, 240: 41, 288: 48} // measured
	screens := []struct {
		size   image.Point
		maxDPI int
	}{
		{image.Pt(1366, 768), 120}, {image.Pt(1920, 1080), 192}, {image.Pt(2560, 1440), 240}, {image.Pt(3840, 2160), 288},
	}
	game := row{cells: [columns]string{"LAL", "120", "PHX", "118", "Final/2OT"}}

	for _, screen := range screens {
		for dpi, textHeight := range textHeights {
			if dpi > screen.maxDPI {
				continue
			}
			bar, w, h := scale(48, dpi), screen.size.X, screen.size.Y
			for name, at := range map[string]struct{ icon, work image.Rectangle }{
				"bottom":   {image.Rect(w-300, h-bar, w-300+bar, h), image.Rect(0, 0, w, h-bar)},
				"top":      {image.Rect(w-300, 0, w-300+bar, bar), image.Rect(0, bar, w, h)},
				"left":     {image.Rect(0, h-200, bar, h-200+bar), image.Rect(bar, 0, w, h)},
				"right":    {image.Rect(w-bar, h-200, w, h-200+bar), image.Rect(0, 0, w-bar, h)},
				"overflow": {image.Rect(w-400, h-3*bar, w-400+bar, h-2*bar), image.Rect(0, 0, w, h-bar)},
			} {
				for _, n := range []struct{ today, lastNight int }{{1, 0}, {15, 0}, {12, 8}, {8, 12}, {15, 15}} {
					gap := scale(screenGap, dpi)
					most, mostTight := rowsThatFit(at.work.Dy()-2*gap, textHeight, dpi)
					// Two lines above the games, for what can go wrong.
					today := append([]row{{text: "Scores from 8:15 PM"}, {text: "1 game couldn't be read"}}, slices.Repeat([]row{game}, n.today)...)
					rows, tight := joinRows(today, slices.Repeat([]row{game}, n.lastNight), most, mostTight)
					l := layOut(rows, tight, textHeight, dpi, textWidth(dpi))
					got := place(l.size, at.icon, at.work, gap)

					if !got.In(at.work) || got.Overlaps(at.icon) {
						t.Errorf("%v at %d DPI, %s, %v games: %v isn't on the screen or covers the icon", screen.size, dpi, name, n, got)
					}
					if len(rows) < len(today) {
						t.Errorf("%v at %d DPI, %s, %v games: only %d rows", screen.size, dpi, name, n, len(rows))
					}
					if n.today+n.lastNight <= 20 && n.lastNight > 0 && len(rows) != len(today)+1+n.lastNight {
						t.Errorf("%v at %d DPI, %s, %v games: last night's were cut to %d rows", screen.size, dpi, name, n, len(rows))
					}
				}
			}
		}
	}
}
