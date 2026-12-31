package tray

import (
	"image"
	"slices"
	"testing"

	"github.com/RyanDBurke/tray-young/internal/win"
)

// openTestMenu returns an open menu that has no window and only notes what's picked,
// so that nothing is saved.
func openTestMenu(dpi int) (m *menu, picked *[]menuItem) {
	picked = new([]menuItem)
	m = &menu{open: true, lit: noItem, mouse: offScreen, dpi: dpi, size: sizeChoice{normalSize, len(sizes)}}
	m.picked = func(item menuItem) { *picked = append(*picked, item) }
	m.layout = layOutMenu(len(sizes), false, dpi)
	m.question, m.why = layOutQuestion(m.layout.size, dpi), layOutWhy(m.layout.size, dpi)
	m.at = image.Rectangle{Max: m.layout.size}.Add(image.Pt(300, 200))
	return m, picked
}

func middle(box image.Rectangle) image.Point { return box.Min.Add(box.Max).Div(2) }

// clickAt sends the menu a click at a point in it, as Windows does.
func clickAt(m *menu, at image.Point) {
	m.wndProc(0, win.WM_LBUTTONDOWN, 1, uintptr(at.Y<<16|at.X))
}

func press(m *menu, keys ...int) {
	for _, key := range keys {
		m.wndProc(0, win.WM_KEYDOWN, uintptr(key), 0)
	}
}

func TestQuitAsksFirst(t *testing.T) {
	quitApp := func(m *menu) { clickAt(m, middle(m.layout.items[quitItem])) }
	confirm := func(m *menu) { clickAt(m, middle(m.question.confirm)) }
	cancel := func(m *menu) { clickAt(m, middle(m.question.cancel)) }
	quitKey := func(m *menu) { m.lit = quitItem; press(m, win.VK_RETURN) }
	keys := func(keys ...int) func(*menu) { return func(m *menu) { press(m, keys...) } }

	yes := []menuItem{confirmItem}
	tests := []struct {
		name         string
		do           []func(*menu)
		picked       []menuItem
		open, asking bool
	}{
		{"a click", []func(*menu){quitApp}, nil, true, true},
		{"a double click", []func(*menu){quitApp, quitApp}, nil, true, true},
		{"a click, then Quit", []func(*menu){quitApp, confirm}, yes, true, true},
		{"a click, then Cancel", []func(*menu){quitApp, cancel}, nil, true, false},
		{"a click, then a double click on Cancel", []func(*menu){quitApp, cancel, cancel}, nil, true, false},
		{"a click, then Enter", []func(*menu){quitApp, keys(win.VK_RETURN)}, nil, true, false},
		{"Enter", []func(*menu){quitKey}, nil, true, true},
		{"Enter twice", []func(*menu){quitKey, keys(win.VK_RETURN)}, nil, true, false},
		{"Enter, Left, Enter", []func(*menu){quitKey, keys(win.VK_LEFT, win.VK_RETURN)}, yes, true, true},
		{"Enter, Tab, Space", []func(*menu){quitKey, keys(win.VK_TAB, win.VK_SPACE)}, yes, true, true},
		{"Enter, Esc", []func(*menu){quitKey, keys(win.VK_ESCAPE)}, nil, true, false},
		{"Enter, Esc, Esc", []func(*menu){quitKey, keys(win.VK_ESCAPE, win.VK_ESCAPE)}, nil, false, false},
		{"a click, then Alt+F4", []func(*menu){quitApp, func(m *menu) { m.wndProc(0, win.WM_CLOSE, 0, 0) }}, nil, false, false},
		{"a click, then one elsewhere", []func(*menu){quitApp, func(m *menu) { m.wndProc(0, win.WM_ACTIVATE, win.WA_INACTIVE, 0) }}, nil, false, false},
	}
	for _, tt := range tests {
		m, picked := openTestMenu(96)
		for _, do := range tt.do {
			do(m)
		}
		if !slices.Equal(*picked, tt.picked) {
			t.Errorf("%s: picked %v, want %v", tt.name, *picked, tt.picked)
		}
		if m.open != tt.open || m.asking != tt.asking {
			t.Errorf("%s: open is %v and asking is %v, want %v and %v", tt.name, m.open, m.asking, tt.open, tt.asking)
		}
	}
}

