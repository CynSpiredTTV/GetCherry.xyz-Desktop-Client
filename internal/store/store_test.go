package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestApplyAndPersist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	raw := func(v string) json.RawMessage { return json.RawMessage(v) }
	err = s.Apply([]Change{
		{Kind: "run", Op: "put", ID: 1, Data: raw(`{"id":1,"bench":"medium","date":"2026-12-09","score":5,"stats":{"accuracy":50}}`)},
		{Kind: "run", Op: "put", ID: 2, Data: raw(`{"id":2,"bench":"medium","date":"2026-12-10","score":7,"played_at":10}`)},
		{Kind: "run", Op: "put", ID: 3, Data: raw(`{"id":3,"bench":"hard","date":"2026-12-10","score":9}`)},
		{Kind: "note", Bench: "medium", Date: "2026-12-10", Op: "put", Data: raw(`{"date":"2026-12-10","text":"hi"}`)},
		{Kind: "plan", Bench: "medium", Op: "put", Data: raw(`{"settings":{"time":{"2026-12-10":60}},"focus":{},"practice":{}}`)},
		{Kind: "profile", Op: "put", Data: raw(`{"bench":"medium"}`)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := s.RunList("medium"); len(got) != 2 || got[0].ID != 2 || got[1].Stats["accuracy"] != 50 {
		t.Fatalf("%+v", got)
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	r, err := Load(path)
	if err != nil || len(r.Runs) != 3 || r.Notes["medium|2026-12-10"] != "hi" || string(r.Plans["medium"].Settings["time"]) != `{"2026-12-10":60}` {
		t.Fatal(err, r.Data)
	}
	r.Apply([]Change{{Kind: "run", Op: "del", ID: 1}, {Kind: "note", Bench: "medium", Date: "2026-12-10", Op: "del"}})
	if len(r.Runs) != 2 || len(r.Notes) != 0 {
		t.Fatal("delete not applied")
	}
	r.Clear()
	if _, err := os.Stat(path); err == nil || len(r.Runs) != 0 {
		t.Fatal("not cleared")
	}
}

func TestDamagedCacheIsDropped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	os.WriteFile(path, []byte("{{"), 0o600)
	s, err := Load(path)
	if err == nil || len(s.Runs) != 0 || s.Runs == nil {
		t.Fatal(err)
	}
}

func TestLookupOrderDoesNotDependOnMapOrder(t *testing.T) {
	s := &Store{}
	s.init()
	// the same name in four benchmarks; the player trains on easy and has hard and voltaic_novice on the list
	for _, k := range []string{"easy", "hard", "medium", "voltaic_novice"} {
		fam := 0
		if k == "voltaic_novice" {
			fam = 1
		}
		s.Benchmarks[k] = Bench{FamilyOrder: fam, Scenarios: []Scenario{{ID: k + "/a", Name: "Shared Scenario", Thresholds: []float64{1}}}}
	}
	s.Benchmarks["voltaic_novice"] = Bench{FamilyOrder: 1, Scenarios: []Scenario{{ID: "v/a", Name: "Shared Scenario", Thresholds: []float64{1}}, {ID: "v/b", Name: "Only Voltaic", Thresholds: []float64{1}}}}
	for i := 0; i < 50; i++ { // a Go map would give a different answer on some of these
		got := s.Matches("  shared SCENARIO ", "easy", []string{"voltaic_novice", "hard"})
		var order []string
		for _, m := range got {
			order = append(order, m.Bench)
		}
		if want := []string{"easy", "voltaic_novice", "hard", "medium"}; !slices.Equal(order, want) {
			t.Fatalf("order %v, want %v", order, want)
		}
	}
	if m, ok := s.Lookup("only voltaic", "easy", nil); !ok || m.Bench != "voltaic_novice" || m.Scenario.ID != "v/b" {
		t.Fatal(m, ok)
	}
	// the benchmark being trained comes first, then the list as given, then the rest by family and key
	if got := s.Order("hard", []string{"voltaic_novice"}); !slices.Equal(got, []string{"hard", "voltaic_novice", "easy", "medium"}) {
		t.Fatal(got)
	}
	if _, ok := s.Lookup("nothing like it", "easy", nil); ok {
		t.Fatal("found a scenario that is not there")
	}
}

func TestPracticeScenariosAreFoundButNeverRanked(t *testing.T) {
	s := &Store{}
	s.init()
	s.Benchmarks["voltaic_novice"] = Bench{PlanList: []PlanRef{{Key: "vdim_adept"}}, Scenarios: []Scenario{{ID: "v/a", Name: "Ranked One", Thresholds: []float64{1}}}}
	if s.PlansLoaded("voltaic_novice") {
		t.Fatal("plans are not loaded yet")
	}
	s.PutPlans("voltaic_novice", json.RawMessage(`{"plans":[{"key":"vdim_adept","routines":[{"key":"C1"},{"key":"C2"}]}],"extras":[{"id":"x/1","name":"Practice Only"}]}`))
	if !s.PlansLoaded("voltaic_novice") || !slices.Equal(s.Routines("voltaic_novice", "vdim_adept"), []string{"C1", "C2"}) {
		t.Fatal(s.Routines("voltaic_novice", "vdim_adept"))
	}
	m, ok := s.Lookup("practice only", "voltaic_novice", nil)
	if !ok || m.Ranked || m.Scenario.ID != "x/1" {
		t.Fatal(m, ok)
	}
	if m, ok := s.ScenarioByID("x/1"); !ok || m.Scenario.Name != "Practice Only" {
		t.Fatal(m, ok)
	}
	s.ClearPlans()
	if s.PlansLoaded("voltaic_novice") || len(s.Extras("voltaic_novice")) != 0 {
		t.Fatal("the plans should be gone until they are fetched again")
	}
}

func TestOlderCacheIsDroppedOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	old := `{"user":"someone","rev":42,"build":"b","benchmarks":{"hard":{"label":"Hard","scenarios":[]}},"runs":{"1":{"id":1,"bench":"hard","date":"2026-01-01"}}}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Rev != 0 || len(s.Runs) != 0 || s.Build != "" || s.Version != CacheVersion {
		t.Fatalf("an older cache should be fetched again: %+v", s.Data)
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s.Rev, s.Runs[1] = 7, Run{ID: 1}
	s.Touch()
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	again, err := Load(path)
	if err != nil || again.Rev != 7 || len(again.Runs) != 1 {
		t.Fatal("the cache of this version has to be kept", err, again.Data)
	}
}

func TestBenchKeepsItsWholeDefinition(t *testing.T) {
	var b Bench
	in := `{"label":"Novice","family":"voltaic","familyLabel":"Voltaic","scenarios":[],"rankNote":"x","cycle":["A","Test"],"somethingNew":{"a":1}}`
	if err := json.Unmarshal([]byte(in), &b); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(b)
	if err != nil || string(out) != in {
		t.Fatalf("the website's code needs every field back unchanged: %s %v", out, err)
	}
	if b.Name() != "Voltaic Novice" {
		t.Fatal(b.Name())
	}
}

func TestKeyOrderKeepsTheSitesOrder(t *testing.T) {
	got := KeyOrder([]byte(`{"easier":{"a":[1,2]},"medium":{},"hard":{"b":{"c":1}},"voltaic_novice":1}`))
	want := []string{"easier", "medium", "hard", "voltaic_novice"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if KeyOrder([]byte(`[1]`)) != nil || KeyOrder(nil) != nil {
		t.Fatal("not an object should give nothing")
	}
}
