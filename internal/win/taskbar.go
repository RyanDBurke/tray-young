package win

import (
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	procFindWindowW                   = user32.NewProc("FindWindowW")
	procGetDpiForSystem               = user32.NewProc("GetDpiForSystem")
	procGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	procGetSystemMetricsForDpi        = user32.NewProc("GetSystemMetricsForDpi")
	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
)

const (
	smCxSmIcon = 49 // SM_CXSMICON, the width of a small icon

	// perMonitorAwareV2 is DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2, which
	// is the handle value -4.
	perMonitorAwareV2 = ^uintptr(3)
)

// SetPerMonitorDPIAware makes Windows give the program real pixels, instead of
// stretching what it draws. It must run before any window is created.
func SetPerMonitorDPIAware() error {
	r, _, err := procSetProcessDpiAwarenessContext.Call(perMonitorAwareV2)
	if r == 0 {
		return callErr("SetProcessDpiAwarenessContext", err)
	}
	return nil
}

// TaskbarDPI returns the taskbar's scaling: 96 at 100%, 144 at 150%. It can
// differ from screen to screen, and change while the program runs.
func TaskbarDPI() int {
	taskbar, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("Shell_TrayWnd"))), 0)
	dpi, _, _ := procGetDpiForWindow.Call(taskbar)
	if dpi == 0 { // there's no taskbar, as while Explorer restarts
		dpi, _, _ = procGetDpiForSystem.Call()
	}
	if dpi == 0 {
		return 96
	}
	return int(dpi)
}

// TrayIconSize returns how many pixels wide a tray icon is now: 16 at 100%
// scaling, 24 at 150% and 32 at 200%.
func TrayIconSize() int {
	size, _, _ := procGetSystemMetricsForDpi.Call(smCxSmIcon, uintptr(TaskbarDPI()))
	if size == 0 {
		return 16
	}
	return int(size)
}

// LightTaskbar reports whether the taskbar is light. That's Windows' own light
// or dark setting, which is separate from the one for apps.
func LightTaskbar() bool {
	return lightTheme("SystemUsesLightTheme", false)
}

// LightApps reports whether programs are light, which menus follow.
func LightApps() bool {
	return lightTheme("AppsUseLightTheme", true)
}

// lightTheme reads one of the light or dark settings. If it isn't set, it's
// unset, which is what Windows then uses.
func lightTheme(name string, unset bool) bool {
	k, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return unset
	}
	defer k.Close()
	light, _, err := k.GetIntegerValue(name)
	if err != nil {
		return unset
	}
	return light != 0
}
