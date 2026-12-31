package tray

import (
	"image"
	"slices"
	"testing"

	"github.com/RyanDBurke/tray-young/internal/win"
)

func TestWhy(t *testing.T) {
	whyClick := func(m *menu) { clickAt(m, middle(m.layout.items[whyItem])) }
	gotIt := func(m *menu) { clickAt(m, middle(m.why.gotIt)) }
	keys := func(keys ...int) func(*menu) { return func(m *menu) { press(m, keys...) } }
	onSwitch := func(m *menu) { m.lit = startItem }

	tests := []struct {
		name             string
		do               []func(*menu)
		picked           []menuItem
		open, explaining bool
	}{
		{"a click", []func(*menu){whyClick}, nil, true, true},
		{"a double click", []func(*menu){whyClick, whyClick}, nil, true, true},
		{"a click, then Got it", []func(*menu){whyClick, gotIt}, nil, true, false},
		{"a click, then a double click on Got it", []func(*menu){whyClick, gotIt, gotIt}, nil, true, false},
		{"Right, Enter", []func(*menu){onSwitch, keys(win.VK_RIGHT, win.VK_RETURN)}, nil, true, true},
		{"Tab, Space", []func(*menu){onSwitch, keys(win.VK_TAB, win.VK_SPACE)}, nil, true, true},
		{"Enter twice", []func(*menu){onSwitch, keys(win.VK_RIGHT, win.VK_RETURN, win.VK_RETURN)}, nil, true, false},
		{"a click, then Esc", []func(*menu){whyClick, keys(win.VK_ESCAPE)}, nil, true, false},
		{"a click, then Esc twice", []func(*menu){whyClick, keys(win.VK_ESCAPE, win.VK_ESCAPE)}, nil, false, false},
		{"a click, then Alt+F4", []func(*menu){whyClick, func(m *menu) { m.wndProc(0, win.WM_CLOSE, 0, 0) }}, nil, false, false},
		{"a click, then one elsewhere", []func(*menu){whyClick, func(m *menu) { m.wndProc(0, win.WM_ACTIVATE, win.WA_INACTIVE, 0) }}, nil, false, false},
		{"back to the switch", []func(*menu){whyClick, keys(win.VK_ESCAPE, win.VK_LEFT, win.VK_RETURN)}, []menuItem{startItem}, true, false},
	}
	for _, tt := range tests {
		m, picked := openTestMenu(96)
		for _, do := range tt.do {
			do(m)
		}
		if !slices.Equal(*picked, tt.picked) {
			t.Errorf("%s: picked %v, want %v", tt.name, *picked, tt.picked)
		}
		if m.open != tt.open || m.explaining != tt.explaining || m.asking {
			t.Errorf("%s: open is %v, explaining is %v and asking is %v, want %v, %v and false", tt.name, m.open, m.explaining, m.asking, tt.open, tt.explaining)
		}
	}
}

// While the box is open, only Got it can be clicked or lit up. The rest does nothing.
func TestWhyCoversTheMenu(t *testing.T) {
	m, picked := openTestMenu(96)
	m.explain()
	for y := 0; y < m.layout.size.Y; y += 4 {
		for x := 0; x < m.layout.size.X; x += 4 {
			at := image.Pt(x, y)
			if at.In(m.why.gotIt) {
				continue
			}
			clickAt(m, at)
			if len(*picked) > 0 || !m.explaining || m.asking || m.lit != noItem {
				t.Fatalf("a click at %v: picked %v, explaining is %v, asking is %v, and item %d is lit", at, *picked, m.explaining, m.asking, m.lit)
			}
		}
	}
	// With nothing lit, Enter does nothing, and the first key goes to Got it.
	press(m, win.VK_RETURN, 'A')
	if !m.explaining || m.lit != noItem {
		t.Errorf("Enter with nothing lit: explaining is %v, and item %d is lit", m.explaining, m.lit)
	}
	press(m, win.VK_DOWN)
	if m.lit != gotItItem {
		t.Errorf("the first key lights item %d, want Got it", m.lit)
	}
}

// All along the row, a click is either on why? or on the switch, never on both.
func TestWhyInItsRow(t *testing.T) {
	for _, dpi := range everyDPI() {
		l := layOutMenu(len(sizes), false, dpi)
		row, why := l.items[startItem], l.items[whyItem]
		if !why.In(row) || why.Dy() != row.Dy() {
			t.Errorf("%d DPI: why? is at %v, in a row at %v", dpi, why, row)
		}
		for _, y := range []int{row.Min.Y, middle(row).Y, row.Max.Y - 1} {
			for x := row.Min.X; x < row.Max.X; x++ {
				at, want := image.Pt(x, y), startItem
				if at.In(why) {
					want = whyItem
				}
				if got := l.itemAt(at); got != want {
					t.Fatalf("%d DPI: %v is on item %d, want %d", dpi, at, got, want)
				}
			}
		}
	}
}

func TestLayOutWhy(t *testing.T) {
	for _, dpi := range everyDPI() {
		l := layOutMenu(len(sizes), false, dpi)
		w := layOutWhy(l.size, dpi)
		if !w.box.In(image.Rectangle{Max: l.size}.Inset(scale(pad, dpi))) {
			t.Errorf("%d DPI: the box is at %v, in a menu of %v", dpi, w.box, l.size)
		}
		parts := append([]image.Rectangle{w.title, w.gotIt}, w.notes[:]...)
		for i, part := range parts {
			if part.Empty() || !part.In(w.box) {
				t.Errorf("%d DPI: part %d is at %v, in %v", dpi, i, part, w.box)
			}
			for j, other := range parts[:i] {
				if part.Overlaps(other) {
					t.Errorf("%d DPI: parts %d and %d overlap", dpi, j, i)
				}
			}
		}
		// Or a double click on why? could close the box again.
		if near := l.items[whyItem].Inset(-scale(heldRoom, dpi)); near.Overlaps(w.gotIt) {
			t.Errorf("%d DPI: Got it at %v is too close to why? at %v", dpi, w.gotIt, l.items[whyItem])
		}
	}
}
