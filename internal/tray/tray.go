// Package tray shows the app in the Windows tray: a hidden window, its message
// loop, the icon, its menu, and the popup with the games.
package tray

import (
	"image"
	"os"
	"runtime"
	"sync/atomic"
	"time"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/art"
	"github.com/RyanDBurke/tray-young/internal/games"
	"github.com/RyanDBurke/tray-young/internal/refresh"
	"github.com/RyanDBurke/tray-young/internal/settings"
	"github.com/RyanDBurke/tray-young/internal/win"
)

// windowClass is the class of the app's hidden window. Closing that window quits
// the app; see CloseRunning.
const windowClass = "TrayYoungWindow"

const (
	appName = "Tray Young"

	wmIcon   = win.WM_APP + 1 // Windows sends this when something happens to the icon
	wmScores = win.WM_APP + 2 // there are new scores
	wmUpdate = win.WM_APP + 3 // an updateResult

	// The setup timer retries what may not work right away: adding the icon,
	// if the app starts before the taskbar is ready, and pinning it.
	setupTimer    = 1
	setupInterval = 1000 // milliseconds
	pinTries      = 60

	// The popup timer runs while the popup is open, and closes it once the
	// mouse has been off both the icon and the popup for popupTicksOff ticks.
	popupTimer    = 2
	popupInterval = 100 // milliseconds
	popupTicksOff = 3

	iconID = 1
)

// tray is the running tray. Only its own thread touches it, apart from latest.
type tray struct {
	hwnd   windows.HWND
	latest atomic.Pointer[refresh.Scores] // nil until the first ones arrive
	teams  []string                       // the user's, by their abbreviations
	size   int                            // the one the user picked, from sizes

	updates  Updates
	updating updateState

	added    bool // the icon is in the tray
	icon     windows.Handle
	iconSize int // in pixels
	pinTries int // left

	popup popup
	menu  menu

	// taskbarCreated is the message Explorer broadcasts when it starts, such
	// as after a crash. Its tray is empty then, so the icon is added again.
	taskbarCreated uint32
}

// Run shows the icon until the user quits. It calls watch on another goroutine
// to get the scores: watch calls publish with each new set, and blocks. updates is how
// it gets newer versions.
func Run(watch func(publish func(refresh.Scores)), updates Updates) error {
	// A window belongs to the OS thread that created it, and only that thread
	// gets its messages. Go moves goroutines between threads, so stay on one.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// Must come before any window. If it fails, the icon is only blurrier.
	_ = win.SetPerMonitorDPIAware()

	t := &tray{updates: updates, pinTries: pinTries, teams: realTeams(settings.Teams()), size: realSize(settings.Size())}
	if err := t.createWindow(); err != nil {
		return err
	}
	defer func() { win.DestroyIcon(t.icon) }()
	defer t.popup.close()
	defer t.menu.close()
	// If this fails, the icon just doesn't come back after Explorer restarts.
	t.taskbarCreated, _ = win.RegisterWindowMessage("TaskbarCreated")

	t.update()
	t.setUp()
	if err := win.SetTimer(t.hwnd, setupTimer, setupInterval); err != nil {
		return err
	}

	go watch(func(s refresh.Scores) {
		t.latest.Store(&s)
		win.PostMessage(t.hwnd, wmScores, 0, 0) // so the tray's own thread shows them
	})

	t.watchUpdates()

	// Wait for a message, hand it to wndProc, and repeat until PostQuitMessage.
	var msg win.MSG
	for {
		ok, err := win.GetMessage(&msg)
		if err != nil || !ok {
			t.remove()
			return err
		}
		win.TranslateMessage(&msg)
		win.DispatchMessage(&msg)
	}
}

