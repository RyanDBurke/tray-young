package win

import (
	"path/filepath"
	"testing"
)

func TestShortcut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "It's a test é.lnk")
	if _, err := ShortcutTarget(path); err == nil {
		t.Error("no error for one that isn't there")
	}
	// The second one takes the first one's place. Neither exe exists.
	for _, exe := range []string{`C:\My Apps\é\tray-young.exe`, `C:\Other\tray-young.exe`} {
		if err := CreateShortcut(path, exe); err != nil {
			t.Fatal(err)
		}
		if got, err := ShortcutTarget(path); err != nil || got != exe {
			t.Errorf("got %q and %v, want %q", got, err, exe)
		}
	}
}
