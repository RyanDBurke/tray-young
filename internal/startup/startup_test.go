package startup

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows/registry"
)

const (
	exe   = `C:\My Apps\tray-young.exe`
	moved = `D:\tray-young.exe`
)

var now = time.Date(2026, 12, 7, 21, 3, 20, 0, time.UTC)

// offByWindows is a mark that Windows wrote when an app was turned off in it.
var offByWindows = []byte{0x03, 0, 0, 0, 0xD0, 0x32, 0x7C, 0x63, 0x8E, 0x86, 0xDD, 0x01}

// testKeys has the test use keys of its own, in place of the user's.
func testKeys(t *testing.T) {
	t.Helper()
	oldRun, oldMarks, oldOwn := runKey, marksKey, ownKey
	top := fmt.Sprintf(`Software\TrayYoungStartupTest%d`, os.Getpid())
	runKey, marksKey, ownKey = top+`\Run`, top+`\Marks`, top+`\Own`
	t.Cleanup(func() {
		// A key can only be deleted once it has none below it.
		for _, key := range []string{runKey, marksKey, ownKey, top} {
			if err := registry.DeleteKey(registry.CURRENT_USER, key); err != nil && err != registry.ErrNotExist {
				t.Errorf("deleting the test's key %s: %v", key, err)
			}
		}
		runKey, marksKey, ownKey = oldRun, oldMarks, oldOwn
	})
}

