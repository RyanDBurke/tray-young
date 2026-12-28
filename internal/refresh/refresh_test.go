package refresh

import (
	"cmp"
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/RyanDBurke/tray-young/internal/games"
)

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestNextToday(t *testing.T) {
	const day = "2026-12-28T"
	game := func(s games.State, tipoff string) games.Game {
		return games.Game{State: s, Tipoff: at(day + tipoff + ":00-05:00")}
	}
	tbd := game(games.Upcoming, "00:00")
	tbd.TipoffTBD = true
	upcoming7, upcoming10 := game(games.Upcoming, "19:00"), game(games.Upcoming, "22:00")
	live, final := game(games.Live, "19:00"), game(games.Final, "19:00")
	postponed, canceled := game(games.Postponed, "19:00"), game(games.Canceled, "19:00")
	type list = []games.Game

	tests := []struct {
		name      string
		today     list
		now, want string // Eastern
	}{
		{"no games", nil, "12:00:00", "13:00:00"},
		{"long before the first tip-off", list{upcoming7, upcoming10}, "12:00:00", "13:00:00"},
		{"under an hour before it", list{upcoming10, upcoming7}, "18:20:00", "19:00:00"},
		{"seconds before it", list{upcoming7}, "18:59:50", "19:00:00"},
		{"tip-off time, not marked live yet", list{upcoming7}, "19:00:00", "19:01:00"},
		{"live", list{live, upcoming10}, "20:00:00", "20:01:00"},
		{"seconds before a later tip-off", list{live, upcoming10}, "21:59:30", "22:00:00"},
		{"between games", list{final, upcoming10}, "21:40:00", "21:41:00"},
		{"all final", list{final, final}, "22:00:00", "23:00:00"},
		{"the rest were called off", list{final, postponed, canceled}, "22:00:00", "23:00:00"},
		{"only a postponed game", list{postponed}, "20:00:00", "21:00:00"},
		{"no time set yet", list{tbd}, "12:00:00", "13:00:00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := nextToday(tt.today, at(day+tt.now+"-05:00"))
			if want := at(day + tt.want + "-05:00"); !got.Equal(want) {
				t.Errorf("got %v, want %v", got.In(want.Location()).Format(time.TimeOnly), tt.want)
			}
		})
	}
}

// When yesterday is fetched again depends on whether today's games are on.
func TestNextYesterday(t *testing.T) {
	const change = "2026-12-29T03:00:00-05:00"
	upcoming, live, final := in(games.Upcoming, monTip), in(games.Live, monTip), in(games.Final, monTip)
	tests := []struct {
		name             string
		yesterday, today []games.Game
		now, want        string
	}{
		{"over", final, upcoming, "2026-12-28T09:00:00-05:00", change},
		{"no games", nil, upcoming, "2026-12-28T09:00:00-05:00", change},
		{"called off", in(games.Postponed, sunTip), upcoming, "2026-12-28T09:00:00-05:00", change},
		{"not over", live, upcoming, "2026-12-28T09:00:00-05:00", "2026-12-28T09:01:00-05:00"},
		{"not over, no games today", live, nil, "2026-12-28T09:00:00-05:00", "2026-12-28T09:01:00-05:00"},
		{"not over, today's are on", live, live, "2026-12-28T20:00:00-05:00", "2026-12-28T21:00:00-05:00"},
	}
	for _, tt := range tests {
		r := New(&fake{days: map[string][]games.Game{sun: tt.yesterday, mon: tt.today}})
		step(t, r, tt.now)
		if want := at(tt.want); !r.yesterday.due.Equal(want) {
			t.Errorf("%s: got %v, want %v", tt.name, r.yesterday.due, want)
		}
	}
}

// Nothing waits past 3 AM, whether the last request worked or not.
func TestDueByDayChange(t *testing.T) {
	change := at("2026-12-29T03:00:00-05:00")
	for _, err := range []error{nil, errors.New("offline")} {
		r := New(&fake{err: err, days: map[string][]games.Game{mon: in(games.Live, monTip)}})
		step(t, r, "2026-12-29T02:59:30-05:00")
		for _, d := range r.days() {
			if !d.due.Equal(change) {
				t.Errorf("error %v: %s is due at %v", err, d.date.Format(time.DateOnly), d.due)
			}
		}
	}
}

