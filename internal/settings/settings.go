// Package settings remembers what the user has chosen, in the registry.
package settings

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

// Key is where the app keeps everything it remembers, under HKEY_CURRENT_USER.
const Key = `Software\TrayYoung`

const teamsValue = "Teams"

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
