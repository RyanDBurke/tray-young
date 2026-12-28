// Package refresh keeps the scores up to date. It decides when to fetch next,
// and keeps the last good scores when a fetch fails.
package refresh

import (
	"context"
	"time"

	"github.com/RyanDBurke/tray-young/internal/games"
)

const (
	liveInterval = time.Minute // while games are on
	idleInterval = time.Hour   // otherwise, to notice schedule changes
	maxRetry     = 15 * time.Minute
)

// Source is where the games come from.
type Source interface {
	// Games returns the games on a date. skipped is how many were left out
	// because they couldn't be read.
	Games(ctx context.Context, day time.Time) (list []games.Game, skipped int, err error)
}

// Scores is everything known after a refresh.
type Scores struct {
	// Today is empty both on a day with no games and when they couldn't be
	// fetched yet. TodayKnown tells the two apart.
	Today      []games.Game
	TodayKnown bool

	// LastNight is only kept up to date while games.ShowLastNight says to show
	// it.
	LastNight []games.Game

	// How many games are missing from each list because they couldn't be read.
	TodaySkipped, LastNightSkipped int

	// Updated is when the last refresh that worked began, or zero if none has.
	// Err is why the latest one failed, or nil if it worked. If it's set, the
	// scores are as old as Updated says.
	Updated time.Time
	Err     error
}

// Refresher fetches the scores and keeps the latest. Make one with New.
type Refresher struct {
	source Source
	scores Scores

	day            time.Time // the date scores.Today is for, from games.Day
	lastNightKnown bool
	failures       int // in a row
}

// New returns a Refresher that gets its games from source.
func New(source Source) *Refresher {
	return &Refresher{source: source}
}

// Run refreshes the scores right away and then whenever they're due, until ctx
// is canceled. It calls publish after every refresh, including one that failed.
//
// It blocks, so give it its own goroutine. publish runs on that goroutine too,
// and mustn't change the lists it's given.
func (r *Refresher) Run(ctx context.Context, publish func(Scores)) {
	for {
		r.refresh(ctx, time.Now())
		if ctx.Err() != nil {
			return
		}
		publish(r.scores)

		now := time.Now()
		due := next(r.scores, r.failures, now)
		// Go's timers count time spent asleep, so one that came due during
		// sleep fires as soon as the computer wakes.
		select {
		case <-ctx.Done():
			return
		case <-time.After(due.Sub(now)):
		}
		r.checkWoke(due, time.Now())
	}
}

// checkWoke forgets earlier failures if the refresh due at due is only starting
// now because the computer was asleep. Whatever was wrong before may not be
// now, and the first try often fails because Wi-Fi isn't back yet.
func (r *Refresher) checkWoke(due, now time.Time) {
	if now.Sub(due) > liveInterval {
		r.failures = 0
	}
}

// refresh fetches today's games, and last night's if they're shown and not all
// over. If either fails, the games from before stay.
func (r *Refresher) refresh(ctx context.Context, now time.Time) {
	r.changeDay(games.Day(now))

	list, skipped, err := r.source.Games(ctx, r.day)
	if err == nil {
		r.scores.Today, r.scores.TodaySkipped, r.scores.TodayKnown = list, skipped, true

		// Last night's games may not be over, even in the morning: the
		// computer could have gone to sleep in the middle of them.
		if games.ShowLastNight(list, now) && (!r.lastNightKnown || !allOver(r.scores.LastNight)) {
			list, skipped, err = r.source.Games(ctx, r.day.AddDate(0, 0, -1))
			if err == nil {
				r.scores.LastNight, r.scores.LastNightSkipped, r.lastNightKnown = list, skipped, true
			}
		}
	}

	r.scores.Err = err
	if err != nil {
		r.failures++
		return
	}
	r.failures = 0
	r.scores.Updated = now
}

// changeDay moves on to day, if it isn't already there. Today's games become
// last night's, unless more than a day has gone by.
func (r *Refresher) changeDay(day time.Time) {
	if day.Equal(r.day) {
		return
	}
	if day.AddDate(0, 0, -1).Equal(r.day) {
		r.scores.LastNight, r.scores.LastNightSkipped, r.lastNightKnown = r.scores.Today, r.scores.TodaySkipped, r.scores.TodayKnown
	} else {
		r.scores.LastNight, r.scores.LastNightSkipped, r.lastNightKnown = nil, 0, false
	}
	r.scores.Today, r.scores.TodaySkipped, r.scores.TodayKnown = nil, 0, false
	r.day = day
}

// next returns when to refresh after the one that gave s, always after now.
// failures is how many in a row have failed.
func next(s Scores, failures int, now time.Time) time.Time {
	dayChange := games.NextDay(now)
	if failures > 0 {
		return earlier(dayChange, now.Add(retryDelay(failures)))
	}

	due := earlier(dayChange, now.Add(idleInterval))
	started := false
	for _, g := range s.Today {
		if g.Started(now) {
			started = true
		} else if g.State == games.Upcoming && !g.TipoffTBD {
			due = earlier(due, g.Tipoff)
		}
	}
	if started && !allOver(s.Today) || games.ShowLastNight(s.Today, now) && !allOver(s.LastNight) {
		due = earlier(due, now.Add(liveInterval))
	}
	return due
}

// retryDelay is how long to wait after a number of failures in a row: 1, 2, 4,
// 8, then 15 minutes.
func retryDelay(failures int) time.Duration {
	delay := liveInterval
	for range failures - 1 {
		delay *= 2
		if delay >= maxRetry {
			return maxRetry
		}
	}
	return delay
}

func allOver(list []games.Game) bool {
	for _, g := range list {
		if !g.Over() {
			return false
		}
	}
	return true
}

func earlier(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}
