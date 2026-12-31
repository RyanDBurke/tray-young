package tray

import (
	"image"
	"time"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/art"
	"github.com/RyanDBurke/tray-young/internal/refresh"
	"github.com/RyanDBurke/tray-young/internal/win"
)

// popup is the list of a day's games, shown while the mouse is on the icon or on
// the popup itself. Windows' own hover text is too short for it. Only the tray's
// thread touches it.
type popup struct {
	hwnd       windows.HWND
	failed     bool   // it couldn't be made or shown, so Windows' hover text is used
	dayPicked  func() // called when the user has picked another day
	gearPicked func() // called when the user has clicked the gear

	open       bool
	byKeyboard bool
	front      windows.HWND // the window in front when it opened

	// Set when it opens. The icon is only looked up then, so that the popup
	// stays where it is.
	icon, work image.Rectangle
	dpi        int
	fonts      fonts
	shapes     shapes
	star       *image.NRGBA
	light      bool
	day        whichDay
	ticksOff   int       // how many timer ticks in a row the mouse has been elsewhere
	clicksFrom time.Time // clicks before this are ignored; see afterDoubleClick

	// What it shows. Only set while it's open.
	view   view
	drawn  whichDay
	dot    bool // on the gear, for an update
	layout layout
	at     image.Rectangle
}

// create makes the popup's window, hidden.
func (p *popup) create(instance windows.Handle, dayPicked, gearPicked func()) {
	var err error
	p.hwnd, err = win.CreatePopupWindow(windows.StringToUTF16Ptr("TrayYoungPopup"), instance, false, windows.NewCallback(p.wndProc))
	p.failed = err != nil
	p.dayPicked, p.gearPicked = dayPicked, gearPicked
}

// openAt gets the popup ready to open on today's games, by the icon, at the size the
// user picked. update then shows it.
func (p *popup) openAt(icon image.Rectangle, byKeyboard bool, size int) error {
	work, err := win.WorkArea(icon)
	if err != nil {
		return err
	}
	dpi := win.TaskbarDPI()
	dpi = sizedDPI(chooseSize(size, dpi, work).now, dpi)
	fonts, err := makeFonts(dpi)
	if err != nil {
		return err
	}
	p.open, p.byKeyboard, p.front = true, byKeyboard, windows.GetForegroundWindow()
	p.icon, p.work, p.dpi, p.light = icon, work, dpi, win.LightApps()
	p.fonts, p.shapes, p.star = fonts, shapes{}, art.Star(scale(starSize, dpi))
	p.day, p.ticksOff, p.clicksFrom = today, 0, time.Time{}
	return nil
}

// update brings an open popup up to date. teams are the user's, and dot is whether the
// gear has the dot for an update.
func (p *popup) update(scores *refresh.Scores, teams []string, dot bool) error {
	gap := scale(screenGap, p.dpi)
	rows := roomForRows(p.work.Dy()-2*gap, p.dpi)
	v := popupView(scoresOf(scores, p.day), p.day, clockText, teams).fit(rows)
	if v.equal(p.view) && p.day == p.drawn && dot == p.dot {
		return nil // nothing to redraw
	}
	room, daysOnTop := place(roomSize(rows, p.dpi), p.icon, p.work, gap)
	l := layOut(v, daysOnTop, p.dpi)
	at := shorten(room, l.size.Y, daysOnTop)
	p.view, p.layout, p.drawn, p.dot, p.at = v, l, p.day, dot, at
	return win.ShowPopup(p.hwnd, at)
}

func (p *popup) close() {
	if !p.open {
		return
	}
	win.HidePopup(p.hwnd)
	p.fonts.delete()
	p.fonts, p.shapes, p.star = fonts{}, nil, nil
	p.open, p.view, p.layout, p.at = false, view{}, layout{}, image.Rectangle{}
}

// left reports whether the user has moved on. It's called at every tick of the
// popup timer.
func (p *popup) left() bool {
	if p.byKeyboard {
		return windows.GetForegroundWindow() != p.front
	}
	return p.mouseLeft(mouseIn(p.icon) || mouseIn(p.at))
}

// mouseLeft reports whether the mouse has been off the icon and the popup for
// long enough to close it, given whether it's on them at this tick. Between the
// two is a gap, which takes a moment to cross.
func (p *popup) mouseLeft(on bool) bool {
	if on {
		p.ticksOff = 0
		return false
	}
	p.ticksOff++
	return p.ticksOff >= popupTicksOff
}

func mouseIn(r image.Rectangle) bool {
	at, err := win.GetCursorPos()
	return err == nil && image.Pt(int(at.X), int(at.Y)).In(r)
}

// wndProc handles every message sent to the popup's window.
func (p *popup) wndProc(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case win.WM_PAINT:
		if p.open {
			_ = win.Paint(hwnd, p.layout.size, p.draw) // there's nothing better to show
			return 0
		}
	case win.WM_ERASEBKGND:
		return 1 // draw covers everything, and erasing first would flicker
	case win.WM_MOUSEACTIVATE:
		// Windows only lets the menu take the focus if the popup has it. No
		// other click takes it from what the user is doing.
		if p.open && mouseIn(p.layout.gear.Add(p.at.Min)) {
			return win.MA_ACTIVATE
		}
		return win.MA_NOACTIVATE
	case win.WM_LBUTTONDOWN:
		// lParam is where, from the popup's top left corner.
		at := image.Pt(int(int16(lParam)), int(int16(lParam>>16)))
		if !p.open || time.Now().Before(p.clicksFrom) {
			return 0
		}
		if at.In(p.layout.gear) {
			p.gearPicked()
		} else if day, ok := p.layout.dayAt(at); ok && day != p.day {
			p.day = day
			p.dayPicked()
		}
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}

func (p *popup) draw(c win.Canvas) {
	colors := darkPalette
	if p.light {
		colors = lightPalette
	}
	painter{Canvas: c, palette: colors, fonts: p.fonts, shapes: p.shapes, star: p.star, dpi: p.dpi}.draw(p.view, p.layout, p.day, p.dot)
}