func TestRetryDelay(t *testing.T) {
	for failures, minutes := range map[int]time.Duration{1: 1, 2: 2, 3: 4, 4: 8, 5: 15, 1000: 15} {
		if got := retryDelay(failures); got != minutes*time.Minute {
			t.Errorf("after %d failures: got %v, want %d minutes", failures, got, minutes)
		}
	}
}

// fake is a Source with whatever games and failures a test gives it.
type fake struct {
	days  map[string][]games.Game // by date, such as "2026-12-28"
	err   error                   // for every date
	errs  map[string]error        // by date
	asked []string                // the dates requested since the last check
	onAsk func(date string)       // if set, called at each request

	skipped map[string]int // games that couldn't be read, by date
}

func (f *fake) Games(_ context.Context, day time.Time) ([]games.Game, int, error) {
	date := day.Format(time.DateOnly)
	f.asked = append(f.asked, date)
	if f.onAsk != nil {
		f.onAsk(date)
	}
	if err := cmp.Or(f.err, f.errs[date]); err != nil {
		return nil, 0, err
	}
	return f.days[date], f.skipped[date], nil
}

// check fails the test unless exactly these dates were requested.
func (f *fake) check(t *testing.T, dates ...string) {
	t.Helper()
	if !slices.Equal(f.asked, dates) {
		t.Errorf("requested %v, want %v", f.asked, dates)
	}
	f.asked = nil
}

func in(s games.State, tipoff string) []games.Game {
	return []games.Game{{State: s, Tipoff: at(tipoff)}}
}

const (
	sat, sun, mon, tue = "2026-12-26", "2026-12-27", "2026-12-28", "2026-12-29"
	sunTip             = "2026-12-27T19:00:00-05:00"
	monTip             = "2026-12-28T19:00:00-05:00"
	tueTip             = "2026-12-29T19:00:00-05:00"
)

// step does everything that's due at when, the way Run does.
func step(t *testing.T, r *Refresher, when string) {
	t.Helper()
	now := at(when)
	r.changeDay(now)
	for range 10 {
		d := r.firstDue(now)
		if d == nil {
			return
		}
		r.fetch(t.Context(), d, now)
	}
	t.Fatalf("at %s, a day is still due after it was fetched", when)
}

// The computer sleeps from the middle of a game until the next morning.
func TestSleepThroughAGame(t *testing.T) {
	f := &fake{days: map[string][]games.Game{
		sun: in(games.Live, sunTip),
		mon: in(games.Upcoming, monTip),
	}}
	r := New(f)
	step(t, r, "2026-12-27T20:00:00-05:00")
	f.check(t, sun, sat, mon)

	f.days[sun] = in(games.Final, sunTip)
	step(t, r, "2026-12-28T08:00:00-05:00")
	f.check(t, mon, sun, tue)
	if s := r.scores(); len(s.Yesterday.Games) != 1 || s.Yesterday.Games[0].State != games.Final || s.Today.Games[0].State != games.Upcoming {
		t.Errorf("got %+v", s)
	}

	// Once they're all over, there's no need to ask again.
	step(t, r, "2026-12-28T09:00:00-05:00")
	f.check(t, mon)
}

// It sleeps past the next day's first tip-off too.
func TestSleepPastTheNextTipoff(t *testing.T) {
	f := &fake{days: map[string][]games.Game{sun: in(games.Live, sunTip)}}
	r := New(f)
	step(t, r, "2026-12-27T20:00:00-05:00")
	f.check(t, sun, sat, mon)

	f.days[sun], f.days[mon] = in(games.Final, sunTip), in(games.Live, monTip)
	step(t, r, "2026-12-28T20:00:00-05:00")
	f.check(t, mon, sun, tue)
	if y := r.scores().Yesterday; len(y.Games) != 1 || y.Games[0].State != games.Final {
		t.Errorf("yesterday: got %+v", y)
	}
}

func TestStartDuringGames(t *testing.T) {
	f := &fake{days: map[string][]games.Game{sun: in(games.Final, sunTip), mon: in(games.Live, monTip), tue: in(games.Upcoming, tueTip)}}
	r := New(f)
	now := "2026-12-28T20:00:00-05:00"
	step(t, r, now)
	f.check(t, mon, sun, tue)
	for name, d := range map[string]Day{"yesterday": r.scores().Yesterday, "today": r.scores().Today, "tomorrow": r.scores().Tomorrow} {
		if !d.Known || len(d.Games) != 1 || d.Err != nil || !d.Updated.Equal(at(now)) {
			t.Errorf("%s: got %+v", name, d)
		}
	}
}

