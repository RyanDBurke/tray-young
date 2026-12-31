package win

import (
	"image"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procGetWindowRect          = user32.NewProc("GetWindowRect")
	procGetMonitorInfoW        = user32.NewProc("GetMonitorInfoW")
	procInvalidateRect         = user32.NewProc("InvalidateRect")
	procLoadCursorW            = user32.NewProc("LoadCursorW")
	procMonitorFromRect        = user32.NewProc("MonitorFromRect")
	procSetWindowTextW         = user32.NewProc("SetWindowTextW")
	procSetWindowPos           = user32.NewProc("SetWindowPos")
	procShowWindow             = user32.NewProc("ShowWindow")
	procUpdateWindow           = user32.NewProc("UpdateWindow")
	procShellNotifyIconGetRect = shell32.NewProc("Shell_NotifyIconGetRect")
)

const (
	csDropShadow = 0x00020000

	wsPopup        = 0x80000000 // no frame or title bar
	wsSysMenu      = 0x00080000
	wsMinimizeBox  = 0x00020000 // a click on its taskbar button minimizes it
	wsExAppWindow  = 0x00040000 // it has a taskbar button
	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080 // no taskbar button, and not in Alt+Tab
	wsExNoActivate = 0x08000000 // clicking it doesn't take the focus

	swpNoActivate = 0x0010
	swpShowWindow = 0x0040

	hwndTop                 = uintptr(0)
	hwndTopmost             = ^uintptr(0) // the handle value -1
	monitorDefaultToNearest = 2
	dwmCornerRound          = 2     // DWMWCP_ROUND
	idcArrow                = 32512 // IDC_ARROW, the usual mouse pointer
)

// NOTIFYICONIDENTIFIER says which tray icon is meant.
type NOTIFYICONIDENTIFIER struct {
	CbSize   uint32
	Hwnd     windows.HWND
	UID      uint32
	GuidItem windows.GUID
}

// MONITORINFO describes a screen.
type MONITORINFO struct {
	CbSize  uint32
	Monitor windows.Rect
	Work    windows.Rect
	Flags   uint32
}

// NotifyIconRect returns where a tray icon is on the screen.
func NotifyIconRect(hwnd windows.HWND, id uint32) (image.Rectangle, error) {
	which := NOTIFYICONIDENTIFIER{Hwnd: hwnd, UID: id}
	which.CbSize = uint32(unsafe.Sizeof(which))
	var r windows.Rect
	// Unlike most, this returns 0 when it works, and otherwise the error.
	hr, _, _ := procShellNotifyIconGetRect.Call(uintptr(unsafe.Pointer(&which)), uintptr(unsafe.Pointer(&r)))
	if hr != 0 {
		return image.Rectangle{}, callErr("Shell_NotifyIconGetRect", windows.Errno(hr))
	}
	return rectangle(r), nil
}

// WorkArea returns the part of a screen that the taskbar doesn't cover. It's
// the screen that r is on, or the nearest one.
func WorkArea(r image.Rectangle) (image.Rectangle, error) {
	at := windows.Rect{Left: int32(r.Min.X), Top: int32(r.Min.Y), Right: int32(r.Max.X), Bottom: int32(r.Max.Y)}
	monitor, _, _ := procMonitorFromRect.Call(uintptr(unsafe.Pointer(&at)), monitorDefaultToNearest)
	var info MONITORINFO
	info.CbSize = uint32(unsafe.Sizeof(info))
	ok, _, err := procGetMonitorInfoW.Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return image.Rectangle{}, callErr("GetMonitorInfoW", err)
	}
	return rectangle(info.Work), nil
}

func rectangle(r windows.Rect) image.Rectangle {
	return image.Rect(int(r.Left), int(r.Top), int(r.Right), int(r.Bottom))
}

// CreatePopupWindow makes a window for a popup, hidden for now. It stays on top
// of other windows. Unless takesFocus is set, it doesn't take the focus, so it
// gets no keys, except by answering WM_MOUSEACTIVATE with MA_ACTIVATE. wndProc gets
// its messages, as made by windows.NewCallback.
func CreatePopupWindow(className *uint16, instance windows.Handle, takesFocus bool, wndProc uintptr) (windows.HWND, error) {
	style := uintptr(wsExTopmost | wsExToolWindow)
	if !takesFocus {
		style |= wsExNoActivate
	}
	return createFrameless(className, instance, 0, style, wsPopup, wndProc)
}

