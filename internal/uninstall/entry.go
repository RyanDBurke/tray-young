package uninstall

import (
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// Flag is the argument that has the exe uninstall the app instead of starting it.
const Flag = "--uninstall"

// entryKey is the app's entry in Windows' Installed apps, under HKEY_CURRENT_USER,
// so it needs no administrator. It's a variable because tests mustn't change the
// user's own.
var entryKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\TrayYoung`

// Register adds the app to Windows' Installed apps, or corrects its entry if the exe
// has moved or been updated. It's for every time the app starts. version can be empty.
//
// It leaves out InstallLocation: other programs may take that for a folder that's
// all the app's, and it could be Downloads.
func Register(exe, version string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, entryKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	texts := []struct{ name, value string }{
		{"UninstallString", `"` + exe + `" ` + Flag}, // the path is in quotes, because it may have spaces
		{"DisplayIcon", `"` + exe + `",0`},
		{"Publisher", "RyanDBurke"},
		{"DisplayName", appName}, // last, since Windows only lists an entry that has a name
	}
	for _, t := range texts {
		if err := k.SetStringValue(t.name, t.value); err != nil {
			return err
		}
	}
	for _, name := range []string{"NoModify", "NoRepair"} { // there's only an Uninstall button
		if err := k.SetDWordValue(name, 1); err != nil {
			return err
		}
	}

	// The rest is only for show.
	if version = strings.TrimPrefix(version, "v"); version != "" {
		k.SetStringValue("DisplayVersion", version)
	} else {
		k.DeleteValue("DisplayVersion") // an older exe's
	}
	if info, err := os.Stat(exe); err == nil {
		k.SetDWordValue("EstimatedSize", uint32(info.Size()/1024))
	}
	return nil
}

// removeEntry takes the app out of Installed apps.
func removeEntry() error {
	if err := registry.DeleteKey(registry.CURRENT_USER, entryKey); err != nil && err != registry.ErrNotExist {
		return err
	}
	return nil
}
