package uninstall

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestSteps(t *testing.T) {
	bad := errors.New("it went wrong")
	all := []string{"ask", "close", "move", "files", "registry", "release", "tell"}
	tests := []struct {
		name                         string
		cancel                       bool
		closing, moving, files, keys error
		hasOthers                    bool
		want                         []string
		wantOK                       bool
		wantText                     string
	}{
		{name: "all goes well", want: all, wantOK: true, wantText: "is uninstalled."},
		{name: "other files", hasOthers: true, want: all, wantOK: true, wantText: `kept:` + "\n" + `C:\App`},
		{name: "cancel", cancel: true, want: []string{"ask"}},
		{name: "the app won't close", closing: bad, want: []string{"ask", "close", "tell"}, wantText: "Nothing was removed"},
		{name: "the exe can't be moved", moving: bad, want: []string{"ask", "close", "move", "release", "tell"}, wantText: "nothing was removed"},
		{name: "a file is left", files: bad, want: all, wantText: "it went wrong"},
		{name: "a setting is left", keys: bad, want: all, wantText: "it went wrong"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var did []string
			var text string
			var ok bool
			do := func(what string) { did = append(did, what) }
			steps{
				confirm:       func() bool { do("ask"); return !tt.cancel },
				closeApp:      func() (func(), error) { do("close"); return func() { do("release") }, tt.closing },
				moveExe:       func() error { do("move"); return tt.moving },
				removeFiles:   func() (bool, error) { do("files"); return tt.hasOthers, tt.files },
				clearRegistry: func() error { do("registry"); return tt.keys },
				tell:          func(s string, good bool) { do("tell"); text, ok = s, good },
			}.run(`C:\App`)
			if !slices.Equal(did, tt.want) {
				t.Errorf("did %q, want %q", did, tt.want)
			}
			if ok != tt.wantOK || !strings.Contains(text, tt.wantText) {
				t.Errorf("told the user (ok: %v) %q", ok, text)
			}
		})
	}
}

func TestCloseApp(t *testing.T) {
	lock := fmt.Sprintf(`Local\TrayYoungTest%d`, os.Getpid())
	name := windows.StringToUTF16Ptr(lock)
	app, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := closeApp(lock, func() {}, 0); err == nil {
		t.Error("no error when the app doesn't close")
	}

	asked := 0
	release, err := closeApp(lock, func() {
		if asked++; asked == 2 {
			windows.CloseHandle(app)
		}
	}, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	taken := func() bool {
		h, err := windows.CreateMutex(nil, false, name)
		windows.CloseHandle(h)
		return err == windows.ERROR_ALREADY_EXISTS
	}
	if !taken() {
		t.Error("the app could start while it's being uninstalled")
	}
	release()
	if taken() {
		t.Error("the mutex is still taken after release")
	}
}