// createWindow makes the hidden window that gets the icon's messages. It's a
// top-level one, because others don't get the TaskbarCreated broadcast.
func (t *tray) createWindow() error {
	var instance windows.Handle
	if err := windows.GetModuleHandleEx(0, nil, &instance); err != nil {
		return err
	}
	class := windows.StringToUTF16Ptr(windowClass)
	if err := win.RegisterClassEx(&win.WNDCLASSEXW{
		WndProc:   windows.NewCallback(t.wndProc),
		Instance:  instance,
		ClassName: class,
	}); err != nil {
		return err
	}
	var err error
	t.hwnd, err = win.CreateHiddenWindow(class, windows.StringToUTF16Ptr(appName), instance)
	if err == nil {
		t.popup.create(instance, t.updatePopup, t.popupToMenu)
		t.menu.create(instance, t.menuPicked)
	}
	return err
}

// wndProc handles every message sent to the window.
func (t *tray) wndProc(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	// Registered message numbers aren't constants, so this can't be a case.
	// Windows can also send it when the display scaling changes.
	if t.taskbarCreated != 0 && msg == t.taskbarCreated {
		t.closePopup()
		t.menu.close()
		t.added = false
		t.update()
		if !t.added { // keep trying
			win.SetTimer(hwnd, setupTimer, setupInterval)
		}
		return 0
	}
	switch msg {
	case wmIcon:
		// The low half of lParam says what happened.
		switch uint32(lParam & 0xFFFF) {
		case win.WM_CONTEXTMENU: // right-click, or Shift+F10
			t.openMenu()
		case win.NIN_POPUPOPEN:
			t.openPopup(wParam)
		case win.NIN_POPUPCLOSE:
			// With the mouse, this comes as soon as it leaves the icon, which
			// may be to go to the popup. The timer sees where it went.
			if t.popup.byKeyboard {
				t.closePopup()
			}
		}
		return 0
	case wmScores:
		t.update()
		return 0
	case wmUpdate:
		t.setUpdating(t.updating.after(updateResult(wParam)))
		return 0
	case win.WM_TIMER:
		switch wParam {
		case setupTimer:
			t.setUp()
		case popupTimer:
			if t.popup.left() {
				t.closePopup()
			}
		}
		return 0
	case win.WM_SETTINGCHANGE, win.WM_DISPLAYCHANGE, win.WM_DPICHANGED:
		t.closePopup()                     // its colors, size and place may be wrong now
		t.menu.close()                     // and so may the menu's
		t.popup.failed = t.popup.hwnd == 0 // if showing it failed, it may work now
		t.update()                         // the icon's size may be different
		return 0
	case win.WM_CLOSE:
		win.DestroyWindow(hwnd)
		return 0
	case win.WM_DESTROY:
		t.remove() // while the window still exists, or Windows can't find the icon
		win.PostQuitMessage()
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}

// setUp does what the setup timer is for, and stops it once there's nothing
// left to do.
func (t *tray) setUp() {
	if !t.added {
		t.update()
	}
	if t.added && t.pinTries > 0 {
		t.pinTries--
		if exe, err := os.Executable(); err != nil || pin(exe) {
			t.pinTries = 0
		}
	}
	if t.added && t.pinTries == 0 {
		win.KillTimer(t.hwnd, setupTimer)
	}
}

// update brings the icon and its text up to date, adding it if it isn't there.
func (t *tray) update() {
	now := time.Now()
	text := appName
	if s := t.latest.Load(); s != nil {
		text = summary(*s, now, clockText, t.teams)
	}
	t.draw(win.TrayIconSize())

	if !t.added {
		t.add()
	}
	nid := t.data()
	nid.UFlags = win.NIF_ICON | t.tipFlags()
	nid.HIcon = t.icon
	nid.SetTip(text)
	// This also works when adding failed because the icon was already there.
	t.added = win.ShellNotifyIcon(win.NIM_MODIFY, &nid) == nil

	if t.popup.open {
		t.updatePopup()
	}
}

// tipFlags says who shows the hover text: the popup, or Windows if there's no
// popup. The text is set either way, for screen readers.
func (t *tray) tipFlags() uint32 {
	if t.popup.failed {
		return win.NIF_TIP | win.NIF_SHOWTIP
	}
	return win.NIF_TIP
}

// openPopup opens the popup, as Windows has asked for. anchor is the position
// that came with the message.
func (t *tray) openPopup(anchor uintptr) {
	if t.popup.open || t.popup.failed || t.menu.open {
		return
	}
	icon, err := t.iconRect()
	if err != nil {
		return
	}
	// For the keyboard, Windows gives the icon's corner. Otherwise the mouse
	// should be there, unless it has already left.
	x, y := int(int16(anchor)), int(int16(anchor>>16))
	byKeyboard := !mouseIn(icon)
	if byKeyboard && image.Pt(x, y) != icon.Min {
		return
	}
	t.showPopup(icon, byKeyboard)
}

// showPopup shows the popup by the icon.
func (t *tray) showPopup(icon image.Rectangle, byKeyboard bool) {
	if t.popup.open || t.popup.failed {
		return
	}
	err := t.popup.openAt(icon, byKeyboard, t.size)
	if err == nil {
		// Without the timer, nothing might close it.
		err = win.SetTimer(t.hwnd, popupTimer, popupInterval)
	}
	if err != nil {
		t.popupFailed()
		return
	}
	t.updatePopup()
	if t.popup.open && !mouseIn(icon) && !mouseIn(t.popup.at) {
		// It comes from the menu's See games, picked with the keyboard or farther out
		// than the popup reaches. The mouse can't leave where it isn't, so this
		// closes it when another window comes to the front.
		t.popup.byKeyboard = true
	}
}

// updatePopup brings the open popup up to date.
func (t *tray) updatePopup() {
	if t.popup.update(t.latest.Load(), t.teams, t.updating != noUpdate) != nil {
		t.popupFailed()
	}
}

// popupFailed closes the popup. Windows' own hover text is used from then on, or
// until a Windows setting changes.
func (t *tray) popupFailed() {
	t.closePopup()
	t.popup.failed = true
	t.update()
}

func (t *tray) closePopup() {
	win.KillTimer(t.hwnd, popupTimer)
	t.popup.close()
}

func (t *tray) iconRect() (image.Rectangle, error) {
	return win.NotifyIconRect(t.hwnd, iconID)
}

// draw makes the icon's picture, unless it already has that size.
func (t *tray) draw(size int) {
	if t.icon != 0 && size == t.iconSize {
		return
	}
	icon, err := win.CreateIcon(art.Ball(size))
	if err != nil {
		return // keep the old one, and try again at the next update
	}
	win.DestroyIcon(t.icon) // the tray has its own copy
	t.icon, t.iconSize = icon, size
}

// add puts the icon in the tray. Its first text is the app's name, because
// Windows gives screen readers the first text and the current one together:
// "Tray Young 2 live, 1 final".
func (t *tray) add() {
	nid := t.data()
	nid.UFlags = win.NIF_MESSAGE | win.NIF_ICON | t.tipFlags()
	nid.UCallbackMessage = wmIcon
	nid.HIcon = t.icon
	nid.SetTip(appName)
	if win.ShellNotifyIcon(win.NIM_ADD, &nid) != nil {
		return
	}
	// Version 4 also sends the menu message for the keyboard.
	nid.UVersion = win.NOTIFYICON_VERSION_4
	win.ShellNotifyIcon(win.NIM_SETVERSION, &nid)
}

func (t *tray) remove() {
	t.closePopup()
	t.menu.close()
	if t.added {
		nid := t.data()
		win.ShellNotifyIcon(win.NIM_DELETE, &nid)
		t.added = false
	}
}

// data is what tells Windows which icon is meant.
func (t *tray) data() win.NOTIFYICONDATAW {
	return win.NOTIFYICONDATAW{Hwnd: t.hwnd, UID: iconID}
}

// clockText is a time of day in the computer's time zone and format.
func clockText(at time.Time) string {
	zone, err := win.LocalZone(at)
	if err != nil {
		zone = time.Local
	}
	hour24, _ := win.Uses24Hour() // if it fails, 12-hour
	return games.ClockText(at, zone, hour24)
}
