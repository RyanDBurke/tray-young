package tray

import (
	"fmt"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestCloseRunning(t *testing.T) {
	lock := fmt.Sprintf(`Local\TrayYoungTest%d`, os.Getpid())
	if IsRunning(lock) {
		t.Fatal("it's running before it starts")
	}
	app, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(lock))
	if err != nil {
		t.Fatal(err)
	}
	if !IsRunning(lock) {
		t.Error("it isn't running")
	}
	if _, err := closeRunning(lock, 0, func() {}); err != ErrStillRunning {
		t.Errorf("when the app doesn't close: %v", err)
	}

	asked := 0
	release, err := closeRunning(lock, 10*time.Second, func() {
		if asked++; asked == 2 {
			windows.CloseHandle(app)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if !IsRunning(lock) {
		t.Error("the app could start before release")
	}
	release()
	release() // does nothing
	if IsRunning(lock) {
		t.Error("the mutex is still taken after release")
	}
}
