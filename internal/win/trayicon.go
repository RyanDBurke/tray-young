package win

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")

// Shell_NotifyIcon messages and flags.
const (
	NIM_ADD        = 0x0
	NIM_MODIFY     = 0x1
	NIM_DELETE     = 0x2
	NIM_SETVERSION = 0x4

	NIF_MESSAGE = 0x01
	NIF_ICON    = 0x02
	NIF_TIP     = 0x04
	NIF_SHOWTIP = 0x80 // version 4 icons only show their hover text with this

	NOTIFYICON_VERSION_4 = 4

	// Windows sends these instead of showing its hover text, when the icon
	// doesn't have NIF_SHOWTIP. The keyboard reaching the icon counts too.
	NIN_POPUPOPEN  = 0x0406
	NIN_POPUPCLOSE = 0x0407
)

// NOTIFYICONDATAW describes a tray icon for Shell_NotifyIcon.
// Go lays out struct fields with the same padding as C, so this matches the
// Windows header on both x64 and ARM64 (a test checks the size).
type NOTIFYICONDATAW struct {
	CbSize           uint32
	Hwnd             windows.HWND
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            windows.Handle
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32 // a union with uTimeout in C
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     windows.Handle
}

// SetTip copies s into SzTip, cut to fit (Windows allows 127 characters).
// Zero characters, which would end the text early, become spaces.
func (n *NOTIFYICONDATAW) SetTip(s string) {
	// StringToUTF16 panics on a zero character. It adds the trailing one itself.
	u := windows.StringToUTF16(strings.ReplaceAll(s, "\x00", " "))
	if len(u) > len(n.SzTip) {
		u = u[:len(n.SzTip)]
		u[len(u)-1] = 0
	}
	n.SzTip = [128]uint16{}
	copy(n.SzTip[:], u)
}

// ShellNotifyIcon adds, changes or removes a tray icon. msg is one of NIM_*.
func ShellNotifyIcon(msg uint32, data *NOTIFYICONDATAW) error {
	data.CbSize = uint32(unsafe.Sizeof(*data))
	r, _, err := procShellNotifyIconW.Call(uintptr(msg), uintptr(unsafe.Pointer(data)))
	if r == 0 {
		return callErr("Shell_NotifyIconW", err)
	}
	return nil
}
