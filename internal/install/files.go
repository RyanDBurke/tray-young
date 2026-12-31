package install

import (
	"bytes"
	"debug/buildinfo"
	_ "embed" // for the license
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/tray"
	"github.com/RyanDBurke/tray-young/internal/win"
)

// license is the repo's LICENSE, which a test checks. Go can't build in a file from
// outside the package's folder.
//
//go:embed LICENSE.txt
var license []byte

const (
	exeName = "tray-young.exe"

	// NewSuffix ends the name of the new exe until it takes the old one's place.
	NewSuffix = ".new"

	// retryEvery is how long to wait before trying again to replace the exe.
	retryEvery = 100 * time.Millisecond
)

// Path returns where the app is installed, whether or not it is.
func Path() (string, error) {
	programs, err := windows.KnownFolderPath(windows.FOLDERID_UserProgramFiles, windows.KF_FLAG_DONT_VERIFY)
	if err != nil {
		return "", err
	}
	return filepath.Join(programs, "TrayYoung", exeName), nil
}

// ShortcutPath returns where the app's shortcut in the Start menu is.
func ShortcutPath() (string, error) {
	menu, err := windows.KnownFolderPath(windows.FOLDERID_Programs, windows.KF_FLAG_DONT_VERIFY)
	if err != nil {
		return "", err
	}
	return filepath.Join(menu, "Tray Young.lnk"), nil
}

// IsInstalled reports whether exe is the installed copy.
func IsInstalled(exe string) bool {
	path, err := Path()
	return err == nil && sameFile(exe, path)
}

// sameFile reports whether two paths are one file, however they're written.
func sameFile(a, b string) bool {
	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}

// sameContents reports whether two files have the same contents.
func sameContents(a, b string) bool {
	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	if errA != nil || errB != nil || infoA.Size() != infoB.Size() {
		return false
	}
	dataA, errA := os.ReadFile(a)
	dataB, errB := os.ReadFile(b)
	return errA == nil && errB == nil && bytes.Equal(dataA, dataB)
}

// Version returns the version that Go has put in an exe, such as "0.2.0", or "" if it
// has none. Builds that aren't releases have a longer one, with the commit.
func Version(exe string) string {
	info, err := buildinfo.ReadFile(exe)
	if err != nil || info.Main.Version == "(devel)" {
		return ""
	}
	return strings.TrimPrefix(info.Main.Version, "v")
}

// IsOlder reports whether one version is older than another, by its three numbers. If
// those are the same, a prerelease such as 0.2.0-rc.1 is older than the full release.
// If either isn't known, which is also what 0.0.0 means, it isn't.
func IsOlder(version, than string) bool {
	a, preA, okA := numbers(version)
	b, preB, okB := numbers(than)
	if !okA || !okB {
		return false
	}
	if order := slices.Compare(a, b); order != 0 {
		return order < 0
	}
	return preA && !preB
}

// numbers returns a version's three numbers, and whether it's a prerelease of them.
func numbers(version string) (n []int, prerelease, ok bool) {
	version, _, _ = strings.Cut(version, "+")
	version, _, prerelease = strings.Cut(version, "-")
	for part := range strings.SplitSeq(version, ".") {
		i, err := strconv.Atoi(part)
		if err != nil {
			return nil, false, false
		}
		n = append(n, i)
	}
	return n, prerelease, len(n) == 3 && slices.Max(n) > 0
}

// place copies exe to path, with the license files next to it, and tries for up to wait.
// The exe that's there is replaced in one step at the end, so if anything fails, it's
// still whole.
func place(exe, path string, wait time.Duration) (err error) {
	// Only the contents, and not Windows' mark that it's from the internet.
	data, err := os.ReadFile(exe)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	next := path + NewSuffix
	defer func() {
		if err != nil {
			os.Remove(next)
		}
	}()
	for _, file := range []struct {
		path string
		data []byte
	}{
		{next, data},
		{filepath.Join(dir, "LICENSE.txt"), license},
		{filepath.Join(dir, "OFL.txt"), tray.FontLicense},
	} {
		if err := os.WriteFile(file.path, file.data, 0o755); err != nil {
			return err
		}
	}
	for end := time.Now().Add(wait); ; time.Sleep(retryEvery) {
		// The old copy has only just closed, or an antivirus is looking at the file.
		if err = os.Rename(next, path); err == nil || time.Now().After(end) {
			return err
		}
	}
}

// addShortcut adds the app to the Start menu.
func addShortcut(exe string) error {
	path, err := ShortcutPath()
	if err != nil {
		return err
	}
	return win.CreateShortcut(path, exe)
}

// RemoveShortcut removes the app from the Start menu, if what's there opens exe.
func RemoveShortcut(exe string) error {
	path, err := ShortcutPath()
	if err != nil {
		return err
	}
	return removeShortcut(path, exe)
}

func removeShortcut(path, exe string) error {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	target, err := win.ShortcutTarget(path)
	if err != nil {
		return err
	}
	if !strings.EqualFold(filepath.Clean(target), filepath.Clean(exe)) {
		return nil
	}
	return os.Remove(path)
}
