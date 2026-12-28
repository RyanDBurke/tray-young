package refresh

import (
	"context"
	"errors"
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

func TestNext(t *testing.T) {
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
		name             string
		today, lastNight list
		failures         int
		now, want        string // Eastern
	}{
		{"no games", nil, nil, 0, "12:00:00", "13:00:00"},
		{"long before the first tip-off", list{upcoming7, upcoming10}, nil, 0, "12:00:00", "13:00:00"},
		{"under an hour before it", list{upcoming10, upcoming7}, nil, 0, "18:20:00", "19:00:00"},
		{"seconds before it", list{upcoming7}, nil, 0, "18:59:50", "19:00:00"},
		{"tip-off time, not marked live yet", list{upcoming7}, nil, 0, "19:00:00", "19:01:00"},
		{"live", list{live, upcoming10}, nil, 0, "20:00:00", "20:01:00"},
		{"seconds before a later tip-off", list{live, upcoming10}, nil, 0, "21:59:30", "22:00:00"},
		{"between games", list{final, upcoming10}, nil, 0, "21:40:00", "21:41:00"},
		{"all final", list{final, final}, nil, 0, "22:00:00", "23:00:00"},
		{"the rest were called off", list{final, postponed, canceled}, nil, 0, "22:00:00", "23:00:00"},
		{"only a postponed game", list{postponed}, nil, 0, "20:00:00", "21:00:00"},
		{"no time set yet", list{tbd}, nil, 0, "12:00:00", "13:00:00"},

		{"last night is over", list{upcoming7}, list{final}, 0, "09:00:00", "10:00:00"},
		{"last night isn't over", list{upcoming7}, list{final, live}, 0, "09:00:00", "09:01:00"},
		{"last night isn't over, no games today", nil, list{live}, 0, "09:00:00", "09:01:00"},
		{"last night is no longer shown", list{final}, list{live}, 0, "22:00:00", "23:00:00"},

		{"just before the day changes", list{final}, nil, 0, "02:30:00", "03:00:00"},
		{"live as the day changes", list{live}, nil, 0, "02:59:30", "03:00:00"},
		{"just after the day changes", nil, nil, 0, "03:00:00", "04:00:00"},

		{"1st failure", list{live}, nil, 1, "20:00:00", "20:01:00"},
		{"2nd failure", list{live}, nil, 2, "20:00:00", "20:02:00"},
		{"3rd failure", list{live}, nil, 3, "20:00:00", "20:04:00"},
		{"4th failure", list{live}, nil, 4, "20:00:00", "20:08:00"},
		{"5th failure", list{live}, nil, 5, "20:00:00", "20:15:00"},
		{"1000th failure", nil, nil, 1000, "20:00:00", "20:15:00"},
		{"failing as the day changes", nil, nil, 5, "02:50:00", "03:00:00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := at(day + tt.now + "-05:00")
			got := next(Scores{Today: tt.today, LastNight: tt.lastNight}, tt.failures, now)
			if want := at(day + tt.want + "-05:00"); !got.Equal(want) {
				t.Errorf("got %v, want %v", got.In(want.Location()).Format(time.TimeOnly), tt.want)
			}
		})
	}
}

// fake is a Source with whatever games and failure a test gives it.
type fake struct {
	days  map[string][]games.Game // by date, such as "2026-12-28"
	err   error
	asked []string // the dates requested since the last check

	skipped map[string]int // games that couldn't be read, by date
}

