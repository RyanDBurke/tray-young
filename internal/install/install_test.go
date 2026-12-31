package install

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/tray"
)

func TestSteps(t *testing.T) {
	bad := errors.New("it went wrong")
	const (
		ask     = "Tray Young"
		teams   = "Pick your favorites"
		done    = "Installed"
		running = "Tray Young is running"
		failed  = "It couldn't be installed"
		closed  = "Tray Young didn't start"
	)
	tests := []struct {
		name               string
		now                state
		answers            []string // to each screen; none after these
		installing, starts error
		want               []string // the screens, and what's done in between
		wantNote           string   // of the last screen
	}{
		{"install, with teams", notInstalled, []string{"Install", "Done"}, nil, nil,
			[]string{ask, teams, "install DAL,LAL", "start", done}, ""},
		{"install, without teams", notInstalled, []string{"Install", "Skip"}, nil, nil,
			[]string{ask, teams, "install as they were", "start", done}, ""},
		{"cancel", notInstalled, []string{tray.Cancel}, nil, nil, []string{ask}, ""},
		{"Esc", notInstalled, []string{""}, nil, nil, []string{ask}, ""},
		{"back from the teams", notInstalled, []string{"Install", "", "Install", "", tray.Cancel}, nil, nil,
			[]string{ask, teams, ask, teams, ask}, ""},
		{"it can't be installed", notInstalled, []string{"Install", "Skip"}, bad, nil,
			[]string{ask, teams, "install as they were", failed}, "save its files."},
		{"trying again", notInstalled, []string{"Install", "Done", "Try again", tray.Cancel}, bad, nil,
			[]string{ask, teams, "install DAL,LAL", failed, "install DAL,LAL", failed}, "Restart your PC"},
		{"no space", notInstalled, []string{"Install", "Skip"}, &os.PathError{Err: windows.ERROR_DISK_FULL}, nil,
			[]string{ask, teams, "install as they were", failed}, "out of space"},
		{"the old one won't close", canUpdate, []string{"Update"}, tray.ErrStillRunning, nil,
			[]string{ask, "install as they were", "It couldn't be updated"}, "didn't close."},
		{"it doesn't start", notInstalled, []string{"Install", "Skip"}, nil, bad,
			[]string{ask, teams, "install as they were", "start", closed}, "didn't open."},
		{"starting it again", notInstalled, []string{"Install", "Skip", "Try again"}, nil, bad,
			[]string{ask, teams, "install as they were", "start", closed, "start", closed}, "Still stuck? Restart"},
		{"update", canUpdate, []string{"Update"}, nil, nil,
			[]string{ask, "install as they were", "start", "Updated"}, ""},
		{"no update", canUpdate, []string{tray.Cancel}, nil, nil, []string{ask}, ""},
		{"opened again", upToDate, nil, nil, nil, []string{"start", running}, ""},
		{"opened, but it doesn't start", upToDate, nil, nil, bad, []string{"start", closed}, "didn't open."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			answers := tt.answers
			var did []string
			var last tray.Screen
			steps{
				ask: func(s tray.Screen) (answer string) {
					did, last = append(did, s.Title), s
					if len(answers) > 0 {
						answer, answers = answers[0], answers[1:]
					}
					return answer
				},
				work:  func(work func()) { work() },
				teams: func() []string { return []string{"DAL", "LAL"} },
				install: func(teams []string) error {
					if teams == nil {
						did = append(did, "install as they were")
					} else {
						did = append(did, "install "+strings.Join(teams, ","))
					}
					return tt.installing
				},
				start: func() error { did = append(did, "start"); return tt.starts },
			}.run(tt.now)
			if !slices.Equal(did, tt.want) {
				t.Errorf("did %q, want %q", did, tt.want)
			}
			if !strings.Contains(last.Note, tt.wantNote) || (last.Note == "") != (tt.wantNote == "") {
				t.Errorf("the last note is %q, want %q", last.Note, tt.wantNote)
			}
			if strings.Contains(last.Note, "Still stuck") != slices.Contains(tt.answers, tray.TryAgain) {
				t.Errorf("the last note is %q, after the answers %q", last.Note, tt.answers)
			}
			if good := last.Title == done || last.Title == "Updated"; last.Good != good || last.Where != (last.Title == done || last.Title == running) {
				t.Errorf("the last screen is %+v", last)
			}
		})
	}
}

// Picking no teams and Done clears the ones that were saved. Skip doesn't.
func TestNoTeams(t *testing.T) {
	answers := []string{installButton, doneButton}
	teams, ok := steps{
		ask:   func(tray.Screen) string { a := answers[0]; answers = answers[1:]; return a },
		teams: func() []string { return nil },
	}.askInstall()
	if !ok || teams == nil || len(teams) != 0 {
		t.Errorf("got %#v, %v", teams, ok)
	}
}
