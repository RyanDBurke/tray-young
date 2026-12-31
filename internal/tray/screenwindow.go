package tray

import (
	"image"
	"strings"
	"time"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/art"
	"github.com/RyanDBurke/tray-young/internal/settings"
	"github.com/RyanDBurke/tray-young/internal/win"
)

const (
	wmWorked = win.WM_APP + 1 // what Work was given is done

	screenClass = "TrayYoungScreen"

	appIconSize = 48 // Windows makes the taskbar's from it
)

// Window shows screens, one after the other, in the middle of the main display. It
// belongs to the OS thread that made it, so lock that with runtime.LockOSThread first.
type Window struct {
	// Teams are the ones picked, by their abbreviations. The user's saved ones are to
	// start with.
	Teams []string

	hwnd windows.HWND // 0 if it couldn't be made; then Windows' message boxes are used
	icon windows.Handle
	dpi  int
	art  screenArt

	screen  Screen
	notes   []string
	layout  screenLayout
	lit     screenItem
	mouse   image.Point // from the window's corner; see wndProc
	inside  bool        // the mouse is in it, and Windows will say when it leaves
	working bool        // nothing can be picked; see Work

	answered bool
	answer   string

	clicksFrom time.Time // clicks before this are ignored; see afterDoubleClick
}

// ShowOpenWindow brings another copy's window to the front, and reports whether there is
// one. Only one should be open: two could install at once, and an open one keeps its exe
// in use, so that it can't be updated.
func ShowOpenWindow() bool {
	hwnd := win.FindWindow(screenClass)
	if hwnd == 0 {
		return false
	}
	win.SetForegroundWindow(hwnd)
	return true
}

// NewWindow makes a window, which is hidden until something is asked.
func NewWindow() *Window {
	// Must come before any window. If it fails, the screens are only blurrier.
	_ = win.SetPerMonitorDPIAware()
	w := &Window{Teams: realTeams(settings.Teams())}
	var instance windows.Handle
	if windows.GetModuleHandleEx(0, nil, &instance) != nil {
		return w
	}
	w.icon, _ = win.CreateIcon(art.Ball(appIconSize)) // without it, Windows shows one of its own
	hwnd, err := win.CreateAppWindow(windows.StringToUTF16Ptr(screenClass), instance, w.icon, windows.NewCallback(w.wndProc))
	if err != nil {
		return w
	}
	w.dpi = win.TaskbarDPI() // which is on the main display too
	if w.art, err = makeScreenArt(w.dpi); err != nil {
		win.DestroyWindow(hwnd)
		return w
	}
	w.hwnd = hwnd
	return w
}

// Close closes the window.
func (w *Window) Close() {
	if w.hwnd != 0 {
		win.DestroyWindow(w.hwnd)
		w.art.delete()
		w.hwnd = 0
	}
	win.DestroyIcon(w.icon)
	w.icon = 0
}

// Ask shows a screen, and waits. It returns the button that was picked, or "" if the
// user pressed Esc or closed the window.
func (w *Window) Ask(s Screen) string {
	if w.hwnd == 0 {
		return plainAsk(s)
	}
	w.screen, w.answered, w.answer = s, false, ""
	w.lit, w.mouse = s.mainButton(), offScreen
	w.clicksFrom = afterDoubleClick()
	if err := w.show(true); err != nil {
		return plainAsk(s)
	}
	win.SetForegroundWindow(w.hwnd)
	// Only once the mouse moves does it decide what's lit. Otherwise, Enter could pick
	// whatever happens to be under it.
	if cursor, err := win.GetCursorPos(); err == nil {
		if r, err := win.WindowRect(w.hwnd); err == nil {
			w.mouse = image.Pt(int(cursor.X), int(cursor.Y)).Sub(r.Min)
		}
	}
	if !w.wait(func() bool { return w.answered }) {
		return ""
	}
	return w.answer
}

// Work does something that can take a while. The screen stays, and can't be used. work
// runs on another goroutine, so that the window still answers Windows.
func (w *Window) Work(work func()) {
	if w.hwnd == 0 {
		work()
		return
	}
	w.working = true
	w.redraw()
	done := make(chan struct{})
	go func() {
		work()
		close(done)
		win.PostMessage(w.hwnd, wmWorked, 0, 0)
	}()
	w.wait(func() bool { return !w.working })
	<-done
	w.working = false
}

// wait handles the window's messages until something is so. It reports false if there
// can't be any more of them.
func (w *Window) wait(until func() bool) bool {
	var msg win.MSG
	for !until() {
		ok, err := win.GetMessage(&msg)
		if err != nil || !ok {
			return false
		}
		win.TranslateMessage(&msg)
		win.DispatchMessage(&msg)
	}
	return true
}

// show works out where everything goes, and shows the window. In the middle of the
// display if center is set, and otherwise with its top left corner where it was.
func (w *Window) show(center bool) error {
	room := scale(popupWidth-2*screenEdge, w.dpi)
	err := win.Measure(func(c win.Canvas) {
		w.notes = wrap(w.screen.Note, room, func(line string) int { return c.TextSize(w.art.fonts.day, line).X })
	})
	if err != nil {
		return err
	}
	w.layout = layOutScreen(w.screen, len(w.notes), w.dpi)
	at := image.Rectangle{Max: w.layout.size}
	if center {
		work, err := win.WorkArea(image.Rect(0, 0, 1, 1)) // the main display has the corner at 0, 0
		if err != nil {
			return err
		}
		at = at.Add(work.Min).Add(work.Size().Sub(w.layout.size).Div(2))
	} else {
		now, err := win.WindowRect(w.hwnd)
		if err != nil {
			return err
		}
		at = at.Add(now.Min)
	}
	title := w.screen.text(" ")
	if !strings.Contains(w.screen.Title, appName) {
		title = appName + ": " + title
	}
	win.SetWindowText(w.hwnd, strings.ReplaceAll(title, "\n", " "))
	return win.ShowApp(w.hwnd, at)
}

