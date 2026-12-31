package tray

import (
	"errors"
	"image"
	"math"
	"os"
	"time"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/art"
	"github.com/RyanDBurke/tray-young/internal/settings"
	"github.com/RyanDBurke/tray-young/internal/startup"
	"github.com/RyanDBurke/tray-young/internal/win"
)

// heldRoom is how far the mouse can move and still be on the same basketball, at 100%
// scaling, in pixels.
const heldRoom = 6

// menu is the menu that a right-click on the icon opens. Windows' own closes after
// every pick and can't look like the popup. Only the tray's thread touches it.
type menu struct {
	hwnd   windows.HWND        // 0 if it couldn't be made
	picked func(item menuItem) // called when the user picks something; Quit app only counts once it's confirmed

	// Only set while it's open.
	open     bool
	teams    []string        // the user's
	starts   bool            // the app starts with Windows
	updating updateState     // noUpdate if there's no button
	lit      menuItem        // the one the mouse or the keyboard is on
	mouse    image.Point     // on the screen
	inside   bool            // the mouse is in it, and Windows will say when it leaves
	held     image.Rectangle // where a click still picks lit; see itemUnder
	icon     image.Rectangle
	work     image.Rectangle
	size     sizeChoice
	at       image.Rectangle
	layout   menuLayout
	dpi      int // with the size
	fonts    fonts
	shapes   shapes
	star     *image.NRGBA
	balls    []*image.NRGBA // for the sizes shown
	light    bool

	asking   bool // whether to quit; see ask
	question questionLayout

	explaining bool // why to start with Windows; see explain
	why        whyLayout

	clicksFrom time.Time // clicks before this are ignored; see afterDoubleClick
}

// create makes the menu's window, hidden.
func (m *menu) create(instance windows.Handle, picked func(menuItem)) {
	// If this fails, hwnd is 0, and the tray shows Windows' own menu.
	m.hwnd, _ = win.CreatePopupWindow(windows.StringToUTF16Ptr("TrayYoungMenu"), instance, true, windows.NewCallback(m.wndProc))
	m.picked = picked
}

// offScreen is where the mouse never is.
var offScreen = image.Pt(math.MinInt32, math.MinInt32)

