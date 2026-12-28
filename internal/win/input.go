package win

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procGetCursorPos       = user32.NewProc("GetCursorPos")
	procGetDoubleClickTime = user32.NewProc("GetDoubleClickTime")
	procGetKeyState        = user32.NewProc("GetKeyState")
	procTrackMouseEvent    = user32.NewProc("TrackMouseEvent")
)

// Keys, as they come with WM_KEYDOWN.
const (
	VK_TAB    = 0x09
	VK_RETURN = 0x0D
	VK_SHIFT  = 0x10
	VK_ESCAPE = 0x1B
	VK_SPACE  = 0x20
	VK_LEFT   = 0x25
	VK_UP     = 0x26
	VK_RIGHT  = 0x27
	VK_DOWN   = 0x28
)

const tmeLeave = 0x0002 // TME_LEAVE

// TRACKMOUSEEVENT says what TrackMouseEvent should watch for.
type TRACKMOUSEEVENT struct {
	CbSize    uint32
	Flags     uint32
	Track     windows.HWND
	HoverTime uint32
}

// GetCursorPos returns the mouse position in screen pixels.
func GetCursorPos() (POINT, error) {
	var pt POINT
	r, _, err := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if r == 0 {
		return pt, callErr("GetCursorPos", err)
	}
	return pt, nil
}

// TrackMouseLeave makes Windows send hwnd one WM_MOUSELEAVE when the mouse
// leaves it.
func TrackMouseLeave(hwnd windows.HWND) error {
	event := TRACKMOUSEEVENT{Flags: tmeLeave, Track: hwnd}
	event.CbSize = uint32(unsafe.Sizeof(event))
	r, _, err := procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&event)))
	if r == 0 {
		return callErr("TrackMouseEvent", err)
	}
	return nil
}

// DoubleClickTime returns the most time there can be between the two clicks of a
// double click, which the user can change.
func DoubleClickTime() time.Duration {
	ms, _, _ := procGetDoubleClickTime.Call()
	return time.Duration(ms) * time.Millisecond
}

// KeyDown reports whether a key was held down at the time of the message being
// handled.
func KeyDown(key int) bool {
	r, _, _ := procGetKeyState.Call(uintptr(key))
	return r&0x8000 != 0
}
