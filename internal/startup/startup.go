// Package startup makes the app start with Windows, unless the user turns that
// off, here or in Windows' own settings.
package startup

import (
	"encoding/binary"
	"errors"
	"fmt"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/RyanDBurke/tray-young/internal/settings"
)

// Flag is the argument that Windows starts the app with. It tells that apart from the
// user opening the app, who gets to see a screen that says so.
const Flag = "--startup"

const (
	// name is what the app is called in both of Windows' keys. Users may see it.
	name = "Tray Young"

	// addedValue, in settings.Key, is set once the app has added itself.
	addedValue = "StartupAdded"

	// maxCommand is how long Windows lets a command in runKey be.
	maxCommand = 260
)

// The keys, under HKEY_CURRENT_USER. They're variables because tests mustn't
// change the user's own.
var (
	// runKey has the command of each app that starts with Windows.
	runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

	// marksKey has whether each of those is on: the switches in Settings and Task
	// Manager. Windows doesn't document it. The first byte is even for on and odd
	// for off, and an app without a mark is on.
	marksKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`

	ownKey = settings.Key
)

// The first byte of the marks that Windows itself writes.
const (
	markOn  = 2
	markOff = 3
)

// Register is for every time the app starts. The first time, it adds exe to the
// apps that start with Windows. After that it only corrects the command, if the exe
// has moved or the command is from before Flag. It never changes whether that's on.
func Register(exe string) error {
	want, err := command(exe)
	if err != nil {
		return err
	}
	own, _, err := registry.CreateKey(registry.CURRENT_USER, ownKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer own.Close()

	if _, _, err := own.GetIntegerValue(addedValue); err != nil {
		if err := setCommand(want); err != nil {
			return err
		}
		return own.SetDWordValue(addedValue, 1)
	}
	// If it's gone, the user has removed it some other way than with Windows'
	// switch, which keeps it. Then it stays gone.
	if now, ok := currentCommand(); ok && now != want {
		return setCommand(want)
	}
	return nil
}

// On reports whether the app starts with Windows.
func On() bool {
	if _, ok := currentCommand(); !ok {
		return false
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, marksKey, registry.QUERY_VALUE)
	if err != nil {
		return true
	}
	defer k.Close()
	mark, _, err := k.GetBinaryValue(name)
	return err != nil || len(mark) == 0 || mark[0]%2 == 0
}

// Set turns starting with Windows on or off, as the user has asked at now. It
// uses the same mark as Windows' own switch, so the two always match.
func Set(exe string, on bool, now time.Time) error {
	mark := make([]byte, 12)
	if on {
		want, err := command(exe)
		if err != nil {
			return err
		}
		if err := setCommand(want); err != nil {
			return err
		}
		mark[0] = markOn
	} else {
		// The command stays, or the app would vanish from Windows' list, and
		// couldn't be turned on there. Windows also notes when it was turned off.
		mark[0] = markOff
		at := windows.NsecToFiletime(now.UnixNano())
		binary.LittleEndian.PutUint32(mark[4:], at.LowDateTime)
		binary.LittleEndian.PutUint32(mark[8:], at.HighDateTime)
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, marksKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetBinaryValue(name, mark)
}

// Remove takes the app off the list of those that start with Windows. It's for
// uninstalling: Set only turns it off.
func Remove() error {
	return errors.Join(deleteValue(runKey), deleteValue(marksKey))
}

// deleteValue deletes the app's value in one of Windows' keys, if it's there.
func deleteValue(key string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, key, registry.SET_VALUE)
	if err == nil {
		defer k.Close()
		err = k.DeleteValue(name)
	}
	if err == registry.ErrNotExist {
		return nil
	}
	return err
}

// command is what Windows should run to start exe.
func command(exe string) (string, error) {
	if exe == "" {
		return "", errors.New("the exe's path isn't known")
	}
	c := `"` + exe + `" ` + Flag // in quotes, because it may have spaces
	if n := len(utf16.Encode([]rune(c))); n > maxCommand {
		return "", fmt.Errorf("the exe's path is too long to start with Windows: %d characters, and %d fit", n, maxCommand)
	}
	return c, nil
}

func currentCommand() (c string, ok bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer k.Close()
	c, _, err = k.GetStringValue(name)
	return c, err == nil && c != ""
}

func setCommand(c string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(name, c)
}
