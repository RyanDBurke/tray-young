package tray

import "testing"

func TestMouseLeft(t *testing.T) {
	tests := []struct {
		name string
		on   []bool // whether the mouse is on the icon or the popup, at each tick
		want bool
	}{
		{"on it", []bool{true, true, true, true}, false},
		{"crossing the gap", []bool{true, false, false, true}, false},
		{"crossing it again and again", []bool{false, false, true, false, false, true, false, false}, false},
		{"gone", []bool{true, false, false, false}, true},
	}
	for _, tt := range tests {
		var p popup
		var got bool
		for _, on := range tt.on {
			got = p.mouseLeft(on)
		}
		if got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}
