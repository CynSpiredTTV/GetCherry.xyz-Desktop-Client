// Package store is the local copy of the player's data, so the app opens and shows history without the server.
// It never holds the key.
package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

// CacheVersion is raised when what the cache holds changes shape. An older cache is dropped on load and fetched
// again once. 2 is the first that asks for every benchmark (0.2.0).
const CacheVersion = 2

// BenchDay is one training day of a benchmark's week.
type BenchDay struct {
	Key   string   `json:"key"`
	Name  string   `json:"name"`
	Cats  []string `json:"cats"`
	Color string   `json:"color"`
}

// PlanRef is a plan the benchmark offers besides Cherry's splits.
type PlanRef struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Note  string `json:"note"`
}

// Bench is one benchmark and difficulty, as GET /benchmarks gives it. The typed fields are what the Go side reads;
// Raw is the whole definition, kept and passed on as it came, because the website's shared code needs all of it
// (days, cycle, warm, cut, planList, rankNote and more) and plans a different week without them.
type Bench struct {
	Label        string     `json:"label"`
	Family       string     `json:"family"`
	FamilyLabel  string     `json:"familyLabel"`
	FamilyOrder  int        `json:"familyOrder"`
	Title        string     `json:"title"`
	Ranks        []string   `json:"ranks"`
	Colors       []string   `json:"colors"`
	PlaylistCode string     `json:"playlistCode"`
	Days         []BenchDay `json:"days"`
	Cycle        []string   `json:"cycle"`
	PlanList     []PlanRef  `json:"planList"`
	RankNote     string     `json:"rankNote"`
	Scenarios    []Scenario `json:"scenarios"`

	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads the typed fields and keeps the whole definition.
func (b *Bench) UnmarshalJSON(data []byte) error {
	type plain Bench
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*b = Bench(p)
	b.Raw = append(json.RawMessage(nil), data...)
	return nil
}

// MarshalJSON gives back the definition as it was received.
func (b Bench) MarshalJSON() ([]byte, error) {
	if len(b.Raw) > 0 {
		return b.Raw, nil
	}
	type plain Bench
	return json.Marshal(plain(b))
}

// Name is the full name, "Viscose Hard" or "Voltaic Novice". Use it, never the label alone: "Easy" is in four benchmarks.
func (b Bench) Name() string {
	if b.Title != "" {
		return b.Title
	}
	fam := b.FamilyLabel
	if fam == "" {
		fam = "Viscose"
	}
	return fam + " " + b.Label
}

// the week of a benchmark that says nothing about its days: Viscose's
var viscoseDays = []string{"Reactive", "Tracking", "Flick", "Click"}

// CycleKinds is the week's session types in order, as makeBench() works it out: the benchmark's own cycle, else its
// days then Focus, Light and Test.
func (b Bench) CycleKinds() []string {
	if len(b.Cycle) > 0 {
		return b.Cycle
	}
	var out []string
	if len(b.Days) > 0 {
		for _, d := range b.Days {
			out = append(out, d.Key)
		}
	} else {
		out = append(out, viscoseDays...)
	}
	return append(out, "Focus", "Light", "Test")
}

// Subcategories is how many subcategories the benchmark ranks. The focus has at most three, and fewer where there are fewer.
func (b Bench) Subcategories() int {
	seen := map[string]bool{}
	for _, s := range b.Scenarios {
		seen[s.Category+"|"+s.Subcategory] = true
	}
	return len(seen)
}

// Extra is a scenario only a set plan uses: it has a name and scores, never a rank.
type Extra struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Data is everything cached for one account on one server.
type Data struct {
	Version    int                        `json:"version"`
	User       string                     `json:"user"`
	Rev        int64                      `json:"rev"` // 0 until a full load has finished
	Build      string                     `json:"build"`
	Benchmarks map[string]Bench           `json:"benchmarks"`
	Sequence   []string                   `json:"sequence"`  // the benchmarks' keys in the order the site lists them
	SetPlans   map[string]json.RawMessage `json:"set_plans"` // benchmark key -> GET /benchmarks/:key/plans, until the build changes
	Loaded     map[string]bool            `json:"loaded"`    // benchmarks whose plan settings and notes were fetched in full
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

	routines map[string]map[string][]string // benchmark -> plan -> routine keys, from SetPlans
	extras   map[string][]Extra
}

func (d *Data) init() {
	d.Version = CacheVersion
	if d.SetPlans == nil {
		d.SetPlans = map[string]json.RawMessage{}
	}
	if d.Loaded == nil {
		d.Loaded = map[string]bool{}
	}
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

// Load reads the cache. A damaged file is dropped: everything in it can be fetched again. So is a cache from an older
// version of the app, which was fetched without asking for every benchmark and has gaps; the sign-in, the settings
// and the queue of unsent runs are kept elsewhere and are not touched.
func Load(path string) (*Store, error) {
	s := &Store{path: path}
	data, err := os.ReadFile(path)
	if err == nil {
		if err = json.Unmarshal(data, &s.Data); err != nil || s.Data.Version != CacheVersion {
			s.Data = Data{}
			s.dirty = true // the old file is replaced at the next save
		}
	}
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	s.init()
	s.rebuild()
	return s, err
}

// rebuild reads the routine keys and extras out of the stored set plans.
func (s *Store) rebuild() {
	s.routines, s.extras = map[string]map[string][]string{}, map[string][]Extra{}
	for bench, raw := range s.SetPlans {
		s.parsePlans(bench, raw)
	}
}

func (s *Store) parsePlans(bench string, raw json.RawMessage) {
	var p struct {
		Plans []struct {
			Key      string `json:"key"`
			Routines []struct {
				Key string `json:"key"`
			} `json:"routines"`
		} `json:"plans"`
		Extras []Extra `json:"extras"`
	}
	if json.Unmarshal(raw, &p) != nil {
		return
	}
	plans := map[string][]string{}
	for _, pl := range p.Plans {
		keys := make([]string, 0, len(pl.Routines))
		for _, r := range pl.Routines {
			keys = append(keys, r.Key)
		}
		plans[pl.Key] = keys
	}
	if s.routines == nil || s.extras == nil {
		s.routines, s.extras = map[string]map[string][]string{}, map[string][]Extra{}
	}
	s.routines[bench], s.extras[bench] = plans, p.Extras
}

// PutPlans keeps a benchmark's set plans as the server sent them.
func (s *Store) PutPlans(bench string, raw json.RawMessage) {
	s.SetPlans[bench] = raw
	s.parsePlans(bench, raw)
	s.Touch()
}

// ClearPlans forgets every benchmark's set plans, when the server's build changed.
func (s *Store) ClearPlans() {
	s.SetPlans = map[string]json.RawMessage{}
	s.routines, s.extras = map[string]map[string][]string{}, map[string][]Extra{}
	s.Touch()
}

// PlansLoaded reports whether a benchmark's set plans are here. A benchmark with none counts as loaded.
func (s *Store) PlansLoaded(bench string) bool {
	if len(s.Benchmarks[bench].PlanList) == 0 {
		return true
	}
	_, ok := s.SetPlans[bench]
	return ok
}

// Routines are the routine keys of a set plan in play order, or nil when there is no such plan (or it is not loaded).
func (s *Store) Routines(bench, plan string) []string { return s.routines[bench][plan] }

// HasPlan reports whether the benchmark has that set plan, loaded.
func (s *Store) HasPlan(bench, plan string) bool { _, ok := s.routines[bench][plan]; return ok }

// Extras are the practice scenarios only a benchmark's set plans use.
func (s *Store) Extras(bench string) []Extra { return s.extras[bench] }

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
	s.rebuild()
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

// Order puts the benchmarks in the order a scenario name is looked up in: the one being trained, then the rest of
// the player's own list as given, then every other benchmark by family and key. It never depends on map order, so
// a name in two benchmarks always goes to the same one.
func (s *Store) Order(active string, own []string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(k string) {
		if _, ok := s.Benchmarks[k]; ok && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	add(active)
	for _, k := range own {
		add(k)
	}
	var rest []string
	for k := range s.Benchmarks {
		if !seen[k] {
			rest = append(rest, k)
		}
	}
	at := func(k string) int {
		if i := slices.Index(s.Sequence, k); i >= 0 {
			return i
		}
		return len(s.Sequence)
	}
	slices.SortFunc(rest, func(a, b string) int {
		if x, y := s.Benchmarks[a].FamilyOrder, s.Benchmarks[b].FamilyOrder; x != y {
			return x - y
		}
		if x, y := at(a), at(b); x != y {
			return x - y
		}
		return strings.Compare(a, b)
	})
	return append(out, rest...)
}

// Match is where a scenario name was found.
type Match struct {
	Bench    string
	Scenario Scenario
	Ranked   bool // false for a practice scenario only a set plan uses
}

// Matches finds every benchmark a name is in, trimmed and in any case as the server does, in lookup order. A
// benchmark's ranked scenarios come before its set plans' practice scenarios.
func (s *Store) Matches(name string, active string, own []string) []Match {
	var out []Match
	for _, key := range s.Order(active, own) {
		b := s.Benchmarks[key]
		found := false
		for _, x := range b.Scenarios {
			if equalName(x.Name, name) {
				out, found = append(out, Match{Bench: key, Scenario: x, Ranked: len(x.Thresholds) > 0}), true
				break
			}
		}
		if found {
			continue
		}
		for _, x := range s.extras[key] {
			if equalName(x.Name, name) {
				out = append(out, Match{Bench: key, Scenario: Scenario{ID: x.ID, Name: x.Name, Sort: 1_000_000}})
				break
			}
		}
	}
	return out
}

// NameKey is how a scenario name is compared: trimmed and in lower case.
func NameKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// Index is Matches for every name at once, keyed by NameKey. Each list is in lookup order.
func (s *Store) Index(active string, own []string) map[string][]Match {
	out := map[string][]Match{}
	for _, key := range s.Order(active, own) {
		seen := map[string]bool{}
		for _, x := range s.Benchmarks[key].Scenarios {
			k := NameKey(x.Name)
			if !seen[k] {
				seen[k] = true
				out[k] = append(out[k], Match{Bench: key, Scenario: x, Ranked: len(x.Thresholds) > 0})
			}
		}
		for _, x := range s.extras[key] {
			k := NameKey(x.Name)
			if !seen[k] {
				seen[k] = true
				out[k] = append(out[k], Match{Bench: key, Scenario: Scenario{ID: x.ID, Name: x.Name, Sort: 1_000_000}})
			}
		}
	}
	return out
}

// Lookup is the first of Matches.
func (s *Store) Lookup(name string, active string, own []string) (Match, bool) {
	if m := s.Matches(name, active, own); len(m) > 0 {
		return m[0], true
	}
	return Match{}, false
}

// ScenarioByID finds a scenario, a practice scenario of a set plan included.
func (s *Store) ScenarioByID(id string) (Match, bool) {
	for _, key := range s.Order("", nil) {
		for _, x := range s.Benchmarks[key].Scenarios {
			if x.ID == id {
				return Match{Bench: key, Scenario: x, Ranked: len(x.Thresholds) > 0}, true
			}
		}
		for _, x := range s.extras[key] {
			if x.ID == id {
				return Match{Bench: key, Scenario: Scenario{ID: x.ID, Name: x.Name, Sort: 1_000_000}}, true
			}
		}
	}
	return Match{}, false
}

// KeyOrder reads the keys of a JSON object in the order they were written, which a Go map forgets. The site lists
// each family's difficulties from easiest to hardest and this is how the app knows it.
func KeyOrder(raw json.RawMessage) []string {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil
	}
	var keys []string
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return keys
		}
		k, _ := t.(string)
		keys = append(keys, k)
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return keys
		}
	}
	return keys
}