func (f *fake) Games(_ context.Context, day time.Time) ([]games.Game, int, error) {
	date := day.Format(time.DateOnly)
	f.asked = append(f.asked, date)
	if f.err != nil {
		return nil, 0, f.err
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
	sun, mon, tue = "2026-12-27", "2026-12-28", "2026-12-29"
	sunTip        = "2026-12-27T19:00:00-05:00"
	monTip        = "2026-12-28T19:00:00-05:00"
)

// The computer sleeps from the middle of a game until the next morning.
func TestRefreshAfterSleepingThroughAGame(t *testing.T) {
	f := &fake{days: map[string][]games.Game{
		sun: in(games.Live, sunTip),
		mon: in(games.Upcoming, monTip),
	}}
	r := New(f)
	r.refresh(t.Context(), at("2026-12-27T20:00:00-05:00"))
	f.check(t, sun) // last night's aren't shown during games, so not fetched

	f.days[sun] = in(games.Final, sunTip)
	r.refresh(t.Context(), at("2026-12-28T08:00:00-05:00"))
	f.check(t, mon, sun)
	if s := r.scores; len(s.LastNight) != 1 || s.LastNight[0].State != games.Final || s.Today[0].State != games.Upcoming {
		t.Errorf("got %+v", s)
	}

	// Once they're all over, there's no need to ask again.
	r.refresh(t.Context(), at("2026-12-28T09:00:00-05:00"))
	f.check(t, mon)
}

func TestRefreshAtStartup(t *testing.T) {
	f := &fake{days: map[string][]games.Game{sun: in(games.Final, sunTip)}}
	r := New(f)
	now := at("2026-12-28T09:00:00-05:00")
	r.refresh(t.Context(), now)
	f.check(t, mon, sun)
	if s := r.scores; !s.TodayKnown || len(s.Today) != 0 || len(s.LastNight) != 1 || s.Err != nil || !s.Updated.Equal(now) {
		t.Errorf("got %+v", s)
	}
}

func TestRefreshAfterDaysAway(t *testing.T) {
	f := &fake{days: map[string][]games.Game{sun: in(games.Final, sunTip)}}
	r := New(f)
	r.refresh(t.Context(), at("2026-12-27T22:00:00-05:00"))
	f.check(t, sun)
	r.refresh(t.Context(), at("2026-12-29T09:00:00-05:00"))
	f.check(t, tue, mon)
	if len(r.scores.LastNight) != 0 {
		t.Errorf("Sunday's games count as last night's on Tuesday: %+v", r.scores)
	}
}

// The counts of games that couldn't be read belong to a day, as the games do.
func TestRefreshSkipped(t *testing.T) {
	f := &fake{
		days:    map[string][]games.Game{sun: in(games.Final, sunTip), mon: in(games.Upcoming, monTip)},
		skipped: map[string]int{sun: 2, mon: 1},
	}
	r := New(f)
	check := func(when string, today, lastNight int) {
		t.Helper()
		r.refresh(t.Context(), at(when))
		if s := r.scores; s.TodaySkipped != today || s.LastNightSkipped != lastNight {
			t.Errorf("%s: %d skipped today and %d last night, want %d and %d", when, s.TodaySkipped, s.LastNightSkipped, today, lastNight)
		}
	}
	check("2026-12-27T22:00:00-05:00", 2, 0)
	check("2026-12-28T09:00:00-05:00", 1, 2) // carried over
	check("2026-12-30T09:00:00-05:00", 0, 0)

	r = New(f)
	check("2026-12-28T09:00:00-05:00", 1, 2) // fetched
}

func TestRefreshFailure(t *testing.T) {
	f := &fake{days: map[string][]games.Game{sun: in(games.Live, sunTip)}}
	r := New(f)
	worked := at("2026-12-27T20:00:00-05:00")
	r.refresh(t.Context(), worked)

	f.err = errors.New("offline")
	r.refresh(t.Context(), worked.Add(time.Minute))
	r.refresh(t.Context(), worked.Add(3*time.Minute))
	if s := r.scores; s.Err == nil || !s.Updated.Equal(worked) || len(s.Today) != 1 || !s.TodayKnown || r.failures != 2 {
		t.Errorf("during the game: got %+v after %d failures", s, r.failures)
	}

	// Still failing the next morning: today's games aren't known, which
	// mustn't look like a day with none.
	r.refresh(t.Context(), at("2026-12-28T08:00:00-05:00"))
	if s := r.scores; s.TodayKnown || len(s.Today) != 0 || len(s.LastNight) != 1 || !s.Updated.Equal(worked) {
		t.Errorf("the next morning: got %+v", s)
	}

	f.err = nil
	r.refresh(t.Context(), at("2026-12-28T08:15:00-05:00"))
	if s := r.scores; s.Err != nil || !s.TodayKnown || r.failures != 0 {
		t.Errorf("working again: got %+v after %d failures", s, r.failures)
	}
}

func TestCheckWoke(t *testing.T) {
	due := at("2026-12-28T08:00:00-05:00")
	r := &Refresher{failures: 5}
	if r.checkWoke(due, due.Add(time.Second)); r.failures != 5 {
		t.Error("forgot the failures without a sleep")
	}
	if r.checkWoke(due, due.Add(time.Hour)); r.failures != 0 {
		t.Error("kept the failures after a sleep")
	}
}

// Inside synctest.Test, time is fake and jumps ahead whenever everything is
// waiting. It starts at midnight UTC on January 1, 2000, which is 7 PM Eastern.
func TestRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const today = "1999-12-31"
		start := time.Now()
		f := &fake{days: map[string][]games.Game{today: {{State: games.Upcoming, Tipoff: start.Add(30 * time.Minute)}}}}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		var got []time.Duration // when each refresh came
		go New(f).Run(ctx, func(s Scores) {
			got = append(got, time.Since(start))
			switch len(got) {
			case 3:
				f.days[today] = []games.Game{{State: games.Final, Tipoff: start}}
			case 4:
				f.err = errors.New("offline")
			}
		})
		time.Sleep(3 * time.Hour)
		cancel()
		synctest.Wait() // fails the test if Run doesn't stop

		want := []time.Duration{
			0,
			30 * time.Minute, // tip-off
			31 * time.Minute,
			32 * time.Minute, // final
			92 * time.Minute, // an hour later, the first failure
			93 * time.Minute,
			95 * time.Minute,
			99 * time.Minute,
			107 * time.Minute,
			122 * time.Minute,
			137 * time.Minute,
			152 * time.Minute,
			167 * time.Minute,
		}
		if !slices.Equal(got, want) {
			t.Errorf("refreshed at %v\nwant %v", got, want)
		}
	})
}

// Quitting mustn't wait for a slow request, or publish its result.
func TestRunStopsDuringARequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan bool)
		go func() {
			New(slow{}).Run(ctx, func(Scores) { t.Error("published") })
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
