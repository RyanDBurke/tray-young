// Package settings remembers what the user has chosen, in the registry.
package settings

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

// Key is where the app keeps everything it remembers, under HKEY_CURRENT_USER.
const Key = `Software\TrayYoung`

const (
	teamsValue = "Teams"
	sizeValue  = "Size"
)

// key is Key, except in tests, which mustn't change the user's own choices.
var key = Key

// Teams returns the abbreviations of the user's teams. They're whatever the
// registry has, so they may not be real teams.
func Teams() []string {
	k, err := registry.OpenKey(registry.CURRENT_USER, key, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	teams, _, err := k.GetStringValue(teamsValue)
	if err != nil {
		return nil
	}
	return strings.FieldsFunc(teams, func(r rune) bool { return r == ',' || r == ' ' })
}

// SetTeams remembers the user's teams by their abbreviations, as "BOS,OKC".
func SetTeams(abbrs []string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, key, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(teamsValue, strings.Join(abbrs, ","))
}

// Size returns the size of the popup and the menu, in percent, or 0 if the user hasn't
// picked one. It's whatever the registry has, so it may not be one that can be picked.
func Size() int {
	k, err := registry.OpenKey(registry.CURRENT_USER, key, registry.QUERY_VALUE)
	if err != nil {
		return 0
	}
	defer k.Close()
	size, _, err := k.GetIntegerValue(sizeValue)
	if err != nil {
		return 0
	}
	return int(size)
}

// SetSize remembers the size of the popup and the menu, in percent.
func SetSize(percent int) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, key, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetDWordValue(sizeValue, uint32(percent))
}

// Remove deletes everything the app remembers, including what other packages keep in
// Key. It's for uninstalling.
func Remove() error {
	if err := registry.DeleteKey(registry.CURRENT_USER, key); err != nil && err != registry.ErrNotExist {
		return err
	}
	return nil
}
