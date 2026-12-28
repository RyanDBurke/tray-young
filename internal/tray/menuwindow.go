package tray

import (
	"errors"
	"image"
	"os"
	"time"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/art"
	"github.com/RyanDBurke/tray-young/internal/settings"
	"github.com/RyanDBurke/tray-young/internal/startup"
	"github.com/RyanDBurke/tray-young/internal/win"
)

// menu is the menu that a right-click on the icon opens. Windows' own closes after
// every pick and can't look like the popup. Only the tray's thread touches it.
type menu struct {
	hwnd   windows.HWND        // 0 if it couldn't be made
	picked func(item menuItem) // called when the user picks something

	// Only set while it's open.
	open   bool
	teams  []string // the user's
	starts bool     // the app starts with Windows
	lit    menuItem // the one the mouse or the keyboard is on
	mouse  image.Point
	inside bool // the mouse is in it, and Windows will say when it leaves
	icon   image.Rectangle
	at     image.Rectangle
	layout menuLayout
	dpi    int
	fonts  fonts
	shapes shapes
	star   *image.NRGBA
	light  bool

	clicksFrom time.Time // clicks before this are ignored; see afterDoubleClick
}

// create makes the menu's window, hidden.
func (m *menu) create(instance windows.Handle, picked func(menuItem)) {
	// If this fails, hwnd is 0, and the tray shows Windows' own menu.
	m.hwnd, _ = win.CreatePopupWindow(windows.StringToUTF16Ptr("TrayYoungMenu"), instance, true, windows.NewCallback(m.wndProc))
	m.picked = picked
}

// openAt opens the menu by the icon, with the user's teams.
func (m *menu) openAt(icon image.Rectangle, teams []string) error {
	m.close()
	if m.hwnd == 0 {
		return errors.New("there's no menu window")
	}
	work, err := win.WorkArea(icon)
	if err != nil {
		return err
	}
	dpi := win.TaskbarDPI()
	fonts, err := makeFonts(dpi)
	if err != nil {
		return err
	}
	l := layOutMenu(dpi)
	at, _ := place(l.size, icon, work, scale(screenGap, dpi))
	*m = menu{
		hwnd: m.hwnd, picked: m.picked, open: true, teams: teams, starts: startup.On(), lit: noItem, mouse: image.Pt(-1, -1),
		icon: icon, at: at, layout: l, dpi: dpi, fonts: fonts, shapes: shapes{}, star: art.Star(scale(starSize, dpi)), light: win.LightApps(),
	}
	if err := m.show(); err != nil {
		m.close()
		return err
	}
	// Without the focus it would get no keys, and wouldn't be told to close.
	win.SetForegroundWindow(m.hwnd)
	if windows.GetForegroundWindow() != m.hwnd {
		m.close()
		return errors.New("the menu didn't get the focus")
	}
	return nil
}

// show shows the menu as it is now.
func (m *menu) show() error { return win.ShowPopup(m.hwnd, m.at) }

func (m *menu) close() {
	if !m.open {
		return
	}
	m.open = false // first, because hiding it takes the focus away, which closes it
	win.HidePopup(m.hwnd)
	m.fonts.delete()
	*m = menu{hwnd: m.hwnd, picked: m.picked}
}

// setLit lights up an item, or none with noItem.
func (m *menu) setLit(item menuItem) {
	if item != m.lit {
		m.lit = item
		_ = m.show() // if it fails, only the highlight is old
	}
}

