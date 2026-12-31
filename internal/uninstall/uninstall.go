// Package uninstall lists the app in Windows' Installed apps, and removes the app
// when the user chooses Uninstall there.
package uninstall

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/settings"
	"github.com/RyanDBurke/tray-young/internal/startup"
	"github.com/RyanDBurke/tray-young/internal/tray"
	"github.com/RyanDBurke/tray-young/internal/win"
)

const (
	appName = "Tray Young"

	// ownLock is held while uninstalling, so a second click on Uninstall does nothing.
	ownLock = `Local\TrayYoungUninstall`

	// patience is how long to wait for the app to close, and for each file.
	patience = 5 * time.Second
)

// Run asks whether to uninstall the app, and does it. exe is this program, and
// appLock is the name of the mutex that the running app holds.
func Run(exe, appLock string) {
	_, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(ownLock))
	if err == windows.ERROR_ALREADY_EXISTS {
		return
	}
	// Must come before any window. If it fails, the text is only blurrier.
	_ = win.SetPerMonitorDPIAware()

	dir := filepath.Dir(exe)
	var moved string
	steps{
		confirm: func() bool {
			return show(question(exe), windows.MB_OKCANCEL|windows.MB_DEFBUTTON2|windows.MB_ICONWARNING)
		},
		closeApp: func() (func(), error) {
			return closeApp(appLock, askToClose, patience)
		},
		moveExe: func() (err error) {
			moved, err = moveAside(exe, os.TempDir(), filepath.Dir(dir))
			return err
		},
		removeFiles: func() (hasOthers bool, err error) {
			licenseErr := removeLicenses(dir, patience)
			hasOthers, err = removeFolder(dir, patience)
			return hasOthers, errors.Join(licenseErr, err)
		},
		clearRegistry: clearRegistry,
		tell: func(text string, ok bool) {
			icon := uint32(windows.MB_ICONINFORMATION)
			if !ok {
				icon = windows.MB_ICONERROR
			}
			show(text, windows.MB_OK|icon)
		},
	}.run(dir)
	if moved != "" {
		// If it fails, an unused file stays in the temp folder.
		_ = deleteAfterExit(moved)
	}
}

// problem is an error that's shown to the user as it is, so it's in full sentences.
type problem string

func (p problem) Error() string { return string(p) }

// steps are the parts of uninstalling, so that tests can replace them.
type steps struct {
	confirm       func() bool
	closeApp      func() (release func(), err error)
	moveExe       func() error
	removeFiles   func() (hasOthers bool, err error)
	clearRegistry func() error
	tell          func(text string, ok bool)
}

// run does the steps in order. Until the exe has been moved, any problem stops it
// with nothing removed, so the user can try again. After that it does all it can,
// and says what's left. dir is the exe's folder.
func (s steps) run(dir string) {
	if !s.confirm() {
		return
	}
	// The app has to be closed first, or it could write its settings back.
	release, err := s.closeApp()
	if err != nil {
		s.tell("Nothing was removed, because "+err.Error(), false)
		return
	}
	if err := s.moveExe(); err != nil {
		release()
		s.tell(fmt.Sprintf("Tray Young was closed, but nothing was removed, because its exe in this folder can't be moved:\n\n%s\n\n"+
			"Windows says: %s.\n\nCheck that you can change files in that folder, then uninstall again.", dir, reason(err)), false)
		return
	}
	hasOthers, err := s.removeFiles()
	err = errors.Join(err, s.clearRegistry())
	release() // before the message, so that a new copy can be opened while it's shown
	if err != nil {
		s.tell("Tray Young won't run anymore, but this couldn't be removed:\n\n"+err.Error(), false)
		return
	}
	text := "Tray Young is uninstalled."
	if hasOthers {
		text += "\n\nIts folder has other files in it, so it was kept:\n" + dir
	}
	s.tell(text, true)
}

// question is what the user is asked first.
func question(exe string) string {
	return fmt.Sprintf(`Uninstall Tray Young?

This closes the app and removes:

•  %s and its license files
•  your teams, the size and its other settings
•  its entries in Startup and Installed apps

It's in this folder, where other files are kept:
%s`, filepath.Base(exe), filepath.Dir(exe))
}

// show shows a message box. It reports whether the user picked OK.
func show(text string, style uint32) bool {
	picked, _ := windows.MessageBox(0, windows.StringToUTF16Ptr(text), windows.StringToUTF16Ptr(appName),
		style|windows.MB_SETFOREGROUND)
	return picked == win.IDOK
}

// askToClose asks the running app to quit, if there is one.
func askToClose() {
	if hwnd := win.FindWindow(tray.WindowClass); hwnd != 0 {
		win.PostMessage(hwnd, win.WM_CLOSE, 0, 0)
	}
}

// closeApp calls ask until the app has let go of its mutex, lock, and takes it, so
// that no copy can start until release is called.
func closeApp(lock string, ask func(), wait time.Duration) (release func(), err error) {
	for end := time.Now().Add(wait); ; time.Sleep(retryEvery) {
		ask()
		h, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(lock))
		if err == nil {
			return func() { windows.CloseHandle(h) }, nil
		}
		if h != 0 {
			windows.CloseHandle(h) // it's the app's, and keeping it open would keep it taken
		}
		if time.Now().After(end) {
			return nil, problem("Tray Young is still running.\n\nClose it in Task Manager, then uninstall again.")
		}
	}
}

// clearRegistry removes all that the app has in the registry.
func clearRegistry() error {
	var errs []error
	for _, part := range []struct {
		what   string
		remove func() error
	}{
		{"Its entry in Startup apps", startup.Remove},
		{`Its settings, in the registry under HKEY_CURRENT_USER\` + settings.Key, settings.Remove},
		{"Its entry in Installed apps", removeEntry},
	} {
		if err := part.remove(); err != nil {
			errs = append(errs, problem(fmt.Sprintf("%s: %s. Download Tray Young again, open it and uninstall it to retry.", part.what, reason(err))))
		}
	}
	return errors.Join(errs...)
}
