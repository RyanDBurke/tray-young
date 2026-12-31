// Command tray-young shows NBA scores and tip-off times from a Windows tray
// icon.
//
// It's built as a GUI program (-ldflags -H=windowsgui), so it never opens a
// console window. Only one copy runs at a time. With --uninstall, it uninstalls
// itself instead, which is what Windows' Installed apps runs.
package main

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/espn"
	"github.com/RyanDBurke/tray-young/internal/refresh"
	"github.com/RyanDBurke/tray-young/internal/startup"
	"github.com/RyanDBurke/tray-young/internal/tray"
	"github.com/RyanDBurke/tray-young/internal/uninstall"
)

// lock is the name of the mutex that the running copy holds.
const lock = `Local\TrayYoung`

func main() {
	if len(os.Args) == 2 && os.Args[1] == uninstall.Flag {
		if exe, err := os.Executable(); err == nil {
			uninstall.Run(exe, lock)
		}
		return
	}
	// Windows closes the mutex when the program ends, however it ends.
	_, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(lock))
	if err == windows.ERROR_ALREADY_EXISTS {
		return // another copy is running
	}
	if err == nil {
		err = run()
	}
	if err != nil {
		// A GUI program has no console to print to.
		windows.MessageBox(0, windows.StringToUTF16Ptr(fmt.Sprintf("Tray Young has to close:\n\n%v", err)),
			windows.StringToUTF16Ptr("Tray Young"), windows.MB_OK|windows.MB_ICONERROR)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if exe, err := os.Executable(); err == nil {
		// If one fails, the app still works. The menu's switch shows off, or the
		// app isn't in Installed apps.
		_ = startup.Register(exe)
		_ = uninstall.Register(exe, version())
	}
	scores := refresh.New(espn.NewClient())
	return tray.Run(func(publish func(refresh.Scores)) { scores.Run(ctx, publish) })
}

// version is the release's tag, such as "v0.1.0", which Go puts in the exe. For
// other builds it's a longer one with the commit, or empty.
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "(devel)" {
		return ""
	}
	return info.Main.Version
}
