package tray

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestExpandKnownFolder(t *testing.T) {
	system, err := windows.KnownFolderPath(windows.FOLDERID_System, 0)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct{ path, want string }{
		{windows.GUID(*windows.FOLDERID_System).String() + `\a.exe`, system + `\a.exe`},
		{`C:\Apps\a.exe`, `C:\Apps\a.exe`},
		{`{not a folder}\a.exe`, `{not a folder}\a.exe`},
		{`{unfinished`, `{unfinished`},
		{"", ""},
	}
	for _, tt := range tests {
		if got := expandKnownFolder(tt.path); got != tt.want {
			t.Errorf("%q: got %q, want %q", tt.path, got, tt.want)
		}
	}
}

func TestSamePath(t *testing.T) {
	if !samePath(`C:\Apps\Tray-Young.exe`, `c:\apps\.\tray-young.exe`) {
		t.Error("the same path in another case counts as different")
	}
	if samePath(`C:\Apps\a.exe`, `C:\Apps\b.exe`) || samePath("", "") {
		t.Error("different or empty paths count as the same")
	}
}
