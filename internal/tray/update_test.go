package tray

import (
	"errors"
	"testing"
	"time"

	"github.com/RyanDBurke/tray-young/internal/refresh"
	"github.com/RyanDBurke/tray-young/internal/win"
)

func TestUpdateStates(t *testing.T) {
	for _, tt := range []struct {
		name   string
		from   updateState
		result updateResult
		want   updateState
	}{
		{"there's none", noUpdate, foundNone, noUpdate},
		{"there's one", noUpdate, foundUpdate, updateReady},
		{"it's gone again", updateReady, foundNone, noUpdate},
		{"a check while downloading", updateDownloading, foundUpdate, updateDownloading},
		{"one that finds none", updateDownloading, foundNone, updateDownloading},
		{"a check while trying again", updateRetrying, foundUpdate, updateRetrying},
		{"a check after a failure", updateFailed, foundUpdate, updateReady},
		{"a check after two", updateFailedAgain, foundUpdate, updateReady},
		{"it's open", updateDownloading, openedUpdate, updateReady},
		{"it's open the second time", updateRetrying, openedUpdate, updateReady},
		{"it failed", updateDownloading, openFailed, updateFailed},
		{"it failed again", updateRetrying, openFailed, updateFailedAgain},
	} {
		if got := tt.from.after(tt.result); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
	for _, tt := range []struct {
		from, want            updateState
		download, openWebsite bool
	}{
		{noUpdate, noUpdate, false, false},
		{updateReady, updateDownloading, true, false},
		{updateDownloading, updateDownloading, false, false},
		{updateFailed, updateRetrying, true, false},
		{updateRetrying, updateRetrying, false, false},
		{updateFailedAgain, updateFailedAgain, false, true},
	} {
		if got, download, openWebsite := tt.from.picked(); got != tt.want || download != tt.download || openWebsite != tt.openWebsite {
			t.Errorf("picking it in state %d: got %d, %v, %v", tt.from, got, download, openWebsite)
		}
		if (updateTexts[tt.from] == "") != (tt.from == noUpdate) {
			t.Errorf("in state %d the button says %q", tt.from, updateTexts[tt.from])
		}
	}
}

// Without a connection a download fails right away. A double click then mustn't try
// again, and a click too many mustn't open the website.
func TestDoubleClickOnUpdate(t *testing.T) {
	m, _ := openTestMenu(96)
	m.updating = updateReady
	m.layout = layOutMenu(len(sizes), true, 96)
	downloads := 0
	tr := &tray{updating: updateReady}
	tr.menu = *m
	m = &tr.menu
	m.picked = func(item menuItem) {
		if item != updateItem {
			t.Fatalf("picked item %d", item)
		}
		now, download, openWebsite := tr.updating.picked()
		if openWebsite {
			t.Fatal("it opened the website")
		}
		tr.setUpdating(now)
		if download {
			downloads++
			tr.setUpdating(tr.updating.after(openFailed))
		}
	}
	for range 4 {
		clickAt(m, middle(m.layout.items[updateItem]))
	}
	if downloads != 1 || m.updating != updateFailed {
		t.Errorf("downloaded %d times, and the button says %q", downloads, updateTexts[m.updating])
	}
	m.clicksFrom = time.Time{} // later
	clickAt(m, middle(m.layout.items[updateItem]))
	if downloads != 2 || m.updating != updateFailedAgain {
		t.Errorf("later: downloaded %d times, and the button says %q", downloads, updateTexts[m.updating])
	}
}

// Nothing in an open menu moves because of a check.
func TestCheckWhileMenuIsOpen(t *testing.T) {
	m, _ := openTestMenu(96)
	m.setUpdating(updateReady)
	if m.updating != noUpdate {
		t.Error("the button came up in an open menu")
	}
	m.updating = updateReady
	m.setUpdating(noUpdate)
	if m.updating != updateReady {
		t.Error("the button went away in an open menu")
	}
}

// The tray's own messages lead to the right state, and a download runs once.
func TestTrayUpdates(t *testing.T) {
	opened := make(chan struct{}, 9)
	tr := &tray{updates: Updates{Open: func() error { opened <- struct{}{}; return errors.New("offline") }}}
	send := func(result updateResult) { tr.wndProc(0, wmUpdate, uintptr(result), 0) }
	send(foundUpdate)
	if tr.updating != updateReady {
		t.Fatalf("after a check it's %d", tr.updating)
	}
	tr.menuPicked(updateItem)
	tr.menuPicked(updateItem)
	<-opened
	if tr.updating != updateDownloading {
		t.Errorf("while downloading it's %d", tr.updating)
	}
	send(openFailed)
	if tr.updating != updateFailed || len(opened) != 0 {
		t.Errorf("after a failure it's %d, with %d more downloads", tr.updating, len(opened))
	}
}

// The dot has to come and go in a popup that's open, though the games are the same.
func TestDotIsDrawn(t *testing.T) {
	p := popup{dpi: win.TaskbarDPI()}
	draws := 0
	for _, dot := range []bool{false, true, true, false} {
		before := p.layout.size
		p.layout.size.X = -1
		_ = p.update(&refresh.Scores{}, nil, dot) // there's no window to show
		if p.layout.size.X >= 0 {
			draws++
		} else {
			p.layout.size = before
		}
	}
	if draws != 3 {
		t.Errorf("drawn %d times, want 3", draws)
	}
}