// Holding Enter down on Quit app doesn't answer the question.
func TestHeldEnter(t *testing.T) {
	m, picked := openTestMenu(96)
	m.lit = quitItem
	press(m, win.VK_RETURN)
	for range 5 {
		m.wndProc(0, win.WM_KEYDOWN, win.VK_RETURN, 1<<30)
	}
	if len(*picked) > 0 || !m.asking {
		t.Errorf("picked %v, and asking is %v", *picked, m.asking)
	}
}

// While it asks, only its two buttons can be clicked or lit up. The rest does nothing.
func TestQuestionCoversTheMenu(t *testing.T) {
	m, picked := openTestMenu(96)
	m.ask()
	step := image.Pt(4, 4)
	for y := 0; y < m.layout.size.Y; y += step.Y {
		for x := 0; x < m.layout.size.X; x += step.X {
			at := image.Pt(x, y)
			if at.In(m.question.confirm) || at.In(m.question.cancel) {
				continue
			}
			clickAt(m, at)
			if len(*picked) > 0 || !m.asking || m.lit != noItem {
				t.Fatalf("a click at %v: picked %v, asking is %v, and item %d is lit", at, *picked, m.asking, m.lit)
			}
		}
	}
	// With nothing lit, Enter does nothing, and the first key goes to Cancel.
	press(m, win.VK_RETURN)
	if len(*picked) > 0 || !m.asking {
		t.Errorf("Enter with nothing lit: picked %v, and asking is %v", *picked, m.asking)
	}
	press(m, win.VK_LEFT)
	if m.lit != cancelItem {
		t.Errorf("the first key lights item %d, want Cancel", m.lit)
	}
}

func TestLayOutQuestion(t *testing.T) {
	for _, dpi := range everyDPI() {
		l := layOutMenu(len(sizes), false, dpi)
		q := layOutQuestion(l.size, dpi)
		if !q.box.In(image.Rectangle{Max: l.size}.Inset(scale(pad, dpi))) {
			t.Errorf("%d DPI: the question is at %v, in a menu of %v", dpi, q.box, l.size)
		}
		parts := []image.Rectangle{q.title, q.note, q.confirm, q.cancel}
		for i, part := range parts {
			if part.Empty() || !part.In(q.box) {
				t.Errorf("%d DPI: part %d is at %v, in %v", dpi, i, part, q.box)
			}
			for j, other := range parts[:i] {
				if part.Overlaps(other) {
					t.Errorf("%d DPI: parts %d and %d overlap", dpi, j, i)
				}
			}
		}
		if wider := q.cancel.Dx() - q.confirm.Dx(); wider < 0 || wider > 1 || q.confirm.Dy() != q.cancel.Dy() { // 1 from rounding
			t.Errorf("%d DPI: Quit is %v, and Cancel is %v", dpi, q.confirm.Size(), q.cancel.Size())
		}
		// Or a double click on Quit app could answer the question.
		if near := l.items[quitItem].Inset(-scale(heldRoom, dpi)); near.Overlaps(q.box) {
			t.Errorf("%d DPI: the question at %v is too close to Quit app at %v", dpi, q.box, l.items[quitItem])
		}
		for item, at := range map[menuItem]image.Point{confirmItem: middle(q.confirm), cancelItem: middle(q.cancel), noItem: middle(q.title)} {
			if got := q.itemAt(at); got != item {
				t.Errorf("%d DPI: %v is on item %d, want %d", dpi, at, got, item)
			}
		}
	}
}

func TestQuestionKey(t *testing.T) {
	tests := []struct {
		name string
		from menuItem
		key  int
		want menuItem
	}{
		{"the first key", noItem, win.VK_LEFT, cancelItem},
		{"Tab first", noItem, win.VK_TAB, cancelItem},
		{"another key first", noItem, 'A', noItem},
		{"another key", confirmItem, 'A', confirmItem},
		{"left", cancelItem, win.VK_LEFT, confirmItem},
		{"left from the first", confirmItem, win.VK_LEFT, confirmItem},
		{"right", confirmItem, win.VK_RIGHT, cancelItem},
		{"right from the last", cancelItem, win.VK_RIGHT, cancelItem},
		{"Tab", cancelItem, win.VK_TAB, confirmItem},
		{"Tab again", confirmItem, win.VK_TAB, cancelItem},
		{"up", confirmItem, win.VK_UP, confirmItem},
		{"down", cancelItem, win.VK_DOWN, cancelItem},
	}
	for _, tt := range tests {
		if got := questionKey(tt.from, tt.key); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}
