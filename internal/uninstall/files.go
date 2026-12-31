package uninstall

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

// licenses are the files that come with the exe, and the SHA-256 of each version of
// them so far. Their names are common, so only the contents show that one is ours.
// When a license changes, add its new hash and keep the old one.
var licenses = map[string][]string{
	"LICENSE.txt": {"238cc08e905d58593e0584c25668882a367c26a9ce05233ef47a14d6aac1e64a"},
	"OFL.txt":     {"186d750eb496a4c17a76385f82be6aea2ac1cf2de074a811d63786cf374ea73f"},
}

// retryEvery is how long to wait before trying to delete something again. An
// antivirus scan, for one, can keep a file in use for a moment.
const retryEvery = 100 * time.Millisecond

// removeLicenses deletes the app's license files from dir, trying for up to wait.
func removeLicenses(dir string, wait time.Duration) error {
	var errs []error
	for name, hashes := range licenses {
		errs = append(errs, removeIfOurs(filepath.Join(dir, name), hashes, wait))
	}
	return errors.Join(errs...)
}

// removeIfOurs deletes the file at path if its contents have one of the hashes.
func removeIfOurs(path string, hashes []string, wait time.Duration) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) || err == nil && !info.Mode().IsRegular() {
		return nil // a folder or a link isn't ours, whatever it's called
	}
	for end := time.Now().Add(wait); ; time.Sleep(retryEvery) {
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		advice := "If it's Tray Young's, delete it yourself."
		if err == nil {
			sum := sha256.Sum256(data)
			if !slices.Contains(hashes, hex.EncodeToString(sum[:])) {
				return nil
			}
			if err = os.Remove(path); err == nil {
				return nil
			}
			advice = "Delete it yourself."
		}
		if time.Now().After(end) {
			return problem(fmt.Sprintf("%s: %s. %s", path, reason(err), advice))
		}
	}
}

// removeFolder deletes dir, but only if it's empty and isn't one of the user's own
// folders. It reports whether dir is still there because of other files.
func removeFolder(dir string, wait time.Duration) (hasOthers bool, err error) {
	if isUserFolder(dir) {
		return false, nil
	}
	// Windows won't delete a folder that's a running program's current one.
	if system, err := windows.GetSystemDirectory(); err == nil {
		os.Chdir(system)
	}
	for end := time.Now().Add(wait); ; time.Sleep(retryEvery) {
		// Never os.RemoveAll: this one fails if there's anything in the folder.
		err := os.Remove(dir)
		if err == nil || errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		if left, readErr := os.ReadDir(dir); readErr == nil && len(left) > 0 {
			return true, nil
		}
		if time.Now().After(end) {
			return false, problem(fmt.Sprintf("%s: %s. Delete the empty folder yourself.", dir, reason(err)))
		}
	}
}

// isUserFolder reports whether dir is a drive or one of the folders that Windows
// gives every user, where the exe may have been put by itself.
func isUserFolder(dir string) bool {
	if filepath.Dir(dir) == dir {
		return true
	}
	info, err := os.Stat(dir)
	if err != nil {
		return false
	}
	folders := []string{os.TempDir()}
	for _, id := range []*windows.KNOWNFOLDERID{
		windows.FOLDERID_Profile, windows.FOLDERID_Downloads, windows.FOLDERID_Desktop, windows.FOLDERID_Documents,
		windows.FOLDERID_Music, windows.FOLDERID_Pictures, windows.FOLDERID_Videos,
		windows.FOLDERID_LocalAppData, windows.FOLDERID_RoamingAppData, windows.FOLDERID_UserProgramFiles,
	} {
		if folder, err := windows.KnownFolderPath(id, windows.KF_FLAG_DONT_VERIFY); err == nil {
			folders = append(folders, folder)
		}
	}
	return slices.ContainsFunc(folders, func(folder string) bool {
		other, err := os.Stat(folder)
		return err == nil && os.SameFile(info, other)
	})
}

// movedPrefix starts the name that moveAside gives the exe.
const movedPrefix = "tray-young-uninstall-"

// moveAside moves the exe, which is running, to the first of dirs that takes it, and
// returns its new path. Windows doesn't let a running program be deleted, but does
// let it be moved, as long as it stays on the same drive.
func moveAside(exe string, dirs ...string) (moved string, err error) {
	for _, dir := range dirs {
		moved = filepath.Join(dir, fmt.Sprintf("%s%d.exe", movedPrefix, os.Getpid()))
		if err = os.Rename(exe, moved); err == nil {
			return moved, nil
		}
	}
	return "", err
}

// deleteAfterExit has a hidden PowerShell delete the exe that moveAside moved, for
// which this program has to end first. It tries for about 30 seconds.
func deleteAfterExit(moved string) error {
	name := filepath.Base(moved)
	if !filepath.IsAbs(moved) || !strings.HasPrefix(name, movedPrefix) || filepath.Ext(name) != ".exe" {
		return fmt.Errorf("%s isn't an exe that was moved to be deleted", moved)
	}
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	// The path goes in a variable, so that nothing in it is read as a command.
	const script = `for ($i = 0; $i -lt 150 -and (Test-Path -LiteralPath $env:TRAY_YOUNG_MOVED); $i++) { ` +
		`Remove-Item -LiteralPath $env:TRAY_YOUNG_MOVED -Force -ErrorAction Ignore; Start-Sleep -Milliseconds 200 }`
	// Its full path, so that another powershell.exe is never run.
	cmd := exec.Command(filepath.Join(system, `WindowsPowerShell\v1.0\powershell.exe`),
		"-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Env = append(os.Environ(), "TRAY_YOUNG_MOVED="+moved)
	cmd.Dir = system
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// reason says in a few words why a file or folder couldn't be changed.
func reason(err error) string {
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		return "another program is using it"
	}
	var path *fs.PathError
	if errors.As(err, &path) {
		err = path.Err
	}
	var link *os.LinkError
	if errors.As(err, &link) {
		err = link.Err
	}
	return strings.TrimSuffix(err.Error(), ".")
}
