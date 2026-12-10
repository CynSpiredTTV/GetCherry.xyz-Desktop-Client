package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScenarioSensStaysOnThisPC(t *testing.T) {
	r := newRig(t, true)
	r.live()
	r.site.mu.Lock()
	before := len(r.site.calls)
	r.site.mu.Unlock()
	if msg := r.core.SetSens("medium/a", "  1.52 Rivals "); msg != "" {
		t.Fatal(msg)
	}
	r.core.SetSens("medium/b", "43cm")
	if msg := r.core.SetSens("medium/c", strings.Repeat("9", 30)); msg == "" {
		t.Fatal("too long")
	}
	if got := r.core.Snapshot().Settings.Sens; got["medium/a"] != "1.52 Rivals" || got["medium/b"] != "43cm" || len(got) != 2 {
		t.Fatal(got)
	}
	data, err := os.ReadFile(filepath.Join(r.data, "config.json"))
	if err != nil || !strings.Contains(string(data), "1.52 Rivals") {
		t.Fatal("not saved", err)
	}
	r.core.SetSens("medium/b", " ")
	if got := r.core.Snapshot().Settings.Sens; len(got) != 1 {
		t.Fatal("empty removes it", got)
	}
	// survives a restart and signing out
	r.core.Stop()
	r.start()
	r.core.Disconnect()
	if got := r.core.Snapshot().Settings.Sens; got["medium/a"] != "1.52 Rivals" {
		t.Fatal(got)
	}
	r.site.mu.Lock()
	defer r.site.mu.Unlock()
	for _, c := range r.site.calls[before:] {
		if strings.Contains(c.body, "Rivals") {
			t.Fatal("a sensitivity was sent", c.path)
		}
	}
}
