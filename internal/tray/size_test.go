package tray

import (
	"image"
	"slices"
	"testing"

	"github.com/RyanDBurke/tray-young/internal/art"
	"github.com/RyanDBurke/tray-young/internal/win"
)

func TestSizes(t *testing.T) {
	if !slices.IsSorted(sizes[:]) || !slices.Contains(sizes[:], normalSize) {
		t.Errorf("the sizes are %v", sizes)
	}
	for picked, want := range map[int]int{0: 100, 80: 80, 100: 100, 105: 100, 200: 200, -90: 100, 100000: 100} {
		if got := realSize(picked); got != want {
			t.Errorf("realSize(%d) is %d, want %d", picked, got, want)
		}
	}
}

func TestChooseSize(t *testing.T) {
	full := image.Rect(0, 0, 1920, 1032)    // 1080p at 100%
	at150 := image.Rect(0, 0, 1920, 1008)   // at 150%
	at200 := image.Rect(0, 0, 1920, 984)    // at 200%
	tiny := image.Rect(0, 0, 1366, 624)     // too small for a full day
	big := image.Rect(0, 0, 3840, 2160-48)  // 4K at 100%
	narrow := image.Rect(0, 0, 400, 100000) // high enough for any size
	tests := []struct {
		name        string
		picked, dpi int
		work        image.Rectangle
		want        sizeChoice
	}{
		{"the usual", 100, 96, full, sizeChoice{100, 5}},
		{"never picked", 0, 96, full, sizeChoice{100, 5}},
		{"the smallest", 80, 96, full, sizeChoice{80, 5}},
		{"the biggest", 200, 96, big, sizeChoice{200, 5}},
		{"150%", 100, 144, at150, sizeChoice{100, 3}},
		{"the biggest that fits", 125, 144, at150, sizeChoice{125, 3}},
		{"too big", 200, 144, at150, sizeChoice{125, 3}},
		{"no room for more than 100%", 150, 192, at200, sizeChoice{100, 2}},
		{"a tiny screen", 100, 288, tiny, sizeChoice{100, 2}},
		{"a narrow screen", 200, 96, narrow, sizeChoice{100, 2}},
	}
	for _, tt := range tests {
		if got := chooseSize(tt.picked, tt.dpi, tt.work); got != tt.want {
			t.Errorf("%s: got %+v, want %+v", tt.name, got, tt.want)
		}
	}
}

// 100% is what the app looked like before there were sizes.
func TestNormalSize(t *testing.T) {
	for _, dpi := range windowsDPI {
		if got := sizedDPI(normalSize, dpi); got != dpi {
			t.Errorf("%d DPI becomes %d", dpi, got)
		}
	}
}

// Lines don't vanish at the smaller sizes. The star's outline would also never be
// done, since it's drawn in steps as wide as the line.
func TestLinesShow(t *testing.T) {
	for _, dpi := range everyDPI() {
		for _, line := range []int{tileLine, chipLine, starLine, mineLine} {
			if scale(line, dpi) < 1 {
				t.Errorf("%d DPI: a line of %d is %d wide", dpi, line, scale(line, dpi))
			}
		}
	}
	if got := scale(0, 96); got != 0 {
		t.Errorf("0 becomes %d", got)
	}
}

// Clicking a basketball again in the same place never picks anything else, though it
// has moved: not another size, and not what's below.
func TestClickingASizeAgain(t *testing.T) {
	icon, work := image.Rect(3300, 2016, 3348, 2064), image.Rect(0, 0, 3840, 2016)
	for dpi, shown := range map[int]int{96: 5, 240: 4, 288: 3, 384: 2} {
		if got := chooseSize(normalSize, dpi, work).shown; got != shown {
			t.Errorf("%d DPI: there are %d sizes, want %d", dpi, got, shown)
		}
		for from := range shown {
			for to := range shown {
				testClickingASizeAgain(t, from, to, dpi, icon, work)
			}
		}
	}
}

func testClickingASizeAgain(t *testing.T, from, to, dpi int, icon, work image.Rectangle) {
	t.Helper()
	item := sizeItem + menuItem(to)
	m := &menu{open: true, icon: icon, work: work, lit: noItem}
	resize := func(size int) {
		m.size = chooseSize(size, dpi, work)
		m.dpi = sizedDPI(m.size.now, dpi)
		m.layout = layOutMenu(m.size.shown, m.updating != noUpdate, m.dpi)
		m.at, _ = place(m.layout.size, icon, work, scale(screenGap, m.dpi))
	}
	resize(sizes[from])
	m.picked = func(got menuItem) {
		if got != item {
			t.Fatalf("%d DPI, from %d%% to %d%%: picked item %d", dpi, sizes[from], sizes[to], got)
		}
		resize(sizes[to])
	}

	ball := m.layout.items[item].Add(m.at.Min)
	mouse := ball.Min.Add(ball.Max).Div(2)
	for i := range 4 {
		m.click(mouse.Add(image.Pt(i%2, 0))) // a hand isn't quite still
	}
	if m.size.now != sizes[to] {
		t.Errorf("%d DPI, from %d%% to %d%%: it's %d%%", dpi, sizes[from], sizes[to], m.size.now)
	}

	// Once the mouse has moved away, it's on what's there.
	quit := m.layout.items[quitItem].Add(m.at.Min)
	if got := m.itemUnder(quit.Min); got != quitItem {
		t.Errorf("%d DPI: the mouse on Quit app is on %d", dpi, got)
	}
	if got := m.itemUnder(mouse); got != m.layout.itemAt(mouse.Sub(m.at.Min)) {
		t.Errorf("%d DPI: back where it was, the mouse is on %d", dpi, got)
	}
}

func TestSizeOf(t *testing.T) {
	for i, want := range sizes {
		if got, ok := sizeOf(sizeItem + menuItem(i)); got != want || !ok {
			t.Errorf("item %d is for %d, %v; want %d", i, got, ok, want)
		}
	}
	for _, item := range []menuItem{noItem, 0, startItem, quitItem, gamesItem} {
		if got, ok := sizeOf(item); ok {
			t.Errorf("item %d is for %d", item, got)
		}
	}
}

// Everything can be drawn at every size, in both colors.
func TestDrawAtEverySize(t *testing.T) {
	for _, dpi := range everyDPI() {
		f, err := makeFonts(dpi)
		if err != nil {
			t.Fatal(err)
		}
		for _, colors := range []palette{darkPalette, lightPalette} {
			if err := win.Measure(func(c win.Canvas) {
				p := painter{Canvas: c, palette: colors, fonts: f, shapes: shapes{}, star: art.Star(scale(starSize, dpi)), dpi: dpi}
				var balls []*image.NRGBA
				for i := range sizes {
					balls = append(balls, art.Ball(ballSize(i, dpi)))
				}
				l := layOutMenu(len(balls), true, dpi)
				for updating := noUpdate; updating <= updateFailedAgain; updating++ {
					p.menu(l, []string{"DEN"}, true, normalSize, balls, updating, updateItem)
				}
				p.question(l.size, layOutQuestion(l.size, dpi), cancelItem)
				v := night(5, 1, "old")
				p.draw(v, layOut(v, false, dpi), today, true)
			}); err != nil {
				t.Fatal(err)
			}
		}
		f.delete()
	}
}