// change does something to one of the test's keys, as Windows or a user would.
func change(t *testing.T, key string, do func(registry.Key) error) {
	t.Helper()
	k, _, err := registry.CreateKey(registry.CURRENT_USER, key, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	if err := do(k); err != nil {
		t.Fatal(err)
	}
}

func setMark(t *testing.T, mark []byte) {
	t.Helper()
	change(t, marksKey, func(k registry.Key) error { return k.SetBinaryValue(name, mark) })
}

func removeCommand(t *testing.T) {
	t.Helper()
	change(t, runKey, func(k registry.Key) error { return k.DeleteValue(name) })
}

func register(t *testing.T, exe string) {
	t.Helper()
	if err := Register(exe); err != nil {
		t.Fatal(err)
	}
}

func set(t *testing.T, on bool) {
	t.Helper()
	if err := Set(exe, on, now); err != nil {
		t.Fatal(err)
	}
}

func check(t *testing.T, when string, on bool, wantCommand string) {
	t.Helper()
	if got := On(); got != on {
		t.Errorf("%s: on is %v, want %v", when, got, on)
	}
	if got, _ := currentCommand(); got != wantCommand {
		t.Errorf("%s: the command is %s, want %s", when, got, wantCommand)
	}
}

func TestRegister(t *testing.T) {
	testKeys(t)
	check(t, "before the first run", false, "")
	register(t, exe)
	check(t, "after the first run", true, `"C:\My Apps\tray-young.exe" --startup`)
	register(t, moved)
	check(t, "after moving", true, `"D:\tray-young.exe" --startup`)
}

func TestStaysOff(t *testing.T) {
	for name, turnOff := range map[string]func(*testing.T){
		"in the app":  func(t *testing.T) { set(t, false) },
		"in Windows":  func(t *testing.T) { setMark(t, offByWindows) },
		"after on":    func(t *testing.T) { set(t, true); set(t, false) },
		"in both":     func(t *testing.T) { set(t, false); setMark(t, offByWindows) },
		"Windows 07s": func(t *testing.T) { setMark(t, []byte{7, 0, 0, 0}) },
	} {
		t.Run(name, func(t *testing.T) {
			testKeys(t)
			register(t, exe)
			turnOff(t)
			// The command stays, or Windows' list wouldn't have the app.
			check(t, "turned off", false, `"C:\My Apps\tray-young.exe" --startup`)
			register(t, exe)
			check(t, "run again", false, `"C:\My Apps\tray-young.exe" --startup`)
			register(t, moved)
			check(t, "moved and run again", false, `"D:\tray-young.exe" --startup`)
			set(t, true)
			check(t, "turned on again", true, `"C:\My Apps\tray-young.exe" --startup`)
		})
	}
}

func TestOffBeforeTheFirstRun(t *testing.T) {
	testKeys(t)
	setMark(t, offByWindows) // from a copy whose settings were removed
	register(t, exe)
	check(t, "after the first run", false, `"C:\My Apps\tray-young.exe" --startup`)
}

func TestRemovedSomeOtherWay(t *testing.T) {
	testKeys(t)
	register(t, exe)
	removeCommand(t)
	register(t, exe)
	check(t, "run again", false, "")
	set(t, true)
	check(t, "turned on", true, `"C:\My Apps\tray-young.exe" --startup`)
}

func TestMarks(t *testing.T) {
	testKeys(t)
	register(t, exe)
	for _, tt := range []struct {
		mark []byte
		want bool
	}{
		{[]byte{2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, true},
		{[]byte{6, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, true},
		{offByWindows, false},
		{nil, true},
	} {
		setMark(t, tt.mark)
		if got := On(); got != tt.want {
			t.Errorf("% X: on is %v, want %v", tt.mark, got, tt.want)
		}
	}
	change(t, marksKey, func(k registry.Key) error { return k.SetStringValue(name, "3") })
	if !On() {
		t.Error("text instead of a mark counts as off")
	}
}

// What the app writes has to look like what Windows does.
func TestSetWritesWindowsMarks(t *testing.T) {
	testKeys(t)
	read := func() []byte {
		k, err := registry.OpenKey(registry.CURRENT_USER, marksKey, registry.QUERY_VALUE)
		if err != nil {
			t.Fatal(err)
		}
		defer k.Close()
		mark, _, err := k.GetBinaryValue(name)
		if err != nil {
			t.Fatal(err)
		}
		return mark
	}
	set(t, true)
	if got, want := read(), []byte{2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}; !bytes.Equal(got, want) {
		t.Errorf("on: got % X, want % X", got, want)
	}
	// Windows wrote offByWindows within the second that starts at now, so only
	// the time's lower bytes differ.
	set(t, false)
	if got, want := read(), offByWindows; len(got) != len(want) || !bytes.Equal(got[:4], want[:4]) || !bytes.Equal(got[8:], want[8:]) {
		t.Errorf("off: got % X, want about % X", got, want)
	}
}

func TestPathTooLong(t *testing.T) {
	testKeys(t)
	most := maxCommand - len(`"" `+Flag)
	long := func(n int) string { return `C:\` + strings.Repeat("é", n-len(`C:\`)) }
	if _, err := command(long(most)); err != nil {
		t.Errorf("one that just fits: %v", err)
	}
	for _, path := range []string{long(most + 1), ""} {
		if Register(path) == nil || Set(path, true, now) == nil {
			t.Errorf("a path of %d bytes gives no error", len(path))
		}
		check(t, "after an error", false, "")
	}
	// It wasn't added, so the next run tries again.
	register(t, exe)
	check(t, "after moving it to a shorter path", true, `"C:\My Apps\tray-young.exe" --startup`)
}

func TestRemove(t *testing.T) {
	testKeys(t)
	if err := Remove(); err != nil {
		t.Errorf("before it's added: %v", err)
	}
	register(t, exe)
	set(t, false)
	other := func(k registry.Key) error { return k.SetStringValue("Another app", "x") }
	change(t, runKey, other)
	if err := Remove(); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{runKey, marksKey} {
		k, err := registry.OpenKey(registry.CURRENT_USER, key, registry.QUERY_VALUE)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := k.GetValue(name, nil); err != registry.ErrNotExist {
			t.Errorf("%s still has the app: %v", key, err)
		}
		if _, _, err := k.GetStringValue("Another app"); key == runKey && err != nil {
			t.Errorf("another app was removed: %v", err)
		}
		k.Close()
	}
	if err := Remove(); err != nil {
		t.Errorf("the second time: %v", err)
	}
}

// Before Flag, the command was only the path. Whether it's on mustn't change.
func TestRegisterAddsTheFlag(t *testing.T) {
	for _, on := range []bool{true, false} {
		testKeys(t)
		register(t, exe)
		set(t, on)
		change(t, runKey, func(k registry.Key) error { return k.SetStringValue(name, `"`+exe+`"`) })
		register(t, exe)
		check(t, "after an update", on, `"C:\My Apps\tray-young.exe" --startup`)
	}
}
