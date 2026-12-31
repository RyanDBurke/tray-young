// Command tray-young shows NBA scores and tip-off times from a Windows tray
// icon.
//
// It's built as a GUI program (-ldflags -H=windowsgui), so it never opens a
// console window. Only one copy runs at a time.
//
// It's also its own installer. Opened by the user, it installs or updates the app, or
// shows that it's running. Windows starts the installed copy with an argument; see
// actionFor.
package main

import (
	"context"
	"fmt"
	"os"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/espn"
	"github.com/RyanDBurke/tray-young/internal/install"
	"github.com/RyanDBurke/tray-young/internal/refresh"
	"github.com/RyanDBurke/tray-young/internal/startup"
	"github.com/RyanDBurke/tray-young/internal/tray"
	"github.com/RyanDBurke/tray-young/internal/uninstall"
	"github.com/RyanDBurke/tray-young/internal/update"
)

const (
	// lock is the name of the mutex that the running copy holds.
	lock = `Local\TrayYoung`

	// runFlag starts this copy without installing it, for trying a build.
	runFlag = "--run"
)

// action is what the program does.
type action int

const (
	openApp action = iota // install it, or show that it's running
	runApp                // be the app
	uninstallApp
)

// actionFor returns what to do for the program's arguments.
func actionFor(args []string) action {
	if len(args) == 1 {
		switch args[0] {
		case startup.Flag, runFlag:
			return runApp
		case uninstall.Flag:
			return uninstallApp
		}
	}
	return openApp
}

func main() {
	exe, err := os.Executable()
	if err == nil {
		switch actionFor(os.Args[1:]) {
		case openApp:
			install.Open(exe, lock)
			return
		case uninstallApp:
			uninstall.Run(exe, lock)
			return
		}
		// Windows closes the mutex when the program ends, however it ends.
		_, err = windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(lock))
		if err == windows.ERROR_ALREADY_EXISTS {
			return // another copy is running
		}
	}
	if err == nil {
		err = run(exe)
	}
	if err != nil {
		// A GUI program has no console to print to.
		windows.MessageBox(0, windows.StringToUTF16Ptr(fmt.Sprintf("Tray Young has to close:\n\n%v", err)),
			windows.StringToUTF16Ptr("Tray Young"), windows.MB_OK|windows.MB_ICONERROR)
		os.Exit(1)
	}
}

func run(exe string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// A build that's only being tried mustn't take the installed copy's place.
	if install.IsInstalled(exe) {
		// If one fails, the app still works. The menu's switch shows off, or the
		// app isn't in Installed apps.
		_ = startup.Register(exe)
		_ = uninstall.Register(exe, install.Version(exe))
	}
	scores := refresh.New(espn.NewClient())
	return tray.Run(func(publish func(refresh.Scores)) { scores.Run(ctx, publish) }, updates(ctx, exe))
}

// updates is how the tray gets newer versions. Only the installed copy looks for them.
func updates(ctx context.Context, exe string) tray.Updates {
	if !install.IsInstalled(exe) {
		return tray.Updates{}
	}
	version := install.Version(exe)
	watcher := update.New(func(other string) bool { return install.IsOlder(version, other) })
	return tray.Updates{
		Watch: func(publish func(bool)) { watcher.Run(ctx, publish) },
		Open: func() error {
			newer, err := watcher.Download(ctx)
			if err != nil {
				return err
			}
			return install.Launch(newer) // it asks whether to update
		},
	}
}
