package win

import (
	"testing"
	"time"
)

// Go and Windows should agree on this computer's time zone, whatever it is.
func TestLocalZone(t *testing.T) {
	year := time.Now().Year()
	for _, at := range []time.Time{
		time.Now(),
		time.Date(year, time.January, 15, 0, 30, 0, 0, time.UTC),
		time.Date(year, time.July, 15, 0, 30, 0, 0, time.UTC),
	} {
		zone, err := LocalZone(at)
		if err != nil {
			t.Fatal(err)
		}
		_, got := at.In(zone).Zone()
		_, want := at.Local().Zone()
		if got != want {
			t.Errorf("at %v: got an offset of %d seconds, want %d", at, got, want)
		}
	}
}

func TestUses24Hour(t *testing.T) {
	if _, err := Uses24Hour(); err != nil {
		t.Error(err)
	}
}

func TestIs24Hour(t *testing.T) {
	tests := []struct {
		format string
		want   bool
	}{
		{"h:mm tt", false},
		{"hh:mm tt", false},
		{"HH:mm", true},
		{"H.mm", true},
		{"tt h:mm", false},
		{"HH 'h' mm", true},
		{"h 'H' mm tt", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := is24Hour(tt.format); got != tt.want {
			t.Errorf("%q: got %v, want %v", tt.format, got, tt.want)
		}
	}
}