// CreateAppWindow makes a window without a frame, hidden for now. Unlike a popup, it
// has a taskbar button with the icon, and other windows can cover it.
func CreateAppWindow(className *uint16, instance, icon windows.Handle, wndProc uintptr) (windows.HWND, error) {
	return createFrameless(className, instance, icon, wsExAppWindow, wsPopup|wsSysMenu|wsMinimizeBox, wndProc)
}

func createFrameless(className *uint16, instance, icon windows.Handle, exStyle, style, wndProc uintptr) (windows.HWND, error) {
	// Without a pointer of its own, the popup would keep whichever one was there,
	// such as the loading one. If this fails, it does.
	arrow, _, _ := procLoadCursorW.Call(0, idcArrow)
	if err := RegisterClassEx(&WNDCLASSEXW{
		Style:     csDropShadow,
		WndProc:   wndProc,
		Instance:  instance,
		Icon:      icon,
		Cursor:    windows.Handle(arrow),
		ClassName: className,
	}); err != nil {
		return 0, err
	}
	r, _, err := procCreateWindowExW.Call(exStyle,
		uintptr(unsafe.Pointer(className)), 0, style, 0, 0, 0, 0, 0, 0, uintptr(instance), 0)
	if r == 0 {
		return 0, callErr("CreateWindowExW", err)
	}
	hwnd := windows.HWND(r)
	// Round corners, as other windows have on Windows 11. Windows 10 can't, so
	// there this fails and they're square, like its windows.
	corners := uint32(dwmCornerRound)
	_ = windows.DwmSetWindowAttribute(hwnd, windows.DWMWA_WINDOW_CORNER_PREFERENCE,
		unsafe.Pointer(&corners), uint32(unsafe.Sizeof(corners)))
	return hwnd, nil
}

// ShowPopup moves a popup to r, shows it if it's hidden, and has it drawn right
// away.
func ShowPopup(hwnd windows.HWND, r image.Rectangle) error {
	return show(hwnd, r, hwndTopmost, swpNoActivate|swpShowWindow)
}

// ShowApp is ShowPopup for a window from CreateAppWindow. It gives it the focus.
func ShowApp(hwnd windows.HWND, r image.Rectangle) error {
	return show(hwnd, r, hwndTop, swpShowWindow)
}

func show(hwnd windows.HWND, r image.Rectangle, after, flags uintptr) error {
	ok, _, err := procSetWindowPos.Call(uintptr(hwnd), after,
		uintptr(r.Min.X), uintptr(r.Min.Y), uintptr(r.Dx()), uintptr(r.Dy()), flags)
	if ok == 0 {
		return callErr("SetWindowPos", err)
	}
	Redraw(hwnd)
	return nil
}

// Redraw has a window drawn again right away.
func Redraw(hwnd windows.HWND) {
	if hwnd == 0 {
		return // Windows would take it to mean every window
	}
	procInvalidateRect.Call(uintptr(hwnd), 0, 0)
	procUpdateWindow.Call(uintptr(hwnd)) // sends WM_PAINT now, not when there's time
}

// HidePopup hides a popup. If it has the focus, another window gets it.
// SetWindowPos would leave it with the hidden one, and the user's keys with it.
func HidePopup(hwnd windows.HWND) {
	procShowWindow.Call(uintptr(hwnd), windows.SW_HIDE)
}

// SetWindowText sets a window's title. Without a title bar, only the taskbar and
// screen readers have it.
func SetWindowText(hwnd windows.HWND, text string) {
	p, err := windows.UTF16PtrFromString(text)
	if err == nil {
		procSetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(p)))
	}
}

// WindowRect returns where a window is on the screen.
func WindowRect(hwnd windows.HWND) (image.Rectangle, error) {
	var r windows.Rect
	ok, _, err := procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return image.Rectangle{}, callErr("GetWindowRect", err)
	}
	return rectangle(r), nil
}
