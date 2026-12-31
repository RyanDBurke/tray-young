// Package install is what happens when the user opens the exe: it installs or updates
// the app, or if that's done, it shows that the app is running.
package install

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"time"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/settings"
	"github.com/RyanDBurke/tray-young/internal/startup"
	"github.com/RyanDBurke/tray-young/internal/tray"
)

// patience is how long to wait for the app to close, for its file to be free, and for
// the app to start.
const patience = 5 * time.Second

// The buttons.
const (
	installButton = "Install"
	updateButton  = "Update"
	skipButton    = "Skip"
	doneButton    = "Done"
)

// Open does what opening exe, which is this program, should do. lock is the name of the
// mutex that the running app holds.
func Open(exe, lock string) {
	if tray.ShowOpenWindow() {
		return
	}
	runtime.LockOSThread() // the window belongs to this thread
	defer runtime.UnlockOSThread()
	w := tray.NewWindow()
	defer w.Close()

	path, err := Path()
	if err != nil {
		w.Ask(tray.Screen{Title: "It couldn't be installed", Note: advice(err, true), Buttons: []string{tray.GotIt}})
		return
	}
	steps{
		ask:   w.Ask,
		work:  w.Work,
		teams: func() []string { return w.Teams },
		install: func(teams []string) error {
			return install(exe, path, lock, teams)
		},
		start: func() error { return start(path, lock) },
	}.run(stateOf(exe, path))
}

// state is what's already installed.
type state int

const (
	notInstalled state = iota
	canUpdate
	upToDate // this version, or a newer one
)

func stateOf(exe, path string) state {
	if sameFile(exe, path) || sameContents(exe, path) {
		return upToDate
	}
	if _, err := os.Stat(path); err != nil {
		return notInstalled
	}
	if IsOlder(Version(exe), Version(path)) {
		return upToDate // an old download mustn't be called an update
	}
	return canUpdate
}

// steps are the parts of opening the exe, so that tests can replace them.
type steps struct {
	ask     func(tray.Screen) string
	work    func(func())
	teams   func() []string            // the ones picked
	install func(teams []string) error // nil teams stay as they are
	start   func() error               // starts the installed app, unless it's running
}

func (s steps) run(now state) {
	if now == upToDate {
		if s.open() {
			s.ask(tray.Screen{Title: "Tray Young is running", Where: true, Buttons: []string{tray.GotIt}})
		}
		return
	}

	done := tray.Screen{Title: "Installed", Good: true, Where: true, Buttons: []string{tray.GotIt}}
	failed := "It couldn't be installed"
	var teams []string
	if now == canUpdate {
		// The user already knows where it is.
		done.Title, done.Where = "Updated", false
		failed = "It couldn't be updated"
		if s.ask(tray.Screen{Title: "Tray Young", Buttons: []string{tray.Cancel, updateButton}}) != updateButton {
			return
		}
	} else {
		var ok bool
		if teams, ok = s.askInstall(); !ok {
			return
		}
	}

	for again := false; ; again = true {
		var err error
		s.work(func() { err = s.install(teams) })
		if err == nil {
			break
		}
		problem := tray.Screen{Title: failed, Note: advice(err, again), Buttons: []string{tray.Cancel, tray.TryAgain}}
		if s.ask(problem) != tray.TryAgain {
			return
		}
	}
	if s.open() {
		s.ask(done)
	}
}

// open starts the installed app, unless it's running. If it doesn't start, the user can
// try again. It reports whether the app is running.
func (s steps) open() bool {
	for again := false; ; again = true {
		var err error
		s.work(func() { err = s.start() })
		if err == nil {
			return true
		}
		note := "It's installed, but it didn't open."
		if again {
			note += "\nStill stuck? Restart your PC, then open it from the Start menu."
		}
		problem := tray.Screen{Title: "Tray Young didn't start", Note: note, Buttons: []string{tray.Close, tray.TryAgain}}
		if s.ask(problem) != tray.TryAgain {
			return false
		}
	}
}

// askInstall asks whether to install, and for the user's teams. Those are nil if they
// were skipped. Backing out of the teams goes back to the question.
func (s steps) askInstall() (teams []string, ok bool) {
	for s.ask(tray.Screen{Title: "Tray Young", Buttons: []string{tray.Cancel, installButton}}) == installButton {
		switch s.ask(tray.Screen{Title: "Pick your favorites", Teams: true, Buttons: []string{skipButton, doneButton}}) {
		case skipButton:
			return nil, true
		case doneButton:
			return append([]string{}, s.teams()...), true // not nil, even if there are none
		}
	}
	return nil, false
}

// advice says what went wrong and what to do about it. Most users can't do anything
// with Windows' own words, or with a folder's permissions. Only when trying again has
// failed too does it suggest more than that.
func advice(err error, again bool) string {
	if errors.Is(err, windows.ERROR_DISK_FULL) || errors.Is(err, windows.ERROR_HANDLE_DISK_FULL) {
		return "Your PC is out of space.\nDelete something you don't need, then try again."
	}
	what := "Windows didn't let it save its files."
	if errors.Is(err, tray.ErrStillRunning) {
		what = "The Tray Young that's running didn't close."
	}
	if again {
		what += "\nStill stuck? Restart your PC and open this again."
	}
	return what
}

// install puts exe in its place at path. If it can't, what was there still works, and
// is started again if it was running.
func install(exe, path, lock string, teams []string) error {
	running := tray.RunningExe() // which can be a copy in any folder
	release, err := tray.CloseRunning(lock, patience)
	if err != nil {
		return err
	}
	defer release()
	if err := place(exe, path, patience); err != nil {
		if running != "" {
			release()
			_ = Launch(running, startup.Flag)
		}
		return err
	}
	if teams != nil {
		_ = settings.SetTeams(teams) // if it fails, they can still be picked in the menu
	}
	_ = addShortcut(path) // if it fails, the app still works, and starts with Windows
	return nil
}

// errNotStarted is when the app was started, but isn't running.
var errNotStarted = errors.New("it closed again")

// start starts the app, unless it's running, and waits until it is.
func start(path, lock string) error {
	if tray.IsRunning(lock) {
		return nil
	}
	if err := Launch(path, startup.Flag); err != nil {
		return err
	}
	for end := time.Now().Add(patience); ; time.Sleep(50 * time.Millisecond) {
		if tray.IsRunning(lock) {
			return nil
		}
		if time.Now().After(end) {
			return errNotStarted
		}
	}
}

// Launch starts an exe. With startup.Flag it's the app, as when Windows starts it.
// Without an argument it's as if the user had opened it, so it shows a screen.
func Launch(exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	// Windows doesn't let a running program's current folder be deleted, and this
	// program's may be Downloads.
	if system, err := windows.GetSystemDirectory(); err == nil {
		cmd.Dir = system
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
