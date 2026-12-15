package core

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"cherry-desktop/internal/store"
)

// The cases in testdata/schedule.json were answered by the website's own schedule code (shared/engine.js,
// days.js, activity.js), run by testdata/gen-schedule.mjs on the same histories. The Go port has to agree on every
// day: its number, its planned type, its type, its plan, and which types a change to the runs moves.

type goldRun struct{ Date, Block string }

type goldCase struct {
	Bench    string
	Plans    string
	Today    string
	Settings struct {
		Plan  map[string]string
		Kinds map[string]string
	}
	Runs   []goldRun
	Probes []struct {
		Date, Base, Kind, Plan string
		N                      int
	}
	Keep struct {
		After  []goldRun
		Expect map[string]string
	}
}

func samplePath(name string) string { return filepath.Join("..", "..", "testdata", "samples", name) }

func readJSON(t *testing.T, path string, into any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// sampleCore is a Core holding the sample benchmarks, with one benchmark's set plans loaded.
func sampleCore(t *testing.T, plans string) *Core {
	t.Helper()
	st, err := store.Load(filepath.Join(t.TempDir(), "cache.json"))
	if err != nil {
		t.Fatal(err)
	}
	var all struct {
		Benches map[string]store.Bench `json:"benches"`
	}
	readJSON(t, samplePath("benchmarks.json"), &all)
	st.Benchmarks = all.Benches
	return &Core{data: st}
}

func runsOf(bench string, list []goldRun) []store.Run {
	out := make([]store.Run, 0, len(list))
	for i, r := range list {
		out = append(out, store.Run{ID: int64(i + 1), Bench: bench, Date: r.Date, Block: r.Block})
	}
	return out
}

func TestScheduleMatchesTheSite(t *testing.T) {
	var cases []goldCase
	readJSON(t, filepath.Join("..", "..", "testdata", "schedule.json"), &cases)
	if len(cases) < 100 {
		t.Fatal("too few cases")
	}
	days, moved, sets := 0, 0, 0
	for i, c := range cases {
		core := sampleCore(t, c.Plans)
		if c.Plans != "" {
			var raw json.RawMessage
			readJSON(t, samplePath(c.Plans), &raw)
			core.data.PutPlans(c.Bench, raw)
		}
		settings := map[string]json.RawMessage{}
		if c.Settings.Plan != nil {
			settings["plan"], _ = json.Marshal(c.Settings.Plan)
		}
		settings["kinds"], _ = json.Marshal(c.Settings.Kinds)
		core.data.Plans = map[string]store.Plan{c.Bench: {Settings: settings}}
		runs := runsOf(c.Bench, c.Runs)

		s := core.sched(c.Bench)
		for _, p := range c.Probes {
			n, base, kind, plan := s.dayFacts(runs, c.Today, p.Date)
			if n != p.N || base != p.Base || kind != p.Kind || plan != p.Plan {
				t.Fatalf("case %d (%s, %s) on %s: Go says session %d %s/%s on %s, the site says %d %s/%s on %s\nplan %v kinds %v",
					i, c.Bench, c.Plans, p.Date, n, base, kind, plan, p.N, p.Base, p.Kind, p.Plan, c.Settings.Plan, c.Settings.Kinds)
			}
			days++
			if plan != cherryPlan {
				sets++
			}
		}
		got, changed := s.keepKinds(runs, runsOf(c.Bench, c.Keep.After), c.Today)
		if changed != (c.Keep.Expect != nil) || changed && !maps.Equal(got, c.Keep.Expect) {
			t.Fatalf("case %d (%s, %s): keepKinds gave %v %v, the site says %v\nplan %v kinds %v today %s", i, c.Bench, c.Plans, got, changed, c.Keep.Expect, c.Settings.Plan, c.Settings.Kinds, c.Today)
		}
		if changed {
			moved++
		}
	}
	t.Logf("%d cases, %d days (%d on a set plan), %d with types moved", len(cases), days, sets, moved)
	if sets < 500 {
		t.Fatalf("only %d days on a set plan: the cases do not test VDIM", sets)
	}
}

// The older Viscose cases, from before there were other benchmarks, must still hold on a bare Viscose benchmark.
func TestKeepKindsMatchesTheSite(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "keepkinds.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Before, After []goldRun
		Kinds         map[string]string
		Today         string
		Expect        map[string]string
		Probe         string
		N             int
		Kind          string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		s := schedule{cycle: store.Bench{}.CycleKinds(), kinds: c.Kinds}
		before, after := runsOf("medium", c.Before), runsOf("medium", c.After)
		if n := sessionNo(sessionDates(before), c.Probe); n != c.N || s.defaultKind(n) != c.Kind {
			t.Fatalf("case %d: session %d %s, site says %d %s", i, n, s.defaultKind(n), c.N, c.Kind)
		}
		got, changed := s.keepKinds(before, after, c.Today)
		if changed != (c.Expect != nil) || changed && !maps.Equal(got, c.Expect) {
			t.Fatalf("case %d: got %v %v, site says %v", i, got, changed, c.Expect)
		}
	}
	if len(cases) < 100 {
		t.Fatal("too few cases")
	}
}
