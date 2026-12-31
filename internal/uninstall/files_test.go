package uninstall

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// repoLicenses are where the files in licenses come from.
var repoLicenses = map[string]string{
	"LICENSE.txt": filepath.Join("..", "..", "LICENSE"),
	"OFL.txt":     filepath.Join("..", "tray", "font", "OFL.txt"),
}

func write(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

// appFolder makes a folder with the app's license files in it.
func appFolder(t *testing.T) string {
	t.Helper()
	t.Chdir(".") // removeFolder changes the current folder, and this puts it back
	dir := filepath.Join(t.TempDir(), "TrayYoung")
	for name, source := range repoLicenses {
		contents, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(dir, name), string(contents))
	}
	return dir
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// hold keeps a file or folder in use until release is called.
func hold(t *testing.T, path string) (release func()) {
	t.Helper()
	h, err := windows.CreateFile(windows.StringToUTF16Ptr(path), windows.GENERIC_READ, windows.FILE_SHARE_READ, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		t.Fatal(err)
	}
	return func() { windows.CloseHandle(h) }
}

func TestLicensesAreKnown(t *testing.T) {
	for name, source := range repoLicenses {
		contents, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(contents)
		if hash := hex.EncodeToString(sum[:]); !slices.Contains(licenses[name], hash) {
			t.Errorf("%s has changed: add %s to licenses, and keep the old one", source, hash)
		}
	}
}

func TestRemoveFilesFromOwnFolder(t *testing.T) {
	dir := appFolder(t)
	if err := removeLicenses(dir, 0); err != nil {
		t.Fatal(err)
	}
	hasOthers, err := removeFolder(dir, 0)
	if hasOthers || err != nil || exists(dir) {
		t.Errorf("hasOthers %v, error %v, folder left: %v", hasOthers, err, exists(dir))
	}
}

func TestRemoveFilesKeepsOthers(t *testing.T) {
	dir := appFolder(t)
	license, other := filepath.Join(dir, "LICENSE.txt"), filepath.Join(dir, "photo.jpg")
	write(t, license, "another program's license")
	write(t, other, "x")
	if err := removeLicenses(dir, 0); err != nil {
		t.Fatal(err)
	}
	hasOthers, err := removeFolder(dir, 0)
	if !hasOthers || err != nil {
		t.Errorf("hasOthers %v, error %v", hasOthers, err)
	}
	if !exists(license) || !exists(other) {
		t.Error("a file that isn't Tray Young's was deleted")
	}
	if exists(filepath.Join(dir, "OFL.txt")) {
		t.Error("Tray Young's own file is still there")
	}
}

func TestRemoveLicensesLeavesFolders(t *testing.T) {
	dir := t.TempDir()
	odd := filepath.Join(dir, "LICENSE.txt", "x")
	write(t, odd, "x")
	if err := removeLicenses(dir, 0); err != nil || !exists(odd) {
		t.Errorf("error %v, file left: %v", err, exists(odd))
	}
}

func TestFileInUse(t *testing.T) {
	dir := appFolder(t)
	license := filepath.Join(dir, "LICENSE.txt")
	release := hold(t, license)
	err := removeLicenses(dir, 0)
	if err == nil || !strings.Contains(err.Error(), license+": another program is using it") {
		t.Errorf("while it's in use: %v", err)
	}
	time.AfterFunc(300*time.Millisecond, release)
	if err := removeLicenses(dir, 10*time.Second); err != nil || exists(license) {
		t.Errorf("once it's free: error %v, file left: %v", err, exists(license))
	}
}

func TestFolderInUse(t *testing.T) {
	t.Chdir(".")
	dir := filepath.Join(t.TempDir(), "TrayYoung")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer hold(t, dir)()
	hasOthers, err := removeFolder(dir, 0)
	if hasOthers || err == nil || !strings.Contains(err.Error(), dir) {
		t.Errorf("hasOthers %v, error %v", hasOthers, err)
	}
}

func TestIsUserFolder(t *testing.T) {
	downloads, err := windows.KnownFolderPath(windows.FOLDERID_Downloads, windows.KF_FLAG_DONT_VERIFY)
	if err != nil {
		t.Fatal(err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]bool{
		`C:\`:                      true,
		home:                       true,
		strings.ToUpper(home):      true,
		os.TempDir():               true,
		t.TempDir():                false,
		downloads + `\no such one`: false,
	} {
		if got := isUserFolder(dir); got != want {
			t.Errorf("%s: got %v, want %v", dir, got, want)
		}
	}
	if exists(downloads) && !isUserFolder(downloads) {
		t.Error("Downloads could be deleted")
	}
}

func TestMoveAside(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "app", "tray-young.exe")
	write(t, exe, "x")
	moved, err := moveAside(exe, filepath.Join(dir, "missing"), dir) // the first can't take it
	if err != nil || exists(exe) || !exists(moved) || filepath.Dir(moved) != dir {
		t.Errorf("moved to %q, error %v", moved, err)
	}
	if _, err := moveAside(exe, dir); err == nil {
		t.Error("no error when it can't be moved")
	}
}

func TestDeleteAfterExit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "it's $a `test` & more")
	for _, wrong := range []string{
		filepath.Join(dir, "tray-young.exe"),
		filepath.Join(dir, movedPrefix+"1.txt"),
		movedPrefix + "1.exe", // not a full path
	} {
		if deleteAfterExit(wrong) == nil {
			t.Errorf("%s wasn't refused", wrong)
		}
	}

	moved := filepath.Join(dir, movedPrefix+"1.exe")
	write(t, moved, "x")
	release := hold(t, moved) // as while the program runs
	if err := deleteAfterExit(moved); err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(time.Second, release)
	for end := time.Now().Add(20 * time.Second); exists(moved); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the moved exe is still there")
		}
	}
}
