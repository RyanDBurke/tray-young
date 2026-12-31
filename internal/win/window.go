package win

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procCreateWindowExW        = user32.NewProc("CreateWindowExW")
	procDefWindowProcW         = user32.NewProc("DefWindowProcW")
	procDestroyWindow          = user32.NewProc("DestroyWindow")
	procDispatchMessageW       = user32.NewProc("DispatchMessageW")
	procFindWindowW            = user32.NewProc("FindWindowW")
	procGetMessageW            = user32.NewProc("GetMessageW")
	procKillTimer              = user32.NewProc("KillTimer")
	procPostMessageW           = user32.NewProc("PostMessageW")
	procPostQuitMessage        = user32.NewProc("PostQuitMessage")
	procRegisterClassExW       = user32.NewProc("RegisterClassExW")
	procRegisterWindowMessageW = user32.NewProc("RegisterWindowMessageW")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procSetTimer               = user32.NewProc("SetTimer")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
)

// Window messages.
const (
	WM_NULL          = 0x0000
	WM_DESTROY       = 0x0002
	WM_ACTIVATE      = 0x0006 // the window got or lost the focus; see WA_INACTIVE
	WM_PAINT         = 0x000F
	WM_CLOSE         = 0x0010
	WM_ERASEBKGND    = 0x0014
	WM_SETTINGCHANGE = 0x001A // a Windows setting changed, such as light or dark
	WM_MOUSEACTIVATE = 0x0021
	WM_CONTEXTMENU   = 0x007B
	WM_DISPLAYCHANGE = 0x007E
	WM_NCHITTEST     = 0x0084 // asks what part of a window the mouse is on
	WM_KEYDOWN       = 0x0100
	WM_TIMER         = 0x0113
	WM_MOUSEMOVE     = 0x0200
	WM_LBUTTONDOWN   = 0x0201
	WM_MOUSELEAVE    = 0x02A3 // see TrackMouseLeave
	WM_DPICHANGED    = 0x02E0
	WM_APP           = 0x8000 // the first number free for a program's own messages
)

// Answers to WM_MOUSEACTIVATE: whether the click gives the window the focus.
const (
	MA_ACTIVATE   = 1
	MA_NOACTIVATE = 3
)

// Answers to WM_NCHITTEST.
const (
	HTCLIENT  = 1
	HTCAPTION = 2 // the title bar, which the window can be dragged by
)

// WA_INACTIVE is the low half of WM_ACTIVATE's wParam when the focus was lost.
const WA_INACTIVE = 0

// IDOK is what a message box returns for its OK button.
const IDOK = 1

// POINT is a screen position in pixels.
type POINT struct {
	X, Y int32
}

// MSG is a message from a thread's message queue.
type MSG struct {
	Hwnd     windows.HWND
	Message  uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	Pt       POINT
	LPrivate uint32
}

// WNDCLASSEXW describes a window class for RegisterClassEx.
type WNDCLASSEXW struct {
	CbSize     uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     windows.Handle
}

// RegisterClassEx registers a window class.
func RegisterClassEx(wc *WNDCLASSEXW) error {
	wc.CbSize = uint32(unsafe.Sizeof(*wc))
	r, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(wc)))
	if r == 0 {
		return callErr("RegisterClassExW", err)
	}
	return nil
}

// CreateHiddenWindow creates a top-level window that's never shown.
func CreateHiddenWindow(className, title *uint16, instance windows.Handle) (windows.HWND, error) {
	r, _, err := procCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)),
		0, 0, 0, 0, 0, 0, 0, uintptr(instance), 0)
	if r == 0 {
		return 0, callErr("CreateWindowExW", err)
	}
	return windows.HWND(r), nil
}

// FindWindow returns a top-level window with the given class, of any program, or
// 0 if there's none.
func FindWindow(className string) windows.HWND {
	r, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(className))), 0)
	return windows.HWND(r)
}

// DefWindowProc gives a message Windows' default handling.
func DefWindowProc(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	r, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return r
}

// DestroyWindow destroys a window. Windows then sends it WM_DESTROY.
func DestroyWindow(hwnd windows.HWND) error {
	r, _, err := procDestroyWindow.Call(uintptr(hwnd))
	if r == 0 {
		return callErr("DestroyWindow", err)
	}
	return nil
}

// GetMessage waits for the next message. It returns false when WM_QUIT arrives.
func GetMessage(msg *MSG) (bool, error) {
	r, _, err := procGetMessageW.Call(uintptr(unsafe.Pointer(msg)), 0, 0, 0)
	switch int32(r) {
	case -1:
		return false, callErr("GetMessageW", err)
	case 0:
		return false, nil
	}
	return true, nil
}

// TranslateMessage turns key presses into character messages.
func TranslateMessage(msg *MSG) {
	procTranslateMessage.Call(uintptr(unsafe.Pointer(msg)))
}

// DispatchMessage sends a message on to its window.
func DispatchMessage(msg *MSG) {
	procDispatchMessageW.Call(uintptr(unsafe.Pointer(msg)))
}

// PostMessage queues a message for a window without waiting for it. Any thread
// can call it.
func PostMessage(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) error {
	r, _, err := procPostMessageW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	if r == 0 {
		return callErr("PostMessageW", err)
	}
	return nil
}

// PostQuitMessage makes the thread's GetMessage loop end.
func PostQuitMessage() {
	procPostQuitMessage.Call(0)
}

// RegisterWindowMessage returns the message number for a name shared by every
// program, such as "TaskbarCreated".
func RegisterWindowMessage(name string) (uint32, error) {
	r, _, err := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(name))))
	if r == 0 {
		return 0, callErr("RegisterWindowMessageW", err)
	}
	return uint32(r), nil
}

// SetForegroundWindow brings a window to the front, if Windows allows it.
func SetForegroundWindow(hwnd windows.HWND) {
	procSetForegroundWindow.Call(uintptr(hwnd))
}

// SetTimer makes Windows send WM_TIMER, with wParam = id, to hwnd every
// interval milliseconds until KillTimer.
func SetTimer(hwnd windows.HWND, id uintptr, interval uint32) error {
	r, _, err := procSetTimer.Call(uintptr(hwnd), id, uintptr(interval), 0)
	if r == 0 {
		return callErr("SetTimer", err)
	}
	return nil
}

// KillTimer stops a timer started by SetTimer.
func KillTimer(hwnd windows.HWND, id uintptr) {
	procKillTimer.Call(uintptr(hwnd), id)
}