// At 3 AM each list moves along a day. Tomorrow's is shown as today's until the
// new one arrives.
func TestDayChange(t *testing.T) {
	f := &fake{
		days:    map[string][]games.Game{sun: in(games.Final, sunTip), mon: in(games.Upcoming, monTip)},
		skipped: map[string]int{sun: 2, mon: 1},
	}
	r := New(f)
	step(t, r, "2026-12-27T23:00:00-05:00")
	f.check(t, sun, sat, mon)

	before := r.scores()
	if r.changeDay(at("2026-12-28T02:59:59-05:00")) {
		t.Error("the day changed before 3 AM")
	}
	if !r.changeDay(at("2026-12-28T03:00:00-05:00")) {
		t.Error("the day didn't change at 3 AM")
	}
	s := r.scores()
	if !reflect.DeepEqual(s.Yesterday, before.Today) || !reflect.DeepEqual(s.Today, before.Tomorrow) || !s.Tomorrow.Loading() {
		t.Errorf("got %+v", s)
	}
	if s.Yesterday.Skipped != 2 || s.Today.Skipped != 1 {
		t.Errorf("%d and %d skipped, want 2 and 1", s.Yesterday.Skipped, s.Today.Skipped)
	}
	step(t, r, "2026-12-28T03:00:00-05:00")
	f.check(t, mon, tue) // Sunday's are over
}

func TestDaysAway(t *testing.T) {
	f := &fake{days: map[string][]games.Game{sun: in(games.Final, sunTip)}}
	r := New(f)
	step(t, r, "2026-12-27T22:00:00-05:00")
	f.check(t, sun, sat, mon)

	// On Sunday, Monday had no games. That was before Monday began, so it's
	// worth asking again.
	step(t, r, "2026-12-29T09:00:00-05:00")
	f.check(t, tue, mon, "2026-12-30")
	if s := r.scores(); len(s.Yesterday.Games) != 0 || len(s.Today.Games) != 0 {
		t.Errorf("Sunday's games are still there on Tuesday: %+v", s)
	}

	r.changeDay(at("2027-01-05T09:00:00-05:00"))
	if s := r.scores(); !s.Yesterday.Loading() || !s.Today.Loading() || !s.Tomorrow.Loading() {
		t.Errorf("a week later: got %+v", s)
	}
}

func TestFailure(t *testing.T) {
	f := &fake{days: map[string][]games.Game{sun: in(games.Live, sunTip)}}
	r := New(f)
	worked := at("2026-12-27T20:00:00-05:00")
	step(t, r, "2026-12-27T20:00:00-05:00")

	f.err = errors.New("offline")
	step(t, r, "2026-12-27T20:01:00-05:00")
	step(t, r, "2026-12-27T20:03:00-05:00")
	if d := r.scores().Today; d.Err == nil || !d.Updated.Equal(worked) || len(d.Games) != 1 || !d.Known || r.today.failures != 2 {
		t.Errorf("during the game: got %+v after %d failures", d, r.today.failures)
	}

	// Still failing the next morning. Tuesday's games were never known, which
	// mustn't look like a day with none.
	step(t, r, "2026-12-28T08:00:00-05:00")
	s := r.scores()
	if d := s.Tomorrow; d.Known || d.Loading() || d.Err == nil {
		t.Errorf("tomorrow: got %+v", d)
	}
	if d := s.Yesterday; len(d.Games) != 1 || !d.Updated.Equal(worked) || d.Err == nil {
		t.Errorf("yesterday: got %+v", d)
	}

	f.err = nil
	step(t, r, "2026-12-28T08:15:00-05:00")
	if d := r.scores().Tomorrow; d.Err != nil || !d.Known || r.tomorrow.failures != 0 {
		t.Errorf("working again: got %+v after %d failures", d, r.tomorrow.failures)
	}
}

// One day failing doesn't slow the others down.
func TestOneDayFails(t *testing.T) {
	f := &fake{
		days: map[string][]games.Game{mon: in(games.Live, monTip)},
		errs: map[string]error{sun: errors.New("offline")},
	}
	r := New(f)
	now := at("2026-12-28T20:00:00-05:00")
	for minute := range 20 {
		step(t, r, now.Format(time.RFC3339))
		if want := now.Add(time.Minute); !r.today.due.Equal(want) {
			t.Fatalf("after %d minutes, today is next due at %v, want %v", minute, r.today.due, want)
		}
		now = r.today.due
	}
	if s := r.scores(); s.Today.Err != nil || s.Tomorrow.Err != nil || s.Yesterday.Err == nil || r.yesterday.failures != 5 {
		t.Errorf("got %+v after %d failures", s, r.yesterday.failures)
	}
}

