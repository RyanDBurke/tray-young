package tray

import (
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	// iconsKey has a subkey for each tray icon Windows has seen. Its
	// IsPromoted value is the icon's "show on taskbar" switch in Settings.
	// Windows doesn't document this. If it ever changes, the icon just starts
	// in the ^ overflow area, like any other.
	iconsKey = `Control Panel\NotifyIconSettings`

	// ownKey is where the app keeps its own settings, and pinnedValue the path
	// of the exe whose icon it has pinned.
	ownKey      = `Software\TrayYoung`
	pinnedValue = "PinnedExe"
)

// pin moves exe's tray icon out of the ^ overflow area onto the taskbar, but
// only once: if the user moves it back, it stays there. An exe that has moved
// is pinned again, since Windows takes it for a new one.
//
// It reports whether that's settled. It isn't until Windows has recorded the
// icon, shortly after it first appears, so try again later.
func pin(exe string) (settled bool) {
	own, _, err := registry.CreateKey(registry.CURRENT_USER, ownKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return true // it couldn't be remembered, so don't pin at every start
	}
	defer own.Close()
	if pinned, _, err := own.GetStringValue(pinnedValue); err == nil && samePath(pinned, exe) {
		return true
	}

	icons, err := registry.OpenKey(registry.CURRENT_USER, iconsKey, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return false
	}
	defer icons.Close()
	names, err := icons.ReadSubKeyNames(-1)
	if err != nil {
		return false
	}
	for _, name := range names {
		if promote(icons, name, exe) {
			settled = true
		}
	}
	if settled {
		own.SetStringValue(pinnedValue, exe)
	}
	return settled
}

// promote turns on "show on taskbar" for the icon recorded under name, if it's
// exe's. It reports whether it did.
func promote(icons registry.Key, name, exe string) bool {
	k, err := registry.OpenKey(icons, name, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	path, _, err := k.GetStringValue("ExecutablePath")
	return err == nil && samePath(expandKnownFolder(path), exe) && k.SetDWordValue("IsPromoted", 1) == nil
}

// expandKnownFolder turns a path that starts with a known folder's ID, like
// "{6D809377-6AF0-444B-8957-A3773F02200E}\TrayYoung\tray-young.exe", into a
// real one. Windows records some icons' paths that way.
func expandKnownFolder(path string) string {
	end := strings.Index(path, "}")
	if !strings.HasPrefix(path, "{") || end < 0 {
		return path
	}
	id, err := windows.GUIDFromString(path[:end+1])
	if err != nil {
		return path
	}
	dir, err := windows.KnownFolderPath((*windows.KNOWNFOLDERID)(&id), 0)
	if err != nil {
		return path
	}
	return dir + path[end+1:]
}

// samePath compares two file paths the way Windows does: ignoring case.
func samePath(a, b string) bool {
	return a != "" && strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}
