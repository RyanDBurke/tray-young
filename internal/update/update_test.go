package update

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"golang.org/x/sys/windows"
)

func TestRun(t *testing.T) {
	bad := errors.New("offline")
	const min, day = time.Minute, 24 * time.Hour
	for _, tt := range []struct {
		name      string
		errs      []error         // of each check; none after these
		checks    []time.Duration // when they are, since the start
		published int
	}{
		{"once a day", nil, []time.Duration{0, day, 2 * day, 3 * day}, 4},
		{"no connection yet", []error{bad, bad}, []time.Duration{0, min, 3 * min, 3*min + day}, 2},
		{"it keeps failing", []error{bad, bad, bad, bad, bad, bad, bad, bad},
			[]time.Duration{0, min, 3 * min, 7 * min, 15 * min, 30 * min, 90 * min, 150 * min, 210 * min}, 1},
		{"it fails later", []error{nil, bad}, []time.Duration{0, day, day + min, 2*day + min}, 3},
	} {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			start := time.Now()
			var checks []time.Duration
			published, cleaned := 0, 0
			w := &Watcher{
				isNewer:   func(v string) bool { return v == "0.2.0" },
				removeOld: func() { cleaned++ },
				latest: func(context.Context) (Release, error) {
					checks = append(checks, time.Since(start))
					i := len(checks) - 1
					if len(checks) == len(tt.checks) {
						defer cancel()
					}
					if i < len(tt.errs) && tt.errs[i] != nil {
						return Release{}, tt.errs[i]
					}
					return Release{Version: "0.2.0"}, nil
				},
			}
			w.Run(ctx, func(available bool) {
				if !available {
					t.Errorf("%s: there's no update", tt.name)
				}
				published++
			})
			// The last check is canceled before it's published.
			if !slices.Equal(checks, tt.checks) || published != tt.published-1 || cleaned != 1 {
				t.Errorf("%s: checked at %v and published %d times, want %v and %d; cleaned up %d times",
					tt.name, checks, published, tt.checks, tt.published-1, cleaned)
			}
		})
	}
}

func TestWatcherDownload(t *testing.T) {
	version := "0.1.0"
	var did []string
	w := &Watcher{
		isNewer:   func(v string) bool { return v != "0.1.0" },
		removeOld: func() { did = append(did, "clean up") },
		latest:    func(context.Context) (Release, error) { return Release{Version: version}, nil },
		download: func(_ context.Context, r Release) (string, error) {
			did = append(did, "download "+r.Version)
			return "x.exe", nil
		},
	}
	check := func(want bool) {
		t.Helper()
		ctx, cancel := context.WithCancel(context.Background())
		w.Run(ctx, func(got bool) {
			if got != want {
				t.Errorf("%s: got %v", version, got)
			}
			cancel()
		})
	}
	check(false)
	if exe, err := w.Download(context.Background()); err == nil {
		t.Errorf("without an update, it downloaded %s", exe)
	}
	version, did = "0.2.0", nil
	check(true)
	if exe, err := w.Download(context.Background()); err != nil || exe != "x.exe" {
		t.Errorf("got %q, %v", exe, err)
	}
	if want := []string{"clean up", "clean up", "download 0.2.0"}; !slices.Equal(did, want) {
		t.Errorf("did %q, want %q", did, want)
	}
}

func TestRemoveOld(t *testing.T) {
	temp := useTemp(t)
	write := func(parts ...string) string {
		t.Helper()
		path := filepath.Join(append([]string{temp}, parts...)...)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	exists := func(path string) bool { _, err := os.Lstat(path); return err == nil }

	old, err := save([]byte("old"))
	if err != nil {
		t.Fatal(err)
	}
	used := write(folderPrefix+"used", exeName)
	stay := []string{
		used,
		write(folderPrefix+"other", "notes.txt"),
		write("tray-young", exeName),
		write(folderPrefix + "file"),
	}
	h, err := windows.CreateFile(windows.StringToUTF16Ptr(used), windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	RemoveOld()
	windows.CloseHandle(h)
	if exists(filepath.Dir(old)) {
		t.Error("the old download is still there")
	}
	for _, path := range stay {
		if !exists(path) {
			t.Errorf("%s is gone", path)
		}
	}
	RemoveOld()
	if exists(filepath.Dir(used)) {
		t.Error("the one that was in use is still there")
	}
}
