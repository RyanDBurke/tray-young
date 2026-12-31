package uninstall

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/RyanDBurke/tray-young/internal/tray"
)

func TestSteps(t *testing.T) {
	bad := errors.New("it went wrong")
	all := []string{"ask", "close", "move", "files", "entries", "release", "ask", "release"}
	leftovers := []string{"ask", "close", "move", "files", "entries", "ask", "release"}
	tests := []struct {
		name                            string
		answer                          string
		closing, moving, files, entries error
		want                            []string
		wantTitle, wantNote             string
	}{
		{name: "all goes well", want: all, wantTitle: "Uninstalled"},
		{name: "cancel", answer: tray.Cancel, want: []string{"ask"}, wantTitle: "Uninstall Tray Young?"},
		{name: "closing the question", answer: "-", want: []string{"ask"}, wantTitle: "Uninstall Tray Young?"},
		{name: "the app won't close", closing: tray.ErrStillRunning, want: []string{"ask", "close", "ask"},
			wantTitle: "It couldn't be uninstalled", wantNote: "didn't close"},
		{name: "the exe can't be moved", moving: bad, want: []string{"ask", "close", "move", "release", "ask"},
			wantTitle: "It couldn't be uninstalled", wantNote: "didn't let it"},
		{name: "a file is left", files: bad, want: leftovers, wantTitle: "Error", wantNote: "leftovers"},
		{name: "an entry is left", entries: bad, want: leftovers, wantTitle: "Error", wantNote: "leftovers"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.answer == "" {
				tt.answer = uninstallButton
			}
			var did []string
			var last tray.Screen
			do := func(what string) { did = append(did, what) }
			steps{
				ask: func(s tray.Screen) string {
					do("ask")
					last = s
					return tt.answer
				},
				work: func(work func()) { work() },
				closeApp: func() (func(), error) {
					do("close")
					return func() { do("release") }, tt.closing
				},
				moveExe:       func() error { do("move"); return tt.moving },
				removeFiles:   func() error { do("files"); return tt.files },
				removeEntries: func() error { do("entries"); return tt.entries },
			}.run()
			if !slices.Equal(did, tt.want) {
				t.Errorf("did %q, want %q", did, tt.want)
			}
			if last.Title != tt.wantTitle || !strings.Contains(last.Note, tt.wantNote) {
				t.Errorf("the last screen says %q and %q", last.Title, last.Note)
			}
		})
	}
}

// Enter picks the last button, which mustn't uninstall.
func TestCancelIsTheDefault(t *testing.T) {
	steps{ask: func(s tray.Screen) string {
		if s.Buttons[len(s.Buttons)-1] != tray.Cancel || !s.Danger {
			t.Errorf("the question is %+v", s)
		}
		return ""
	}}.run()
}

// Each part fails twice, and the third try goes well. What's done isn't done again.
func TestTryingAgain(t *testing.T) {
	var did, notes []string
	count := map[string]int{}
	do := func(what string) error {
		did = append(did, what)
		if count[what]++; count[what] < 3 {
			return errors.New("in use")
		}
		return nil
	}
	var last tray.Screen
	steps{
		ask: func(s tray.Screen) string {
			last = s
			if s.Danger {
				return uninstallButton
			}
			notes = append(notes, s.Note)
			return s.Buttons[len(s.Buttons)-1]
		},
		work:          func(work func()) { work() },
		closeApp:      func() (func(), error) { return func() {}, nil },
		moveExe:       func() error { return do("move") },
		removeFiles:   func() error { return do("files") },
		removeEntries: func() error { return nil },
	}.run()
	if want := []string{"move", "move", "move", "files", "files", "files"}; !slices.Equal(did, want) || last.Title != "Uninstalled" {
		t.Errorf("did %q, and the last screen is %q", did, last.Title)
	}
	for i, note := range notes {
		if want := i == 1 || i == 3; strings.Contains(note, "Still stuck?") != want {
			t.Errorf("failure %d says %q", i+1, note)
		}
	}
}
