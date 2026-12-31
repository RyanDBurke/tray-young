// Package uninstall lists the app in Windows' Installed apps, and removes the app
// when the user chooses Uninstall there.
package uninstall

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/install"
	"github.com/RyanDBurke/tray-young/internal/settings"
	"github.com/RyanDBurke/tray-young/internal/startup"
	"github.com/RyanDBurke/tray-young/internal/tray"
	"github.com/RyanDBurke/tray-young/internal/update"
)

const (
	appName = "Tray Young"

	// ownLock is held while uninstalling, so a second click on Uninstall does nothing.
	ownLock = `Local\TrayYoungUninstall`

	// patience is how long to wait for the app to close, and for each file.
	patience = 5 * time.Second
)

const uninstallButton = "Uninstall"

// Run asks whether to uninstall the app, and does it. exe is this program, and
// appLock is the name of the mutex that the running app holds.
func Run(exe, appLock string) {
	_, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(ownLock))
	if err == windows.ERROR_ALREADY_EXISTS || tray.ShowOpenWindow() {
		return
	}
	runtime.LockOSThread() // the window belongs to this thread
	defer runtime.UnlockOSThread()
	w := tray.NewWindow()
	defer w.Close()

	dir := filepath.Dir(exe)
	var moved string
	steps{
		ask:  w.Ask,
		work: w.Work,
		closeApp: func() (func(), error) {
			return tray.CloseRunning(appLock, patience)
		},
		moveExe: func() (err error) {
			moved, err = moveAside(exe, os.TempDir(), filepath.Dir(dir))
			return err
		},
		removeFiles: func() error {
			// Only there if an update was cut short.
			os.Remove(exe + install.NewSuffix)
			update.RemoveOld()
			return errors.Join(removeLicenses(dir, patience), removeFolder(dir, patience))
		},
		removeEntries: func() error { return removeEntries(exe) },
	}.run()
	if moved != "" {
		// If it fails, an unused file stays in the temp folder.
		_ = deleteAfterExit(moved)
	}
}

// steps are the parts of uninstalling, so that tests can replace them.
type steps struct {
	ask           func(tray.Screen) string
	work          func(func())
	closeApp      func() (release func(), err error)
	moveExe       func() error
	removeFiles   func() error
	removeEntries func() error
}

// run asks, does the steps, and says how it went. Whatever fails can be tried again.
// Once the exe is out of its place, the rest is removed as far as it can be.
func (s steps) run() {
	// Cancel is the main button, so that Enter doesn't uninstall.
	question := tray.Screen{Title: "Uninstall Tray Young?", Danger: true, Buttons: []string{uninstallButton, tray.Cancel}}
	if s.ask(question) != uninstallButton {
		return
	}
	var release func()
	for again := false; ; again = true {
		var why string
		s.work(func() { release, why = s.takeOut() })
		if why == "" {
			break
		}
		if again {
			why += "\nStill stuck? Restart your PC and uninstall it again."
		}
		problem := tray.Screen{Title: "It couldn't be uninstalled", Note: why, Buttons: []string{tray.Cancel, tray.TryAgain}}
		if s.ask(problem) != tray.TryAgain {
			return
		}
	}
	defer release()
	for again := false; ; again = true {
		var err error
		s.work(func() { err = errors.Join(s.removeFiles(), s.removeEntries()) })
		if err == nil {
			break
		}
		note := "Tray Young is uninstalled, but Windows kept a few leftovers."
		if again {
			note += "\nStill stuck? You can ignore them. They don't do anything."
		}
		if s.ask(tray.Screen{Title: "Error", Note: note, Buttons: []string{tray.Close, tray.TryAgain}}) != tray.TryAgain {
			return
		}
	}
	release() // before the last screen, so that a new copy can be started while it's shown
	s.ask(tray.Screen{Title: "Uninstalled", Buttons: []string{tray.GotIt}})
}

// takeOut closes the app and moves its exe away. If either fails, nothing is removed,
// and why says so. Otherwise, no copy of the app can start until release is called.
func (s steps) takeOut() (release func(), why string) {
	// The app has to be closed first, or it could write its settings back.
	release, err := s.closeApp()
	if err != nil {
		return nil, "Tray Young didn't close."
	}
	if s.moveExe() != nil {
		release()
		return nil, "Tray Young is closed, but Windows didn't let it be removed."
	}
	return release, ""
}

// removeEntries removes all that the app has outside its folder. One failing doesn't
// stop the others.
func removeEntries(exe string) error {
	return errors.Join(install.RemoveShortcut(exe), startup.Remove(), settings.Remove(), removeEntry())
}
