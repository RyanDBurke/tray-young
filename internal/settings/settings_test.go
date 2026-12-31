package settings

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"golang.org/x/sys/windows/registry"
)

// testKey makes a key for one test to use in place of the user's.
func testKey(t *testing.T) registry.Key {
	t.Helper()
	key = fmt.Sprintf(`Software\TrayYoungTest%d`, os.Getpid())
	k, _, err := registry.CreateKey(registry.CURRENT_USER, key, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		k.Close()
		if err := registry.DeleteKey(registry.CURRENT_USER, key); err != nil {
			t.Errorf("deleting the test's key: %v", err)
		}
		key = Key
	})
	return k
}

func TestTeams(t *testing.T) {
	testKey(t)
	if got := Teams(); len(got) != 0 {
		t.Errorf("before anything is saved: got %q", got)
	}
	for _, want := range [][]string{{"LAL"}, {"BOS", "GSW", "OKC"}, nil} {
		if err := SetTeams(want); err != nil {
			t.Fatal(err)
		}
		if got := Teams(); !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestTeamsWrittenByHand(t *testing.T) {
	k := testKey(t)
	if err := k.SetStringValue(teamsValue, " BOS, OKC,,"); err != nil {
		t.Fatal(err)
	}
	if got := Teams(); !slices.Equal(got, []string{"BOS", "OKC"}) {
		t.Errorf("with spaces and empty ones: got %q", got)
	}
	if err := k.SetDWordValue(teamsValue, 7); err != nil {
		t.Fatal(err)
	}
	if got := Teams(); len(got) != 0 {
		t.Errorf("a number instead of text: got %q", got)
	}
}

func TestSize(t *testing.T) {
	k := testKey(t)
	if got := Size(); got != 0 {
		t.Errorf("before anything is saved: got %d", got)
	}
	for _, want := range []int{125, 80} {
		if err := SetSize(want); err != nil {
			t.Fatal(err)
		}
		if got := Size(); got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	}
	if err := k.SetStringValue(sizeValue, "big"); err != nil {
		t.Fatal(err)
	}
	if got := Size(); got != 0 {
		t.Errorf("text instead of a number: got %d", got)
	}
}

func TestRemove(t *testing.T) {
	testKey(t)
	if err := SetTeams([]string{"LAL"}); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the second time, there's nothing left
		if err := Remove(); err != nil {
			t.Fatal(err)
		}
		if got := Teams(); len(got) != 0 {
			t.Errorf("the teams are still there: %q", got)
		}
	}
	if err := SetSize(100); err != nil { // so that testKey has a key to delete
		t.Fatal(err)
	}
}
