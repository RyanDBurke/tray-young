package tray

import (
	"image"
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/win"
)

var (
	askScreen   = Screen{Title: "Tray Young", Note: "Version 0.2.0 is installed.\nThis is 0.3.0.", Buttons: []string{Cancel, "Install"}}
	teamsScreen = Screen{Title: "Pick your favorites", Teams: true, Buttons: []string{"Skip", "Done"}}
	whereScreen = Screen{Title: "Tray Young is running", Good: true, Where: true, Buttons: []string{"Got it"}}
	dangerous   = Screen{Title: "Uninstall Tray Young?", Danger: true, Buttons: []string{"Uninstall", Cancel}}
)

func TestScreenLayout(t *testing.T) {
	for _, dpi := range windowsDPI {
		for _, s := range []Screen{askScreen, teamsScreen, whereScreen, dangerous} {
			notes := 0
			if s.Note != "" {
				notes = 2
			}
			l := layOutScreen(s, notes, dpi)
			parts := slices.Concat([]image.Rectangle{l.ball, l.title, l.panel}, l.notes, l.teams, l.buttons)
			inside := image.Rectangle{Max: l.size}.Inset(scale(pad, dpi))
			for i, part := range parts {
				if !part.In(inside) {
					t.Errorf("%s at %d: part %d is outside: %v", s.Title, dpi, i, part)
				}
				for j, other := range parts[:i] {
					if part.Overlaps(other) {
						t.Errorf("%s at %d: parts %d and %d overlap", s.Title, dpi, i, j)
					}
				}
			}
			if len(l.buttons) != len(s.Buttons) || (len(l.teams) == teamCount) != s.Teams || l.panel.Empty() == s.Where {
				t.Errorf("%s at %d: it has the wrong parts", s.Title, dpi)
			}
			for i, box := range l.buttons {
				if got := l.itemAt(box.Min.Add(box.Size().Div(2))); got != firstButton+screenItem(i) {
					t.Errorf("%s at %d: button %d is item %d", s.Title, dpi, i, got)
				}
			}
			if s.Teams && l.itemAt(l.teams[7].Min) != 7 {
				t.Errorf("at %d, team 7 isn't where it's drawn", dpi)
			}
			if l.itemAt(l.title.Min) != noScreenItem {
				t.Errorf("%s at %d: the title can be picked", s.Title, dpi)
			}
		}
	}
}

func TestScreenTextFits(t *testing.T) {
	for _, dpi := range windowsDPI {
		a, err := makeScreenArt(dpi)
		if err != nil {
			t.Fatal(err)
		}
		err = win.Measure(func(c win.Canvas) {
			p := painter{Canvas: c, fonts: a.fonts, dpi: dpi}
			l := layOutScreen(whereScreen, 0, dpi)
			if got, room := p.whereWidth(a.smallBall), l.panel.Dx()-2*scale(buttonRadius, dpi); got > room {
				t.Errorf("at %d, where to find the app is %d wide, and %d fits", dpi, got, room)
			}
			first := p.TextSize(a.fonts.day, bullet+hiddenWord+hiddenText).X
			if got := p.whereWidth(a.smallBall); first > got {
				t.Errorf("at %d, the line above the widest is wider: %d and %d", dpi, first, got)
			}
			for _, title := range []string{"Uninstall Tray Young?", "Tray Young didn't start", "It couldn't be uninstalled"} {
				if got := p.TextSize(a.title, title).X; got > l.title.Dx() {
					t.Errorf("at %d, %q is %d wide, and %d fits", dpi, title, got, l.title.Dx())
				}
			}
			// The font has some empty space above and below its letters, which can go into
			// the gaps around the title.
			if p.TextSize(a.title, "Jy").Y > l.title.Dy()+scale(noteSpace, dpi) || p.TextSize(a.fonts.day, "Jy").Y > l.where.Dy() {
				t.Errorf("at %d, a line isn't high enough", dpi)
			}
		})
		if err != nil {
			t.Fatal(err)
		}
		a.delete()
	}
}

