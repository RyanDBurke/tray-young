// Command tray-young shows NBA scores and tip-off times from a Windows tray
// icon.
//
// It's built as a GUI program (-ldflags -H=windowsgui), so it never opens a
// console window. Only one copy runs at a time.
package main

import (
	"context"
	"fmt"
	"os"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/espn"
	"github.com/RyanDBurke/tray-young/internal/refresh"
	"github.com/RyanDBurke/tray-young/internal/startup"
	"github.com/RyanDBurke/tray-young/internal/tray"
)

func main() {
	// Windows closes the mutex when the program ends, however it ends.
	_, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(`Local\TrayYoung`))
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
		// If it fails, the app still works, and the menu's switch shows off.
		_ = startup.Register(exe)
	}
	scores := refresh.New(espn.NewClient())
	return tray.Run(func(publish func(refresh.Scores)) { scores.Run(ctx, publish) })
}