func TestCheckWoke(t *testing.T) {
	due := at("2026-12-28T08:00:00-05:00")
	later := due.Add(5 * time.Hour)
	r := New(&fake{})
	r.today = tracked{failures: 5, due: due.Add(10 * time.Minute)}
	r.tomorrow = tracked{due: later}
	if r.checkWoke(due, due.Add(time.Second)); r.today.failures != 5 {
		t.Error("forgot the failures without a sleep")
	}
	now := due.Add(2 * time.Minute)
	if r.checkWoke(due, now); r.today.failures != 0 || !r.today.due.Equal(now) {
		t.Errorf("after a sleep: %d failures, due at %v", r.today.failures, r.today.due)
	}
	if !r.tomorrow.due.Equal(later) {
		t.Error("a day that hadn't failed is due early")
	}
}

// Inside synctest.Test, time is fake and jumps ahead whenever everything is
// waiting. It starts at midnight UTC on January 1, 2000, which is 7 PM Eastern.
func TestRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const yesterday, today, tomorrow = "1999-12-30", "1999-12-31", "2000-01-01"
		start := time.Now()
		f := &fake{days: map[string][]games.Game{today: {{State: games.Upcoming, Tipoff: start.Add(30 * time.Minute)}}}}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		type request struct {
			after time.Duration
			date  string
		}
		var got []request
		f.onAsk = func(date string) {
			got = append(got, request{time.Since(start), date})
			switch time.Since(start) {
			case 32 * time.Minute:
				f.days[today] = []games.Game{{State: games.Final, Tipoff: start}}
			case 92 * time.Minute:
				f.err = errors.New("offline")
			case 122 * time.Minute:
				f.err = nil
			}
		}
		var published []Scores
		go New(f).Run(ctx, func(s Scores) { published = append(published, s) })
		time.Sleep(510 * time.Minute) // until 3:30 AM
		cancel()
		synctest.Wait() // fails the test if Run doesn't stop

		want := []request{
			{0, today}, {0, yesterday}, {0, tomorrow},
			{30 * time.Minute, today}, // tip-off
			{31 * time.Minute, today},
			{32 * time.Minute, today}, // final
			{92 * time.Minute, today}, // an hour later, the first failure
			{93 * time.Minute, today},
			{95 * time.Minute, today},
			{99 * time.Minute, today},
			{107 * time.Minute, today},
			{122 * time.Minute, today}, // working again
			{182 * time.Minute, today},
			{242 * time.Minute, today},
			{302 * time.Minute, today},
			{360 * time.Minute, tomorrow}, // 6 hours after the first
			{362 * time.Minute, today},
			{422 * time.Minute, today},
			{480 * time.Minute, tomorrow}, // 3 AM: it's today now
			{480 * time.Minute, "2000-01-02"},
		}
		if !slices.Equal(got, want) {
			t.Errorf("requests:\n got %v\nwant %v", got, want)
		}

		// It publishes at the start and as the day changes, then after each
		// request.
		if len(published) != len(want)+2 {
			t.Fatalf("published %d times for %d requests", len(published), len(want))
		}
		if s := published[0]; !s.Today.Loading() || !s.Yesterday.Loading() || !s.Tomorrow.Loading() {
			t.Errorf("first: got %+v", s)
		}
		if s := published[1]; !s.Today.Known || !s.Yesterday.Loading() || !s.Tomorrow.Loading() {
			t.Errorf("after the first request: got %+v", s)
		}
	})
}

// Quitting mustn't wait for a slow request, or publish its result.
func TestRunStopsDuringARequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan bool)
		go func() {
			New(slow{}).Run(ctx, func(s Scores) {
				if !s.Today.Loading() {
					t.Error("published the result")
				}
			})
			close(done)
		}()
		time.Sleep(time.Second)
		cancel()
		<-done
	})
}

// slow is a Source that never answers.
type slow struct{}

func (slow) Games(ctx context.Context, _ time.Time) ([]games.Game, int, error) {
	<-ctx.Done()
	return nil, 0, ctx.Err()
}
