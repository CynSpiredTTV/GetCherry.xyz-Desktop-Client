// Package store is the local copy of the player's data, so the app opens and shows history without the server.
// It never holds the key.
package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
)

// Run is one run as /runs and /changes give it.
type Run struct {
	ID         int64              `json:"id"`
	Bench      string             `json:"bench"`
	Date       string             `json:"date"`
	ScenarioID string             `json:"scenario_id"`
	Scenario   string             `json:"scenario"`
	Block      string             `json:"block"`
	RunNo      int                `json:"run_no"`
	Score      float64            `json:"score"`
	TS         int64              `json:"ts"`
	PlayedAt   *int64             `json:"played_at"`
	Src        string             `json:"src"`
	Stats      map[string]float64 `json:"stats"`
}

// When is the time the run was played, as well as it is known.
func (r Run) When() int64 {
	if r.PlayedAt != nil {
		return *r.PlayedAt
	}
	return r.TS
}

// Plan is the stored plan of one difficulty. The parts are kept as the server sends them.
type Plan struct {
	Settings map[string]json.RawMessage `json:"settings"`
	Focus    json.RawMessage            `json:"focus"`
	Practice json.RawMessage            `json:"practice"`
}

// Doc is a computed answer (a day's plan, a summary) kept with its ETag.
type Doc struct {
	ETag string          `json:"etag"`
	Body json.RawMessage `json:"body"`
	At   int64           `json:"at"`
}

// Scenario is one entry of a benchmark.
type Scenario struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Category    string    `json:"category"`
	Subcategory string    `json:"subcategory"`
	Thresholds  []float64 `json:"thresholds"`
	Sort        int       `json:"sort"`
}

// Bench is one difficulty.
type Bench struct {
	Label        string     `json:"label"`
	Ranks        []string   `json:"ranks"`
	Colors       []string   `json:"colors"`
	PlaylistCode string     `json:"playlistCode"`
	Scenarios    []Scenario `json:"scenarios"`
}

// Data is everything cached for one account on one server.
type Data struct {
	User       string                     `json:"user"`
	Rev        int64                      `json:"rev"` // 0 until a full load has finished
	Build      string                     `json:"build"`
	Benchmarks map[string]Bench           `json:"benchmarks"`
	Runs       map[int64]Run              `json:"runs"`
	Notes      map[string]string          `json:"notes"` // "bench|date"
	Plans      map[string]Plan            `json:"plans"`
	Profile    map[string]json.RawMessage `json:"profile"`
	Docs       map[string]Doc             `json:"docs"`
}

// Store is not safe for concurrent use; its owner locks.
type Store struct {
	Data
	path  string
	dirty bool
}

func (d *Data) init() {
	if d.Benchmarks == nil {
		d.Benchmarks = map[string]Bench{}
	}
	if d.Runs == nil {
		d.Runs = map[int64]Run{}
	}
	if d.Notes == nil {
		d.Notes = map[string]string{}
	}
	if d.Plans == nil {
		d.Plans = map[string]Plan{}
	}
	if d.Profile == nil {
		d.Profile = map[string]json.RawMessage{}
	}
	if d.Docs == nil {
		d.Docs = map[string]Doc{}
	}
}

// Load reads the cache. A damaged file is dropped: everything in it can be fetched again.
func Load(path string) (*Store, error) {
	s := &Store{path: path}
	data, err := os.ReadFile(path)
	if err == nil {
		if err = json.Unmarshal(data, &s.Data); err != nil {
			s.Data = Data{}
		}
	}
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	s.init()
	return s, err
}

// Touch marks the cache as needing to be saved.
func (s *Store) Touch() { s.dirty = true }

// Save writes the cache atomically, if it changed.
func (s *Store) Save() error {
	if !s.dirty {
		return nil
	}
	data, err := json.Marshal(s.Data)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(s.path+".tmp", data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(s.path+".tmp", s.path); err != nil {
		return err
	}
	s.dirty = false
	return nil
}

// Clear forgets everything, on sign-out or when another account signs in.
func (s *Store) Clear() {
	s.Data = Data{}
	s.init()
	s.dirty = false
	os.Remove(s.path)
}

// Change is one entry of /changes.
type Change struct {
	Kind  string          `json:"kind"`
	Bench string          `json:"bench"`
	Op    string          `json:"op"`
	ID    int64           `json:"id"`
	Date  string          `json:"date"`
	Data  json.RawMessage `json:"data"`
}

// Apply lays changes over the cache.
func (s *Store) Apply(changes []Change) error {
	for _, c := range changes {
		put := c.Op == "put"
		switch c.Kind {
		case "run":
			if !put {
				delete(s.Runs, c.ID)
				break
			}
			var r Run
			if err := json.Unmarshal(c.Data, &r); err != nil {
				return err
			}
			s.Runs[r.ID] = r
		case "note":
			key := c.Bench + "|" + c.Date
			if !put {
				delete(s.Notes, key)
				break
			}
			var n struct {
				Text string `json:"text"`
			}
			if err := json.Unmarshal(c.Data, &n); err != nil {
				return err
			}
			s.Notes[key] = n.Text
		case "plan":
			if !put {
				delete(s.Plans, c.Bench)
				break
			}
			var p Plan
			if err := json.Unmarshal(c.Data, &p); err != nil {
				return err
			}
			s.Plans[c.Bench] = p
		case "profile":
			var p map[string]json.RawMessage
			if err := json.Unmarshal(c.Data, &p); err != nil {
				return err
			}
			for k, v := range p {
				s.Profile[k] = v
			}
		}
		s.Touch()
	}
	return nil
}

// RunList returns the runs of a difficulty ("" for all), newest first.
func (s *Store) RunList(bench string) []Run {
	out := make([]Run, 0, len(s.Runs))
	for _, r := range s.Runs {
		if bench == "" || r.Bench == bench {
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b Run) int {
		switch {
		case a.Date != b.Date:
			if a.Date > b.Date {
				return -1
			}
			return 1
		case a.When() != b.When():
			if a.When() > b.When() {
				return -1
			}
			return 1
		case a.ID > b.ID:
			return -1
		case a.ID < b.ID:
			return 1
		}
		return 0
	})
	return out
}

// BenchOf finds the difficulty and scenario a name belongs to, trimmed and in any case, as the server does.
func (s *Store) BenchOf(name string) (bench string, sc Scenario, ok bool) {
	for key, b := range s.Benchmarks {
		for _, x := range b.Scenarios {
			if equalName(x.Name, name) {
				return key, x, true
			}
		}
	}
	return "", Scenario{}, false
}
