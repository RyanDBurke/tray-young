package update

import (
	"os"
	"path/filepath"
)

const (
	exeName = "tray-young.exe"

	// folderPrefix starts the name of each download's temp folder.
	folderPrefix = "tray-young-update-"
)

// save puts an exe in a new temp folder, and returns its path.
func save(contents []byte) (exe string, err error) {
	dir, err := os.MkdirTemp("", folderPrefix+"*")
	if err != nil {
		return "", err
	}
	exe = filepath.Join(dir, exeName)
	if err := os.WriteFile(exe, contents, 0o755); err != nil {
		remove(dir)
		return "", err
	}
	return exe, nil
}

// RemoveOld deletes earlier downloads. One that's running can't be deleted, and stays
// until the next time.
func RemoveOld() {
	temp := os.TempDir()
	entries, _ := os.ReadDir(temp) // if it fails, unused files stay there
	for _, entry := range entries {
		// Not a link, which isn't a folder here.
		if ok, _ := filepath.Match(folderPrefix+"*", entry.Name()); ok && entry.IsDir() {
			remove(filepath.Join(temp, entry.Name()))
		}
	}
}

// remove deletes a download's folder. Never os.RemoveAll: anything else in there isn't
// the app's.
func remove(dir string) {
	os.Remove(filepath.Join(dir, exeName))
	os.Remove(dir)
}
