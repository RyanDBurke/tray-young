package tray

import "github.com/RyanDBurke/tray-young/internal/win"

// website is where the user can download the app without its help.
const website = "https://rburke.dev/tray-young"

// Updates is how the tray finds out about a newer version, and gets it. Without its
// functions, there never is one.
type Updates struct {
	// Watch calls publish with whether there's a newer version, each time it has
	// checked. It blocks, and runs on a goroutine of its own.
	Watch func(publish func(available bool))

	// Open downloads the newer version and opens it, which asks the user whether to
	// update. It blocks, and is only called once Watch has found one.
	Open func() error
}

// updateState is what the menu's update button is for.
type updateState int

const (
	noUpdate updateState = iota // there's no button
	updateReady
	updateDownloading
	updateFailed      // once
	updateRetrying    // downloading after that
	updateFailedAgain // so it opens the website
)

// updateResult is what other goroutines tell the tray, with wmUpdate.
type updateResult uintptr

const (
	foundNone updateResult = iota
	foundUpdate
	openedUpdate
	openFailed
)

// updateTexts is what the button says.
var updateTexts = map[updateState]string{
	updateReady:       "Update available",
	updateDownloading: "Downloading…",
	updateFailed:      "The download didn't work. Try again",
	updateRetrying:    "Downloading…",
	updateFailedAgain: "Still didn't work. Click to get it from the website",
}

// busy reports whether it's downloading, so that the button does nothing.
func (s updateState) busy() bool { return s == updateDownloading || s == updateRetrying }

// after returns the state after a result.
func (s updateState) after(result updateResult) updateState {
	switch result {
	case openedUpdate:
		return updateReady // the user may choose Cancel, and come back
	case openFailed:
		if s == updateRetrying {
			return updateFailedAgain
		}
		return updateFailed
	}
	// The daily check. It mustn't let a second download start next to the first.
	switch {
	case s.busy():
		return s
	case result == foundUpdate:
		return updateReady // any failures were a while ago
	}
	return noUpdate
}

// picked returns the state after the button is picked, and what to do.
func (s updateState) picked() (now updateState, download, openWebsite bool) {
	switch s {
	case updateReady:
		return updateDownloading, true, false
	case updateFailed:
		return updateRetrying, true, false
	case updateFailedAgain:
		return s, false, true
	}
	return s, false, false
}

// watchUpdates starts looking for a newer version.
func (t *tray) watchUpdates() {
	if t.updates.Watch == nil {
		return
	}
	go t.updates.Watch(func(available bool) {
		result := foundNone
		if available {
			result = foundUpdate
		}
		win.PostMessage(t.hwnd, wmUpdate, uintptr(result), 0) // so the tray's own thread shows it
	})
}

// pickUpdate does what the menu's update button is for.
func (t *tray) pickUpdate() {
	now, download, openWebsite := t.updating.picked()
	t.setUpdating(now)
	switch {
	case download:
		go func() {
			result := openedUpdate
			if t.updates.Open() != nil {
				result = openFailed
			}
			win.PostMessage(t.hwnd, wmUpdate, uintptr(result), 0)
		}()
	case openWebsite:
		go win.OpenURL(website) // if it fails, the user can click again
	}
}

// setUpdating shows how the update is going, in the menu or the popup if one is open.
func (t *tray) setUpdating(now updateState) {
	t.updating = now
	t.menu.setUpdating(now)
	if t.popup.open {
		t.updatePopup()
	}
}

// setUpdating changes what the update button says. Whether there is one is only decided
// when the menu opens, or everything would move under the mouse.
func (m *menu) setUpdating(now updateState) {
	if !m.open || m.updating == noUpdate || now == noUpdate {
		return
	}
	m.updating = now
	// Without a connection, a download fails right away. The second half of a double
	// click would then try again, or open the website.
	m.clicksFrom = afterDoubleClick()
	_ = m.show() // if it fails, only the picture is old
}
