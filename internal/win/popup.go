package win

import (
	"image"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procGetMonitorInfoW        = user32.NewProc("GetMonitorInfoW")
	procInvalidateRect         = user32.NewProc("InvalidateRect")
	procLoadCursorW            = user32.NewProc("LoadCursorW")
	procMonitorFromRect        = user32.NewProc("MonitorFromRect")
	procSetWindowPos           = user32.NewProc("SetWindowPos")
	procShowWindow             = user32.NewProc("ShowWindow")
	procUpdateWindow           = user32.NewProc("UpdateWindow")
	procShellNotifyIconGetRect = shell32.NewProc("Shell_NotifyIconGetRect")
)

const (
	csDropShadow = 0x00020000

	wsPopup        = 0x80000000 // no frame or title bar
	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080 // no taskbar button, and not in Alt+Tab
	wsExNoActivate = 0x08000000 // clicking it doesn't take the focus

	swpNoActivate = 0x0010
	swpShowWindow = 0x0040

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
	// Without a pointer of its own, the popup would keep whichever one was there,
	// such as the loading one. If this fails, it does.
	arrow, _, _ := procLoadCursorW.Call(0, idcArrow)
	if err := RegisterClassEx(&WNDCLASSEXW{
		Style:     csDropShadow,
		WndProc:   wndProc,
		Instance:  instance,
		Cursor:    windows.Handle(arrow),
		ClassName: className,
	}); err != nil {
		return 0, err
	}
	r, _, err := procCreateWindowExW.Call(style,
		uintptr(unsafe.Pointer(className)), 0, wsPopup, 0, 0, 0, 0, 0, 0, uintptr(instance), 0)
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
	ok, _, err := procSetWindowPos.Call(uintptr(hwnd), hwndTopmost,
		uintptr(r.Min.X), uintptr(r.Min.Y), uintptr(r.Dx()), uintptr(r.Dy()), swpNoActivate|swpShowWindow)
	if ok == 0 {
		return callErr("SetWindowPos", err)
	}
	procInvalidateRect.Call(uintptr(hwnd), 0, 0)
	procUpdateWindow.Call(uintptr(hwnd)) // sends WM_PAINT now, not when there's time
	return nil
}

// HidePopup hides a popup. If it has the focus, another window gets it.
// SetWindowPos would leave it with the hidden one, and the user's keys with it.
func HidePopup(hwnd windows.HWND) {
	procShowWindow.Call(uintptr(hwnd), windows.SW_HIDE)
}
