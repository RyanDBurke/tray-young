package main

import "testing"

func TestActionFor(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want action
	}{
		{"opened by the user", nil, openApp},
		{"started by Windows", []string{"--startup"}, runApp},
		{"a build that's being tried", []string{"--run"}, runApp},
		{"from Installed apps", []string{"--uninstall"}, uninstallApp},
		{"something else", []string{"--uninstal"}, openApp},
		{"too much", []string{"--uninstall", "x"}, openApp},
	} {
		if got := actionFor(tt.args); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}
