package games

import "testing"

func TestTipoffText(t *testing.T) {
	evening := Game{Tipoff: utc("2026-12-29T00:30:00Z")}
	tests := []struct {
		name   string
		game   Game
		zone   string
		hour24 bool
		want   string
	}{
		{"12-hour", evening, "America/New_York", false, "7:30 PM"},
		{"24-hour", evening, "America/New_York", true, "19:30"},
		{"another US zone", evening, "America/Los_Angeles", false, "4:30 PM"},
		{"after midnight abroad, 12-hour", evening, "Europe/London", false, "12:30 AM"},
		{"after midnight abroad, 24-hour", evening, "Europe/London", true, "00:30"},
		{"not a whole hour from UTC", evening, "Asia/Kolkata", true, "06:00"},
		// The US changes its clocks three weeks before the UK, so London is
		// four hours ahead of New York here, not five.
		{"US on summer time, UK not yet", Game{Tipoff: utc("2026-03-15T19:30:00Z")}, "Europe/London", true, "19:30"},
		{"TBD", Game{Tipoff: evening.Tipoff, TipoffTBD: true}, "America/New_York", false, "TBD"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.game.TipoffText(mustLoadLocation(tt.zone), tt.hour24); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOver(t *testing.T) {
	want := map[State]bool{Upcoming: false, Live: false, Final: true, Postponed: true, Canceled: true}
	for state, want := range want {
		if got := (Game{State: state}).Over(); got != want {
			t.Errorf("state %d: got %v, want %v", state, got, want)
		}
	}
}
