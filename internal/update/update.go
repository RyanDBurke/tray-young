// Package update finds out from GitHub whether there's a newer release of the app, and
// downloads it.
package update

import (
	"context"
	"errors"
	"sync/atomic"
	"time"
)

const (
	checkEvery = 24 * time.Hour

	// lastRetry is how long to wait after a failed check, once retries are used up.
	lastRetry = time.Hour
)

// retries is how long to wait after the first failures in a row. The app starts with
// Windows, often before there's a connection.
var retries = [...]time.Duration{time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute, 15 * time.Minute}

// Watcher checks for a newer release. Make one with New.
type Watcher struct {
	isNewer func(version string) bool
	newest  atomic.Pointer[Release] // nil until there's a newer one

	// Parts that tests replace.
	latest    func(context.Context) (Release, error)
	download  func(context.Context, Release) (exe string, err error)
	removeOld func()
}

// New returns a Watcher. isNewer reports whether a version, such as "0.2.0", is newer
// than the app's own.
func New(isNewer func(version string) bool) *Watcher {
	c := newClient()
	return &Watcher{isNewer: isNewer, latest: c.latest, download: c.download, removeOld: RemoveOld}
}

// Run checks right away and then about once a day, until ctx is canceled. After each
// check that worked, it calls publish with whether there's a newer release. One that
// failed is tried again later, without a word.
//
// It blocks, so give it its own goroutine.
func (w *Watcher) Run(ctx context.Context, publish func(available bool)) {
	w.removeOld()
	failures := 0 // in a row
	for {
		wait := checkEvery
		release, err := w.latest(ctx)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			failures++
			wait = retryDelay(failures)
		default:
			failures = 0
			available := w.isNewer(release.Version)
			if available {
				w.newest.Store(&release)
			}
			publish(available)
		}
		// Go's timers count time spent asleep.
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func retryDelay(failures int) time.Duration {
	if failures > len(retries) {
		return lastRetry
	}
	return retries[failures-1]
}

// Download downloads the newer release that Run found, and returns the path of its exe,
// in a temp folder of its own. Only an exe that's whole is ever put there. Call it once
// at a time.
func (w *Watcher) Download(ctx context.Context) (exe string, err error) {
	release := w.newest.Load()
	if release == nil {
		return "", errors.New("update: there's no newer release")
	}
	w.removeOld() // such as one that the user downloaded and then canceled
	return w.download(ctx, *release)
}
