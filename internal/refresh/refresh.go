// Package refresh keeps the scores up to date. It decides when to fetch each
// day next, and keeps the last good scores when a fetch fails.
package refresh

import (
	"context"
	"time"

	"github.com/RyanDBurke/tray-young/internal/games"
)

const (
	liveInterval     = time.Minute // while games are on
	idleInterval     = time.Hour   // otherwise, to notice schedule changes
	tomorrowInterval = 6 * time.Hour
	maxRetry         = 15 * time.Minute
)

// Source is where the games come from.
type Source interface {
	// Games returns the games on a date. skipped is how many were left out
	// because they couldn't be read.
	Games(ctx context.Context, day time.Time) (list []games.Game, skipped int, err error)
}

// Day is what's known about one day's games. Its zero value is a day that's
// still loading.
type Day struct {
	// Games is empty both on a day with no games and when they couldn't be
	// fetched yet. Known tells the two apart.
	Games []games.Game
	Known bool

	Skipped int // how many games are missing because they couldn't be read

	// Updated is when the last request that worked began, or zero if none has.
	// Err is why the latest one failed, or nil if it worked. If it's set, the
	// games are as old as Updated says.
	Updated time.Time
	Err     error
}

// Loading reports whether the day's games aren't known only because the first
// request for them hasn't ended yet.
func (d Day) Loading() bool {
	return !d.Known && d.Err == nil
}

// Scores is everything known at some moment.
type Scores struct {
	Yesterday, Today, Tomorrow Day
}

// tracked is a day along with when to fetch it.
type tracked struct {
	Day
	date     time.Time // from games.Day
	due      time.Time // when to fetch it next
	failures int       // in a row
}

// done reports whether there's nothing more to learn about a day that's past.
// If its games were last fetched before the day began, such as when the
// computer was off since, there is.
func (d *tracked) done() bool {
	return d.Known && allOver(d.Games) && !games.Day(d.Updated).Before(d.date)
}

// Refresher fetches the scores and keeps the latest. Make one with New.
type Refresher struct {
	source                     Source
	yesterday, today, tomorrow tracked
}

// New returns a Refresher that gets its games from source.
func New(source Source) *Refresher {
	return &Refresher{source: source}
}

// Run refreshes the scores right away and then whenever they're due, until ctx
// is canceled. It calls publish at the start, when the day changes, and after
// every request, including one that failed.
//
// It blocks, so give it its own goroutine. publish runs on that goroutine too,
// and mustn't change the lists it's given.
func (r *Refresher) Run(ctx context.Context, publish func(Scores)) {
	for {
		now := time.Now()
		if r.changeDay(now) {
			publish(r.scores()) // the requests can take a while
		}
		// One request at a time, checking today's first again after each.
		if d := r.firstDue(now); d != nil {
			r.fetch(ctx, d, now)
			if ctx.Err() != nil {
				return
			}
			publish(r.scores())
			continue
		}

		due := r.nextDue()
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

func (r *Refresher) scores() Scores {
	return Scores{Yesterday: r.yesterday.Day, Today: r.today.Day, Tomorrow: r.tomorrow.Day}
}

// days is every day, in the order to fetch them.
func (r *Refresher) days() [3]*tracked {
	return [...]*tracked{&r.today, &r.yesterday, &r.tomorrow}
}

// changeDay moves on to the date that's today's at now, and reports whether it
// wasn't there already. What's known about a date moves along with it, so
// tomorrow's games become today's, and are shown until they're fetched again.
func (r *Refresher) changeDay(now time.Time) bool {
	date := games.Day(now)
	if date.Equal(r.today.date) {
		return false
	}
	old := r.days()
	before := [...]tracked{*old[0], *old[1], *old[2]}
	on := func(date time.Time) tracked {
		d := tracked{date: date, due: now}
		for _, b := range before {
			if b.date.Equal(date) {
				d.Day = b.Day
				d.Err = nil // so that a day that never loaded is loading again
			}
		}
		return d
	}
	r.yesterday, r.today, r.tomorrow = on(date.AddDate(0, 0, -1)), on(date), on(date.AddDate(0, 0, 1))
	if r.yesterday.done() {
		r.yesterday.due = games.NextDay(now)
	}
	return true
}

// firstDue returns the first day to fetch at now, or nil if none is due.
func (r *Refresher) firstDue(now time.Time) *tracked {
	for _, d := range r.days() {
		if !now.Before(d.due) {
			return d
		}
	}
	return nil
}

// nextDue returns when the next request is due.
func (r *Refresher) nextDue() time.Time {
	return earlier(r.today.due, earlier(r.yesterday.due, r.tomorrow.due))
}

// checkWoke forgets earlier failures if the request due at due is only starting
// now because the computer was asleep. Whatever was wrong before may not be
// now, and the first try often fails because Wi-Fi isn't back yet.
func (r *Refresher) checkWoke(due, now time.Time) {
	if now.Sub(due) <= liveInterval {
		return
	}
	for _, d := range r.days() {
		if d.failures > 0 {
			d.failures, d.due = 0, now
		}
	}
}

// fetch fetches a day's games, and works out when to do it next. If it fails,
// the games from before stay. Each day has its own failures, so one that can't
// be fetched doesn't hold up the others.
func (r *Refresher) fetch(ctx context.Context, d *tracked, now time.Time) {
	list, skipped, err := r.source.Games(ctx, d.date)
	d.Err = err
	if err != nil {
		d.failures++
		d.due = now.Add(retryDelay(d.failures))
	} else {
		d.failures = 0
		d.Games, d.Skipped, d.Known, d.Updated = list, skipped, true, now
		d.due = r.next(d, now)
	}
	d.due = earlier(d.due, games.NextDay(now))
}

// next returns when to fetch a day again after a request at now that worked,
// always after now. It may be after the day changes.
func (r *Refresher) next(d *tracked, now time.Time) time.Time {
	switch d {
	case &r.today:
		return nextToday(d.Games, now)
	case &r.tomorrow:
		return now.Add(tomorrowInterval)
	}
	switch {
	case d.done():
		return games.NextDay(now)
	case games.AnyStarted(r.today.Games, now):
		// A game that the feed still hasn't finished by now may never be.
		return now.Add(idleInterval)
	}
	return now.Add(liveInterval)
}

// nextToday returns when to fetch today's games again, given the ones at now.
func nextToday(list []games.Game, now time.Time) time.Time {
	if games.AnyStarted(list, now) && !allOver(list) {
		// If a tip-off comes sooner, it's then.
		return earlier(now.Add(liveInterval), nextTipoff(list, now))
	}
	return earlier(now.Add(idleInterval), nextTipoff(list, now))
}

// nextTipoff returns the first tip-off after now, or a day later if there's
// none.
func nextTipoff(list []games.Game, now time.Time) time.Time {
	first := now.AddDate(0, 0, 1)
	for _, g := range list {
		if g.State == games.Upcoming && !g.TipoffTBD && g.Tipoff.After(now) {
			first = earlier(first, g.Tipoff)
		}
	}
	return first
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
