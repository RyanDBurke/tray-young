package install

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/tray"
	"github.com/RyanDBurke/tray-young/internal/win"
)

func write(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// The exe has to carry the same licenses as the repo.
func TestLicenses(t *testing.T) {
	for path, built := range map[string][]byte{
		filepath.Join("..", "..", "LICENSE"):           license,
		filepath.Join("..", "tray", "font", "OFL.txt"): tray.FontLicense,
	} {
		if want, err := os.ReadFile(path); err != nil || !bytes.Equal(built, want) {
			t.Errorf("%s isn't what's built in (%v): copy it to internal/install", path, err)
		}
	}
}

func TestPlace(t *testing.T) {
	dir := t.TempDir()
	exe, path := filepath.Join(dir, "Downloads", "x.exe"), filepath.Join(dir, "Programs", "TrayYoung", exeName)
	for _, contents := range []string{"first", "second"} {
		write(t, exe, contents)
		// Windows marks a download like this, and would warn about the installed exe.
		write(t, exe+":Zone.Identifier", "[ZoneTransfer]\r\nZoneId=3\r\n")
		if err := place(exe, path, 0); err != nil {
			t.Fatal(err)
		}
		if got := read(t, path); got != contents {
			t.Errorf("got %q, want %q", got, contents)
		}
		if exists(path + ":Zone.Identifier") {
			t.Error("the installed exe is marked as downloaded")
		}
	}
	files, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(files) != 3 {
		t.Errorf("the folder has %v (%v), want the exe and two licenses", files, err)
	}
	if !exists(exe) {
		t.Error("the download is gone")
	}
}

// An exe in use can't be replaced. It has to stay whole, until it's free.
func TestPlaceWhenInUse(t *testing.T) {
	dir := t.TempDir()
	exe, path := filepath.Join(dir, "new.exe"), filepath.Join(dir, "TrayYoung", exeName)
	write(t, exe, "new")
	write(t, path, "old")
	h, err := windows.CreateFile(windows.StringToUTF16Ptr(path), windows.GENERIC_READ, windows.FILE_SHARE_READ, nil,
		windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := place(exe, path, 200*time.Millisecond); err == nil {
		t.Error("no error while it's in use")
	}
	if got := read(t, path); got != "old" || exists(path+NewSuffix) {
		t.Errorf("the exe is %q, and the new one is left: %v", got, exists(path+NewSuffix))
	}
	time.AfterFunc(300*time.Millisecond, func() { windows.CloseHandle(h) })
	if err := place(exe, path, 10*time.Second); err != nil || read(t, path) != "new" {
		t.Errorf("once it's free: %v", err)
	}
}

func TestStateOf(t *testing.T) {
	dir := t.TempDir()
	exe, path := filepath.Join(dir, "x.exe"), filepath.Join(dir, "TrayYoung", exeName)
	check := func(what, exe string, want state) {
		t.Helper()
		if got := stateOf(exe, path); got != want {
			t.Errorf("%s: got %d, want %d", what, got, want)
		}
	}
	write(t, exe, "one")
	check("nothing is installed", exe, notInstalled)
	write(t, path, "two")
	check("another version is installed", exe, canUpdate)
	write(t, path, "one")
	check("a copy of the same exe is installed", exe, upToDate)
	check("it's the installed one", strings.ToUpper(path), upToDate)
}

func TestIsOlder(t *testing.T) {
	for _, tt := range []struct {
		version, than string
		want          bool
	}{
		{"0.2.0", "0.3.0", true},
		{"0.9.0", "0.10.0", true},
		{"0.3.0", "0.2.9", false},
		{"0.2.0", "0.2.0", false},
		{"0.2.0-rc.1", "0.2.0", true},
		{"0.2.0", "0.2.0-rc.1", false},
		{"0.2.0-rc.1", "0.2.0-rc.2", false}, // near enough to install
		{"0.2.0-rc.1", "0.1.9", false},
		{"0.2.0+dirty", "0.2.0", false},
		{"0.1.1-0.20261230-abc+dirty", "0.2.0", true},
		{"0.0.0-20261230-abc", "0.2.0", false}, // built without the tags, so it can be any
		{"", "0.2.0", false},
		{"0.2.0", "", false},
	} {
		if got := IsOlder(tt.version, tt.than); got != tt.want {
			t.Errorf("%q than %q: got %v", tt.version, tt.than, got)
		}
	}
}

func TestVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.exe")
	write(t, path, "not an exe")
	if got := Version(path); got != "" {
		t.Errorf("got %q for a file that isn't an exe", got)
	}
}

func TestRemoveShortcut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Tray Young.lnk")
	const exe = `C:\Apps\TrayYoung\tray-young.exe`
	if err := removeShortcut(path, exe); err != nil {
		t.Errorf("when there's none: %v", err)
	}
	if err := win.CreateShortcut(path, `C:\Apps\Other\other.exe`); err != nil {
		t.Fatal(err)
	}
	if err := removeShortcut(path, exe); err != nil || !exists(path) {
		t.Errorf("another program's: error %v, still there: %v", err, exists(path))
	}
	if err := win.CreateShortcut(path, exe); err != nil {
		t.Fatal(err)
	}
	if err := removeShortcut(path, strings.ToUpper(exe)); err != nil || exists(path) {
		t.Errorf("its own: error %v, still there: %v", err, exists(path))
	}
}