func TestScreenKeys(t *testing.T) {
	const skip, done = firstButton, firstButton + 1
	for _, tt := range []struct {
		name string
		s    Screen
		from screenItem
		key  int
		back bool
		want screenItem
	}{
		{"right", askScreen, skip, win.VK_RIGHT, false, done},
		{"right at the end", askScreen, done, win.VK_RIGHT, false, done},
		{"left", askScreen, done, win.VK_LEFT, false, skip},
		{"left at the end", askScreen, skip, win.VK_LEFT, false, skip},
		{"Tab goes around", askScreen, done, win.VK_TAB, false, skip},
		{"Shift+Tab goes around", askScreen, skip, win.VK_TAB, true, done},
		{"up, without teams", askScreen, done, win.VK_UP, false, done},
		{"one button", whereScreen, firstButton, win.VK_TAB, false, firstButton},
		{"another key", askScreen, done, 'A', false, done},
		{"up to the teams", teamsScreen, done, win.VK_UP, false, 25},
		{"down a team", teamsScreen, 3, win.VK_DOWN, false, 8},
		{"up a team", teamsScreen, 8, win.VK_UP, false, 3},
		{"up at the top", teamsScreen, 3, win.VK_UP, false, 3},
		{"down to the buttons", teamsScreen, 27, win.VK_DOWN, false, done},
		{"left at a row's start", teamsScreen, 5, win.VK_LEFT, false, 5},
		{"right at a row's end", teamsScreen, 4, win.VK_RIGHT, false, 4},
		{"left from Skip", teamsScreen, skip, win.VK_LEFT, false, skip},
		{"Tab from the last team", teamsScreen, 29, win.VK_TAB, false, skip},
		{"Tab from Done", teamsScreen, done, win.VK_TAB, false, 0},
		{"Shift+Tab from the first team", teamsScreen, 0, win.VK_TAB, true, done},
	} {
		if got := tt.s.screenKey(tt.from, tt.key, tt.back); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

// testWindow is a window that's never shown.
func testWindow(s Screen) *Window {
	return &Window{screen: s, lit: s.mainButton(), layout: layOutScreen(s, 0, 96), dpi: 96, mouse: offScreen}
}

func (w *Window) send(msg uint32, wParam uintptr, at image.Point) {
	w.wndProc(0, msg, wParam, uintptr(uint16(at.X))|uintptr(uint16(at.Y))<<16)
}

func (w *Window) middle(item screenItem) image.Point {
	box := w.layout.buttons[max(item-firstButton, 0)]
	if item < firstButton {
		box = w.layout.teams[item]
	}
	return box.Min.Add(box.Size().Div(2))
}

func TestScreenAnswers(t *testing.T) {
	press := func(key uintptr) func(*Window) { return func(w *Window) { w.wndProc(0, win.WM_KEYDOWN, key, 0) } }
	click := func(item screenItem) func(*Window) {
		return func(w *Window) { w.send(win.WM_LBUTTONDOWN, 0, w.middle(item)) }
	}
	for _, tt := range []struct {
		name string
		s    Screen
		do   []func(*Window)
		want string // "-" if it isn't answered yet
	}{
		{"Enter installs", askScreen, []func(*Window){press(win.VK_RETURN)}, "Install"},
		{"Enter doesn't uninstall", dangerous, []func(*Window){press(win.VK_RETURN)}, Cancel},
		{"Space doesn't either", dangerous, []func(*Window){press(win.VK_SPACE)}, Cancel},
		{"left and Enter does", dangerous, []func(*Window){press(win.VK_LEFT), press(win.VK_RETURN)}, "Uninstall"},
		{"Esc", askScreen, []func(*Window){press(win.VK_ESCAPE)}, ""},
		{"Alt+F4", askScreen, []func(*Window){func(w *Window) { w.wndProc(0, win.WM_CLOSE, 0, 0) }}, ""},
		{"a click", askScreen, []func(*Window){click(firstButton)}, Cancel},
		{"a click next to the buttons", askScreen, []func(*Window){func(w *Window) { w.send(win.WM_LBUTTONDOWN, 0, image.Pt(1, 1)) }}, "-"},
		{"a click on a team", teamsScreen, []func(*Window){click(3)}, "-"},
		{"the mouse leaves Uninstall, and Enter", dangerous, []func(*Window){
			func(w *Window) { w.send(win.WM_MOUSEMOVE, 0, w.middle(firstButton)) },
			func(w *Window) { w.send(win.WM_MOUSELEAVE, 0, image.Point{}) },
			press(win.VK_RETURN),
		}, Cancel},
		{"while it's working", askScreen, []func(*Window){
			func(w *Window) { w.working = true }, press(win.VK_RETURN), press(win.VK_ESCAPE), click(firstButton),
		}, "-"},
		{"the second half of a double click", askScreen, []func(*Window){
			func(w *Window) { w.clicksFrom = afterDoubleClick() }, click(firstButton),
		}, "-"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := testWindow(tt.s)
			w.answer = "-"
			for _, do := range tt.do {
				do(w)
			}
			if w.answer != tt.want || w.answered != (tt.want != "-") {
				t.Errorf("answered %v with %q, want %q", w.answered, w.answer, tt.want)
			}
		})
	}
}

func TestScreenPicksTeams(t *testing.T) {
	w := testWindow(teamsScreen)
	for _, tt := range []struct {
		item screenItem
		want string
	}{{6, "DAL"}, {13, "DAL,LAL"}, {7, "DAL,DEN,LAL"}, {0, "DAL,DEN,LAL"}, {6, "DEN,LAL"}} {
		w.send(win.WM_LBUTTONDOWN, 0, w.middle(tt.item))
		if got := strings.Join(w.Teams, ","); got != tt.want {
			t.Errorf("after a click on team %d: got %s, want %s", tt.item, got, tt.want)
		}
	}
}

func TestWrap(t *testing.T) {
	width := func(s string) int { return len(s) }
	for _, tt := range []struct {
		text string
		want []string
	}{
		{"", nil},
		{"short", []string{"short"}},
		{"one two three", []string{"one two", "three"}},
		{"one\ntwo", []string{"one", "two"}},
		{`at C:\a\very\long\path now`, []string{"at", `C:\a\very\`, `long\path`, "now"}},
	} {
		if got := wrap(tt.text, 10, width); !slices.Equal(got, tt.want) {
			t.Errorf("%q: got %q, want %q", tt.text, got, tt.want)
		}
	}
}

// Work can come before the first screen, which must not wait forever.
func TestWorkedBeforeAScreen(t *testing.T) {
	w := &Window{working: true}
	if w.wndProc(0, wmWorked, 0, 0); w.working {
		t.Error("it's still working")
	}
}

// If the window can't be made, Windows' own box must ask the same.
func TestPlainButton(t *testing.T) {
	for _, tt := range []struct {
		s     Screen
		want  string
		style uint32
	}{
		{askScreen, "Install", windows.MB_OKCANCEL},
		{dangerous, "Uninstall", windows.MB_OKCANCEL | windows.MB_DEFBUTTON2},
		{whereScreen, "Got it", windows.MB_OK},
	} {
		if got, style := tt.s.plainButton(); got != tt.want || style != tt.style {
			t.Errorf("%s: got %s with style %X", tt.s.Title, got, style)
		}
	}
	if got := plainAsk(teamsScreen); got != "Skip" {
		t.Errorf("the teams: got %s", got)
	}
	if got := whereScreen.text("\n"); strings.Contains(got, "@") || !strings.Contains(got, "drag the basketball onto the taskbar") {
		t.Errorf("the text is %q", got)
	}
}
