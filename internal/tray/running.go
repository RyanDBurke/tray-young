package tray

import (
	"errors"
	"sync"
	"time"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/win"
)

// ErrStillRunning is when the running app doesn't close.
var ErrStillRunning = errors.New("the app is still running")

// IsRunning reports whether a copy of the app is running, given the name of the mutex
// that it holds.
func IsRunning(lock string) bool {
	h, err := windows.OpenMutex(windows.SYNCHRONIZE, false, windows.StringToUTF16Ptr(lock))
	if err != nil {
		return false
	}
	windows.CloseHandle(h)
	return true
}

// RunningExe returns the path of the running copy's exe, or "" if that can't be told.
func RunningExe() string {
	hwnd := win.FindWindow(windowClass)
	if hwnd == 0 {
		return ""
	}
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err != nil {
		return ""
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(process)
	path := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(path))
	if windows.QueryFullProcessImageName(process, 0, &path[0], &size) != nil {
		return ""
	}
	return windows.UTF16ToString(path[:size])
}

// CloseRunning asks the running app to quit, if there is one, and waits for it. It takes
// the app's mutex, lock, so that no copy can start until release is called.
func CloseRunning(lock string, wait time.Duration) (release func(), err error) {
	return closeRunning(lock, wait, func() {
		if hwnd := win.FindWindow(windowClass); hwnd != 0 {
			win.PostMessage(hwnd, win.WM_CLOSE, 0, 0)
		}
	})
}

// closeRunning calls ask until the mutex is free.
func closeRunning(lock string, wait time.Duration, ask func()) (release func(), err error) {
	for end := time.Now().Add(wait); ; time.Sleep(100 * time.Millisecond) {
		ask()
		h, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(lock))
		if err == nil {
			return sync.OnceFunc(func() { windows.CloseHandle(h) }), nil
		}
		if h != 0 {
			windows.CloseHandle(h) // it's the app's, and keeping it open would keep it taken
		}
		if time.Now().After(end) {
			return nil, ErrStillRunning
		}
	}
}
