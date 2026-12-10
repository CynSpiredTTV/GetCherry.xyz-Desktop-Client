package store

import (
	"encoding/json"
	"os"
	"path/filepath"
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

func TestBenchOf(t *testing.T) {
	s := &Store{}
	s.init()
	s.Benchmarks["medium"] = Bench{Scenarios: []Scenario{{ID: "medium/a", Name: "A Viscose"}}}
	if b, sc, ok := s.BenchOf("  a viscose "); !ok || b != "medium" || sc.ID != "medium/a" {
		t.Fatal(b, sc, ok)
	}
}