func (w *Window) redraw() { win.Redraw(w.hwnd) }

func (w *Window) setLit(item screenItem) {
	if item != w.lit {
		w.lit = item
		w.redraw()
	}
}

// pick picks an item: a team is added or removed, and a button answers.
func (w *Window) pick(item screenItem) {
	switch {
	case w.working || item == noScreenItem:
	case item < firstButton:
		if teams, ok := pickItem(w.Teams, menuItem(item)); ok {
			w.Teams = teams
			w.redraw()
		}
	default:
		w.reply(w.screen.Buttons[item-firstButton])
	}
}

func (w *Window) reply(answer string) {
	if !w.working {
		w.answered, w.answer = true, answer
	}
}

// wndProc handles every message sent to the window.
func (w *Window) wndProc(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	if msg == wmWorked {
		w.working = false
		return 0
	}
	if len(w.screen.Buttons) == 0 { // nothing has been asked yet
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	at := image.Pt(int(int16(lParam)), int(int16(lParam>>16))) // in the mouse messages
	switch msg {
	case win.WM_PAINT:
		_ = win.Paint(hwnd, w.layout.size, w.draw) // there's nothing better to show
		return 0
	case win.WM_ERASEBKGND:
		return 1 // draw covers everything, and erasing first would flicker
	case win.WM_NCHITTEST:
		// It has no title bar, so it can be dragged by whatever can't be picked.
		if r, err := win.WindowRect(hwnd); err == nil && w.layout.itemAt(at.Sub(r.Min)) == noScreenItem {
			return win.HTCAPTION
		}
		return win.HTCLIENT
	case win.WM_MOUSEMOVE:
		if !w.inside {
			w.inside = win.TrackMouseLeave(hwnd) == nil
		}
		// Windows also sends this when the mouse hasn't moved, which mustn't undo what
		// the keyboard did.
		if at != w.mouse {
			w.mouse = at
			w.setLit(w.layout.itemAt(at))
		}
		return 0
	case win.WM_MOUSELEAVE:
		w.inside, w.mouse = false, offScreen
		w.setLit(w.screen.mainButton()) // so that Enter always does the same
		return 0
	case win.WM_LBUTTONDOWN:
		if !time.Now().Before(w.clicksFrom) {
			w.pick(w.layout.itemAt(at))
		}
		return 0
	case win.WM_KEYDOWN:
		switch key := int(wParam); key {
		case win.VK_ESCAPE:
			w.reply("")
		case win.VK_RETURN, win.VK_SPACE:
			if lParam&(1<<30) == 0 { // not when it's held down
				w.pick(w.lit)
			}
		default:
			w.setLit(w.screen.screenKey(w.lit, key, win.KeyDown(win.VK_SHIFT)))
		}
		return 0
	case win.WM_CLOSE: // Alt+F4, or from the taskbar
		w.reply("")
		return 0
	case win.WM_SETTINGCHANGE:
		w.redraw() // it may be light or dark now
		return 0
	case win.WM_DPICHANGED: // the scaling, or it was dragged to another display
		dpi := int(wParam & 0xFFFF)
		if made, err := makeScreenArt(dpi); err == nil {
			w.art.delete()
			w.art, w.dpi = made, dpi
			_ = w.show(false) // if it fails, it only has the wrong size
		}
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}

func (w *Window) draw(c win.Canvas) {
	colors := darkPalette
	if win.LightApps() {
		colors = lightPalette
	}
	p := painter{Canvas: c, palette: colors, fonts: w.art.fonts, shapes: w.art.shapes, star: w.art.star, dpi: w.dpi}
	lit := w.lit
	if w.working {
		lit = noScreenItem
	}
	p.screen(w.screen, w.layout, w.art, w.notes, w.Teams, lit)
	if w.working {
		for _, box := range w.layout.buttons {
			veil := p.back
			veil.A = fadedAlpha
			p.box(box, 0, veil)
		}
	}
}

// plainAsk is Ask with one of Windows' message boxes. It can't show the teams, so they
// count as skipped.
func plainAsk(s Screen) string {
	if s.Teams {
		return s.Buttons[0]
	}
	action, style := s.plainButton()
	text := s.text("\n\n")
	if len(s.Buttons) > 1 {
		text += "\n\nChoose OK to " + strings.ToLower(action) + "."
	}
	picked, _ := windows.MessageBox(0, windows.StringToUTF16Ptr(text), windows.StringToUTF16Ptr(appName),
		style|windows.MB_SETFOREGROUND)
	if picked == win.IDOK {
		return action
	}
	return ""
}

// plainButton returns the button that OK stands for in a message box, and the box's
// style. With two buttons, the other one backs out, and it's the default if OK is
// dangerous.
func (s Screen) plainButton() (action string, style uint32) {
	if len(s.Buttons) == 1 {
		return s.Buttons[0], windows.MB_OK
	}
	if s.Danger {
		return s.Buttons[0], windows.MB_OKCANCEL | windows.MB_DEFBUTTON2
	}
	return s.Buttons[1], windows.MB_OKCANCEL
}

// Buttons that more than one screen has. Cancel and Close both back out. Close is for
// when it's too late to cancel.
const (
	Cancel   = "Cancel"
	Close    = "Close"
	TryAgain = "Try again"
	GotIt    = "Got it"
)
