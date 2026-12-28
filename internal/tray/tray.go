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
	"github.com/RyanDBurke/tray-young/internal/win"
)

const (
	appName = "Tray Young"

	wmIcon   = win.WM_APP + 1 // Windows sends this when something happens to the icon
	wmScores = win.WM_APP + 2 // there are new scores

	// The setup timer retries what may not work right away: adding the icon,
	// if the app starts before the taskbar is ready, and pinning it.
	setupTimer    = 1
	setupInterval = 1000 // milliseconds
	pinTries      = 60

	// The popup timer runs while the popup is open, and closes it once the
	// mouse has left the icon. Windows doesn't always say that it has.
	popupTimer    = 2
	popupInterval = 100 // milliseconds

	iconID = 1

	menuQuit = 1 // a menu item's ID
)

// look is everything that decides what the icon's picture is.
type look struct {
	gamesOn      bool
	size         int
	lightTaskbar bool
}

// tray is the running tray. Only its own thread touches it, apart from latest.
type tray struct {
	hwnd   windows.HWND
	latest atomic.Pointer[refresh.Scores] // nil until the first refresh is done

	added    bool // the icon is in the tray
	icon     windows.Handle
	look     look // what icon shows
	pinTries int  // left

	popup    popup
	menuOpen bool

	// taskbarCreated is the message Explorer broadcasts when it starts, such
	// as after a crash. Its tray is empty then, so the icon is added again.
	taskbarCreated uint32
}

// Run shows the icon until the user quits. It calls watch on another goroutine
// to get the scores: watch calls publish with each new set, and blocks.
func Run(watch func(publish func(refresh.Scores))) error {
	// A window belongs to the OS thread that created it, and only that thread
	// gets its messages. Go moves goroutines between threads, so stay on one.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// Must come before any window. If it fails, the icon is only blurrier.
	_ = win.SetPerMonitorDPIAware()

	t := &tray{pinTries: pinTries}
	if err := t.createWindow(); err != nil {
		return err
	}
	defer func() { win.DestroyIcon(t.icon) }()
	defer t.popup.close()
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
	class := windows.StringToUTF16Ptr("TrayYoungWindow")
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
		t.popup.create(instance)
	}
	return err
}

// wndProc handles every message sent to the window.
func (t *tray) wndProc(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	// Registered message numbers aren't constants, so this can't be a case.
	// Windows can also send it when the display scaling changes.
	if t.taskbarCreated != 0 && msg == t.taskbarCreated {
		t.closePopup()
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
			t.showMenu()
		case win.NIN_POPUPOPEN:
			t.openPopup(wParam)
		case win.NIN_POPUPCLOSE:
			t.closePopup()
		}
		return 0
	case wmScores:
		t.update()
		return 0
	case win.WM_TIMER:
		switch wParam {
		case setupTimer:
			t.setUp()
		case popupTimer:
			if icon, err := t.iconRect(); err != nil || t.popup.left(icon) {
				t.closePopup()
			}
		}
		return 0
	case win.WM_SETTINGCHANGE, win.WM_DISPLAYCHANGE, win.WM_DPICHANGED:
		t.closePopup()                     // its colors, size and place may be wrong now
		t.popup.failed = t.popup.hwnd == 0 // if showing it failed, it may work now
		t.update()                         // the taskbar's color or size may be different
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
	text, on := appName, false
	if s := t.latest.Load(); s != nil {
		text, on = summary(*s, now, clockText), gamesOn(*s, now)
	}
	t.draw(look{gamesOn: on, size: win.TrayIconSize(), lightTaskbar: win.LightTaskbar()})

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
		t.showPopup()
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
	if t.popup.open || t.popup.failed || t.menuOpen {
		return
	}
	icon, err := t.iconRect()
	if err != nil {
		return
	}
	// For the keyboard, Windows gives the icon's corner. Otherwise the mouse
	// should be there, unless it has already left.
	x, y := int(int16(anchor)), int(int16(anchor>>16))
	t.popup.byKeyboard = false
	if !mouseIn(icon) {
		if image.Pt(x, y) != icon.Min {
			return
		}
		t.popup.byKeyboard = true
	}
	t.showPopup()
}

// showPopup opens the popup or brings it up to date. If that fails, Windows'
// own hover text is used from then on.
func (t *tray) showPopup() {
	icon, err := t.iconRect()
	if err != nil {
		t.closePopup()
		return
	}
	err = t.popup.show(icon, t.latest.Load())
	if err == nil {
		// Without the timer, nothing might close it.
		err = win.SetTimer(t.hwnd, popupTimer, popupInterval)
	}
	if err != nil {
		t.closePopup()
		t.popup.failed = true
		t.update()
	}
}

func (t *tray) closePopup() {
	win.KillTimer(t.hwnd, popupTimer)
	t.popup.close()
}

func (t *tray) iconRect() (image.Rectangle, error) {
	return win.NotifyIconRect(t.hwnd, iconID)
}

// draw makes the icon's picture, unless it already looks like that.
func (t *tray) draw(l look) {
	if t.icon != 0 && l == t.look {
		return
	}
	img := art.Outline(l.size, l.lightTaskbar)
	if l.gamesOn {
		img = art.Ball(l.size)
	}
	icon, err := win.CreateIcon(img)
	if err != nil {
		return // keep the old one, and try again at the next update
	}
	win.DestroyIcon(t.icon) // the tray has its own copy
	t.icon, t.look = icon, l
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

// showMenu shows the menu at the mouse pointer and does what's picked.
func (t *tray) showMenu() {
	t.closePopup()
	t.menuOpen = true
	defer func() { t.menuOpen = false }()

	menu, err := win.CreatePopupMenu()
	if err != nil {
		return
	}
	defer win.DestroyMenu(menu)
	if win.AppendMenu(menu, win.MF_STRING, menuQuit, "Quit") != nil {
		return
	}
	at, err := win.GetCursorPos()
	if err != nil {
		return
	}
	_ = win.FollowMenuTheme() // if it fails, the menu is light

	// The menu only closes on a click elsewhere if the window is in front
	// first, and gets a message afterward.
	win.SetForegroundWindow(t.hwnd)
	const flags = win.TPM_RETURNCMD | win.TPM_NONOTIFY | win.TPM_RIGHTBUTTON | win.TPM_BOTTOMALIGN
	picked := win.TrackPopupMenu(menu, flags, at, t.hwnd)
	win.PostMessage(t.hwnd, win.WM_NULL, 0, 0)

	if picked == menuQuit {
		win.DestroyWindow(t.hwnd)
	}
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
