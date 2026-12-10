package steam

import (
	"encoding/json"
	"os"
	"testing"
)

// The file holds every start command of the Easier, Medium and Hard playlists, checked against evxl.app.
func TestScenarioURLMatchesKnownCommands(t *testing.T) {
	data, err := os.ReadFile("../../design/steam-start-commands.json")
	if err != nil {
		t.Skip("no command list:", err)
	}
	var benches map[string]struct {
		Scenarios []struct{ Name, Command string }
	}
	if err := json.Unmarshal(data, &benches); err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, b := range benches {
		for _, s := range b.Scenarios {
			checked++
			if got := ScenarioURL(s.Name); got != s.Command {
				t.Errorf("%s: got %s, want %s", s.Name, got, s.Command)
			}
		}
	}
	if checked != 117 {
		t.Fatal("checked", checked)
	}
}

func TestScenarioURLEscapes(t *testing.T) {
	want := "steam://run/824270/?action=jump-to-scenario;name=a%2B%20b%2090%25%3Bmode%3Dfreeplay;mode=challenge"
	if got := ScenarioURL("a+ b 90%;mode=freeplay"); got != want {
		t.Fatal(got)
	}
}