// openAt opens the menu by the icon, with the user's teams, the size they picked, and
// how an update is going.
func (m *menu) openAt(icon image.Rectangle, teams []string, size int, updating updateState) error {
	m.close()
	if m.hwnd == 0 {
		return errors.New("there's no menu window")
	}
	work, err := win.WorkArea(icon)
	if err != nil {
		return err
	}
	*m = menu{
		hwnd: m.hwnd, picked: m.picked, teams: teams, starts: startup.On(), updating: updating, lit: noItem, mouse: offScreen,
		icon: icon, work: work, light: win.LightApps(),
	}
	if err := m.setSize(size); err != nil {
		return err
	}
	m.open = true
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

// setSize works out where everything goes at a size. If it fails, nothing changes.
func (m *menu) setSize(size int) error {
	dpi := win.TaskbarDPI()
	choice := chooseSize(size, dpi, m.work)
	dpi = sizedDPI(choice.now, dpi)
	fonts, err := makeFonts(dpi)
	if err != nil {
		return err
	}
	m.fonts.delete()
	m.size, m.dpi, m.layout = choice, dpi, layOutMenu(choice.shown, m.updating != noUpdate, dpi)
	m.question, m.why = layOutQuestion(m.layout.size, dpi), layOutWhy(m.layout.size, dpi)
	m.at, _ = place(m.layout.size, m.icon, m.work, scale(screenGap, dpi))
	m.fonts, m.shapes, m.star = fonts, shapes{}, art.Star(scale(starSize, dpi))
	m.balls = make([]*image.NRGBA, choice.shown)
	for i := range m.balls {
		m.balls[i] = art.Ball(ballSize(i, dpi))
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

// itemUnder returns the item that the mouse is on, given where it is on the screen.
//
// Picking a size moves the basketball that was clicked. Until the mouse moves away from
// there, it still counts as being on that one. Otherwise, a click too many could pick
// something else.
func (m *menu) itemUnder(mouse image.Point) menuItem {
	if mouse.In(m.held) {
		return m.lit
	}
	m.held = image.Rectangle{}
	if m.asking {
		return m.question.itemAt(mouse.Sub(m.at.Min))
	}
	if m.explaining {
		return m.why.itemAt(mouse.Sub(m.at.Min))
	}
	return m.layout.itemAt(mouse.Sub(m.at.Min))
}

// click picks what the mouse is on.
func (m *menu) click(mouse image.Point) {
	before := m.at
	m.setLit(m.itemUnder(mouse))
	m.pick(m.lit)
	if m.open && m.at != before {
		// A hand moves the mouse a little as it clicks.
		m.held = image.Rectangle{Min: mouse, Max: mouse.Add(image.Pt(1, 1))}.Inset(-scale(heldRoom, m.dpi))
	}
}

// wndProc handles every message sent to the menu's window.
func (m *menu) wndProc(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	if !m.open {
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	// Where the mouse is on the screen, in the mouse messages. They have it from the
	// menu's top left corner.
	mouse := m.at.Min.Add(image.Pt(int(int16(lParam)), int(int16(lParam>>16))))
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
		// Windows also sends this when the mouse hasn't moved, such as when the menu
		// has. That mustn't undo what the keyboard did.
		if mouse != m.mouse {
			m.mouse = mouse
			m.setLit(m.itemUnder(mouse))
		}
		return 0
	case win.WM_MOUSELEAVE:
		m.inside = false
		if at, err := win.GetCursorPos(); err == nil && image.Pt(int(at.X), int(at.Y)) == m.mouse {
			return 0 // it's the menu that moved, by getting smaller
		}
		m.mouse, m.held = offScreen, image.Rectangle{}
		m.setLit(noItem)
		return 0
	case win.WM_LBUTTONDOWN:
		if !time.Now().Before(m.clicksFrom) {
			m.click(mouse)
		}
		return 0
	case win.WM_KEYDOWN:
		m.held = image.Rectangle{} // lit may change now
		if at, err := win.GetCursorPos(); err == nil {
			m.mouse = image.Pt(int(at.X), int(at.Y)) // the menu may grow under it
		}
		switch key := int(wParam); key {
		case win.VK_ESCAPE:
			switch {
			case m.asking:
				m.stopAsking()
			case m.explaining:
				m.stopExplaining()
			default:
				m.close()
			}
		case win.VK_RETURN, win.VK_SPACE:
			if lParam&(1<<30) == 0 { // not when it's held down
				m.pick(m.lit)
			}
		default:
			if m.asking {
				m.setLit(questionKey(m.lit, key))
				return 0
			}
			if m.explaining {
				m.setLit(whyKey(m.lit, key))
				return 0
			}
			m.setLit(keyItem(m.lit, key, win.KeyDown(win.VK_SHIFT), m.size.shown, m.updating != noUpdate))
		}
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}

func (m *menu) pick(item menuItem) {
	switch item {
	case noItem:
	case quitItem:
		m.ask()
	case cancelItem:
		m.stopAsking()
	case whyItem:
		m.explain()
	case gotItItem:
		m.stopExplaining()
	default:
		m.picked(item)
	}
}

// ask asks whether to quit, on top of the menu. Until it's answered, nothing else in
// the menu can be picked, and a click there does nothing: the second half of a double
// click on Quit app mustn't close the question. Cancel is lit, so that Enter twice
// doesn't quit.
func (m *menu) ask() {
	m.asking, m.lit, m.held = true, cancelItem, image.Rectangle{}
	_ = m.show() // if it fails, only the picture is old
}

// stopAsking goes back to the menu as it was.
func (m *menu) stopAsking() {
	m.asking, m.lit = false, quitItem
	m.clicksFrom = afterDoubleClick() // there are teams behind Cancel
	_ = m.show()                      // if it fails, only the picture is old
}

// explain says why to start with Windows, on top of the menu. As with the question,
// nothing else in the menu can be picked until it's closed, and a click there does
// nothing.
func (m *menu) explain() {
	m.explaining, m.lit, m.held = true, gotItItem, image.Rectangle{}
	_ = m.show() // if it fails, only the picture is old
}

// stopExplaining goes back to the menu as it was.
func (m *menu) stopExplaining() {
	m.explaining, m.lit = false, whyItem
	m.clicksFrom = afterDoubleClick() // there are teams behind Got it
	_ = m.show()                      // if it fails, only the picture is old
}

func (m *menu) draw(c win.Canvas) {
	colors := darkPalette
	if m.light {
		colors = lightPalette
	}
	p := painter{Canvas: c, palette: colors, fonts: m.fonts, shapes: m.shapes, star: m.star, dpi: m.dpi}
	p.menu(m.layout, m.teams, m.starts, m.size.now, m.balls, m.updating, m.lit)
	if m.asking {
		p.question(m.layout.size, m.question, m.lit)
	}
	if m.explaining {
		p.why(m.layout.size, m.why, m.lit)
	}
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
	if t.menu.openAt(icon, t.teams, t.size, t.updating) != nil {
		t.plainMenu()
	}
}

// popupToMenu shows the menu in place of the popup. If it can't, the popup stays:
// Windows' own menu would put Quit right under the mouse, and a right-click on the
// icon still opens it.
func (t *tray) popupToMenu() {
	if t.menu.openAt(t.popup.icon, t.teams, t.size, t.updating) != nil {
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
// would go straight back, or pick another day. When the question closes, it would pick
// a team.
func afterDoubleClick() time.Time {
	return time.Now().Add(win.DoubleClickTime())
}

// menuPicked does what the user picked in the menu.
func (t *tray) menuPicked(item menuItem) {
	switch item {
	case confirmItem:
		t.menu.close()
		win.DestroyWindow(t.hwnd)
		return
	case gamesItem:
		t.menuToPopup()
		return
	case updateItem:
		t.pickUpdate()
		return
	case startItem:
		if exe, err := os.Executable(); err == nil {
			_ = startup.Set(exe, !t.menu.starts, time.Now()) // if it fails, the switch stays as it is
		}
		t.menu.starts = startup.On()
		_ = t.menu.show() // if it fails, only the picture is old
		return
	}
	if size, ok := sizeOf(item); ok {
		t.setSize(size)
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

// setSize changes the size of the open menu, and of the popup from then on, unless it
// has that size already.
func (t *tray) setSize(size int) {
	if size == t.menu.size.now || t.menu.setSize(size) != nil {
		return
	}
	t.size = size
	_ = settings.SetSize(size) // if it fails, the choice lasts until the app quits
	_ = t.menu.show()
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
