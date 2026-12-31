package uninstall

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows/registry"
)

// testEntry has the test use an entry of its own, in place of the user's.
func testEntry(t *testing.T) {
	t.Helper()
	old := entryKey
	entryKey = fmt.Sprintf(`Software\TrayYoungUninstallTest%d`, os.Getpid())
	t.Cleanup(func() {
		if err := removeEntry(); err != nil {
			t.Errorf("deleting the test's key: %v", err)
		}
		entryKey = old
	})
}

// text returns one of the entry's values, or "" if it isn't there.
func text(t *testing.T, name string) string {
	t.Helper()
	k, err := registry.OpenKey(registry.CURRENT_USER, entryKey, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	value, _, _ := k.GetStringValue(name)
	return value
}

func TestRegister(t *testing.T) {
	testEntry(t)
	exe := filepath.Join(t.TempDir(), "my apps", "tray-young.exe")
	write(t, exe, string(make([]byte, 4096)))
	for _, tt := range []struct{ name, exe, version, wantVersion string }{
		{"the first time", exe, "v0.2.0", "0.2.0"},
		{"after an update", exe, "v0.3.0", "0.3.0"},
		{"after a move, to a build without a version", `D:\tray-young.exe`, "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := Register(tt.exe, tt.version); err != nil {
				t.Fatal(err)
			}
			for name, want := range map[string]string{
				"DisplayName":     "Tray Young",
				"DisplayVersion":  tt.wantVersion,
				"DisplayIcon":     `"` + tt.exe + `",0`,
				"UninstallString": `"` + tt.exe + `" --uninstall`,
			} {
				if got := text(t, name); got != want {
					t.Errorf("%s: got %q, want %q", name, got, want)
				}
			}
		})
	}
}

func TestRemoveEntry(t *testing.T) {
	testEntry(t)
	if err := Register(`C:\tray-young.exe`, ""); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the second time, there's nothing left
		if err := removeEntry(); err != nil {
			t.Fatal(err)
		}
		if k, err := registry.OpenKey(registry.CURRENT_USER, entryKey, registry.QUERY_VALUE); err != registry.ErrNotExist {
			k.Close()
			t.Fatalf("the entry is still there: %v", err)
		}
	}
}
