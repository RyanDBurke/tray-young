package win

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procAppendMenuW     = user32.NewProc("AppendMenuW")
	procCreatePopupMenu = user32.NewProc("CreatePopupMenu")
	procDestroyMenu     = user32.NewProc("DestroyMenu")
	procGetCursorPos    = user32.NewProc("GetCursorPos")
	procTrackPopupMenu  = user32.NewProc("TrackPopupMenu")
)

// Menu flags.
const (
	MF_STRING       = 0x0000
	MF_GRAYED       = 0x0001 // it can't be picked
	MF_CHECKED      = 0x0008
	MF_POPUP        = 0x0010 // it opens another menu
	MF_MENUBREAK    = 0x0040 // it starts a new column
	TPM_RIGHTBUTTON = 0x0002
	TPM_BOTTOMALIGN = 0x0020
	TPM_NONOTIFY    = 0x0080
	TPM_RETURNCMD   = 0x0100
)

// CreatePopupMenu creates an empty pop-up menu. Free it with DestroyMenu.
func CreatePopupMenu() (windows.Handle, error) {
	r, _, err := procCreatePopupMenu.Call()
	if r == 0 {
		return 0, callErr("CreatePopupMenu", err)
	}
	return windows.Handle(r), nil
}

// AppendMenu adds an item to a menu. With MF_POPUP, id is the handle of the menu
// it opens, which is then freed along with this one.
func AppendMenu(menu windows.Handle, flags uint32, id uintptr, text string) error {
	p, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return err
	}
	r, _, err := procAppendMenuW.Call(uintptr(menu), uintptr(flags), id, uintptr(unsafe.Pointer(p)))
	if r == 0 {
		return callErr("AppendMenuW", err)
	}
	return nil
}

// TrackPopupMenu shows a menu and waits. With TPM_RETURNCMD, it returns the
// chosen item's ID, or 0 if the menu was dismissed.
func TrackPopupMenu(menu windows.Handle, flags uint32, at POINT, hwnd windows.HWND) uint32 {
	r, _, _ := procTrackPopupMenu.Call(uintptr(menu), uintptr(flags), uintptr(at.X), uintptr(at.Y), 0, uintptr(hwnd), 0)
	return uint32(r)
}

// DestroyMenu frees a menu.
func DestroyMenu(menu windows.Handle) {
	procDestroyMenu.Call(uintptr(menu))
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