// wndProc handles every message sent to the menu's window.
func (m *menu) wndProc(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	if !m.open {
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	// Where the mouse is, from the menu's top left corner, in the mouse messages.
	at := image.Pt(int(int16(lParam)), int(int16(lParam>>16)))
	switch msg {
	case win.WM_PAINT:
		_ = win.Paint(hwnd, m.layout.size, m.draw) // there's nothing better to show
		return 0
	case win.WM_ERASEBKGND:
		return 1 // draw covers everything, and erasing first would flicker
	case win.WM_ACTIVATE:
		if wParam&0xFFFF == win.WA_INACTIVE {
			m.close() // the user clicked elsewhere, or switched to another window
			return 0
		}
	case win.WM_CLOSE: // Alt+F4
		m.close()
		return 0
	case win.WM_MOUSEMOVE:
		if !m.inside {
			m.inside = win.TrackMouseLeave(hwnd) == nil
		}
		// Windows also sends this when the mouse hasn't moved, which mustn't
		// undo what the keyboard did.
		if at != m.mouse {
			m.mouse = at
			m.setLit(m.layout.itemAt(at))
		}
		return 0
	case win.WM_MOUSELEAVE:
		m.inside, m.mouse = false, image.Pt(-1, -1)
		m.setLit(noItem)
		return 0
	case win.WM_LBUTTONDOWN:
		if !time.Now().Before(m.clicksFrom) {
			m.pick(m.layout.itemAt(at))
		}
		return 0
	case win.WM_KEYDOWN:
		switch key := int(wParam); key {
		case win.VK_ESCAPE:
			m.close()
		case win.VK_RETURN, win.VK_SPACE:
			if lParam&(1<<30) == 0 { // not when it's held down
				m.pick(m.lit)
			}
		default:
			m.setLit(keyItem(m.lit, key, win.KeyDown(win.VK_SHIFT)))
		}
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}

func (m *menu) pick(item menuItem) {
	if item != noItem {
		m.picked(item)
	}
}

func (m *menu) draw(c win.Canvas) {
	colors := darkPalette
	if m.light {
		colors = lightPalette
	}
	painter{Canvas: c, palette: colors, fonts: m.fonts, shapes: m.shapes, star: m.star, dpi: m.dpi}.menu(m.layout, m.teams, m.starts, m.lit)
}

// openMenu opens the menu, as Windows has asked for.
func (t *tray) openMenu() {
	t.closePopup()
	icon, err := t.iconRect()
	if err != nil {
		at, err := win.GetCursorPos()
		if err != nil {
			return
		}
		icon = image.Rect(int(at.X), int(at.Y), int(at.X)+1, int(at.Y)+1)
	}
	if t.menu.openAt(icon, t.teams) != nil {
		t.plainMenu()
	}
}

// popupToMenu shows the menu in place of the popup. If it can't, the popup stays:
// Windows' own menu would put Quit right under the mouse, and a right-click on the
// icon still opens it.
func (t *tray) popupToMenu() {
	if t.menu.openAt(t.popup.icon, t.teams) != nil {
		return
	}
	// Only now, because the popup had to pass the focus on to the menu.
	t.closePopup()
	t.menu.clicksFrom = afterDoubleClick()
}

// menuToPopup shows the popup in place of the menu.
func (t *tray) menuToPopup() {
	icon := t.menu.icon
	t.menu.close()
	t.showPopup(icon, false)
	t.popup.clicksFrom = afterDoubleClick()
}

// afterDoubleClick is when a click can't be the second half of a double click
// that started now. When the popup and the menu take each other's place, that half
// would go straight back, or pick another day.
func afterDoubleClick() time.Time {
	return time.Now().Add(win.DoubleClickTime())
}

// menuPicked does what the user picked in the menu.
func (t *tray) menuPicked(item menuItem) {
	switch item {
	case quitItem:
		t.menu.close()
		win.DestroyWindow(t.hwnd)
		return
	case gamesItem:
		t.menuToPopup()
		return
	case startItem:
		if exe, err := os.Executable(); err == nil {
			_ = startup.Set(exe, !t.menu.starts, time.Now()) // if it fails, the switch stays as it is
		}
		t.menu.starts = startup.On()
		_ = t.menu.show() // if it fails, only the picture is old
		return
	}
	teams, ok := pickItem(t.teams, item)
	if !ok {
		return
	}
	t.teams, t.menu.teams = teams, teams
	_ = settings.SetTeams(teams) // if it fails, the choice lasts until the app quits
	_ = t.menu.show()            // if it fails, only the picture is old
	t.update()
}

// plainMenu shows one of Windows' own menus at the mouse pointer, with only Quit.
// It's for when the real one can't be shown, so that the user can always quit.
func (t *tray) plainMenu() {
	menu, err := win.CreatePopupMenu()
	if err != nil {
		return
	}
	defer win.DestroyMenu(menu)
	const quit = 1
	if win.AppendMenu(menu, win.MF_STRING, quit, "Quit") != nil {
		return
	}
	at, err := win.GetCursorPos()
	if err != nil {
		return
	}
	// The menu only closes on a click elsewhere if the window is in front
	// first, and gets a message afterward.
	win.SetForegroundWindow(t.hwnd)
	const flags = win.TPM_RETURNCMD | win.TPM_NONOTIFY | win.TPM_RIGHTBUTTON | win.TPM_BOTTOMALIGN
	picked := win.TrackPopupMenu(menu, flags, at, t.hwnd)
	win.PostMessage(t.hwnd, win.WM_NULL, 0, 0)
	if picked == quit {
		win.DestroyWindow(t.hwnd)
	}
}
