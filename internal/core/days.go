package core

// Changing a day: filling in runs, moving them, picking the session type, focus, practice and custom sessions.
// These follow what the website's tracker does (public/js/store.js and shared/days.js), including the
// bookkeeping the server leaves to its clients.

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"time"

	"cherry-desktop/internal/store"
)

const (
	kindCustom = "Custom"
	maxRunNo   = 30
	daysAhead  = 4 // how far ahead the website plans
)

// sessionDates are the days trained on, oldest first. Practice-only days do not count.
func sessionDates(runs []store.Run) []string {
	var out []string
	for _, r := range runs {
		if r.Block != "Practice" {
			out = append(out, r.Date)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func sessionNo(dates []string, date string) int {
	i, _ := slices.BinarySearch(dates, date) // the date's own place, or where it would go
	return i + 1
}

// sched is the week of a benchmark with the player's plan choices, for working out each day's type. It needs c.mu held.
func (c *Core) sched(bench string) schedule {
	b := c.data.Benchmarks[bench]
	s := schedule{cycle: b.CycleKinds(), routines: map[string][]string{}, plan: map[string]string{}, kinds: map[string]string{}}
	for _, p := range b.PlanList {
		if r := c.data.Routines(bench, p.Key); len(r) > 0 {
			s.routines[p.Key] = r
		}
	}
	c.setting(bench, "plan", &s.plan)
	c.setting(bench, "kinds", &s.kinds)
	if raw := c.data.Plans[bench].Settings["plan"]; len(raw) > 0 && string(raw) != "null" && len(s.routines) > 0 {
		s.hasPlan = true
	}
	return s
}

// CustomItem is one line of a self-built session.
type CustomItem struct {
	ID   string `json:"id"`
	Runs int    `json:"runs"`
}

// DayInfo is what a screen needs to know about a day beyond its tasks.
type DayInfo struct {
	Date    string       `json:"date"`
	Today   string       `json:"today"`
	Last    string       `json:"last"` // the furthest day the plan looks to
	N       int          `json:"n"`
	Base    string       `json:"base"` // the type the plan would give this session
	Kind    string       `json:"kind"`
	Plan    string       `json:"plan"` // "cherry" (Cherry's splits) or a set plan such as "vdim_adept"
	HasRuns bool         `json:"hasRuns"`
	Custom  []CustomItem `json:"custom"`
	// the newest other custom session, to copy
	LastCustomDate string       `json:"lastCustomDate"`
	LastCustom     []CustomItem `json:"lastCustom"`
	Practice       []string     `json:"practice"`
}

func (c *Core) benchRuns(bench string) []store.Run {
	var out []store.Run
	for _, r := range c.data.Runs {
		if r.Bench == bench {
			out = append(out, r)
		}
	}
	return out
}

func (c *Core) setting(bench, name string, into any) {
	if raw := c.data.Plans[bench].Settings[name]; len(raw) > 0 {
		_ = json.Unmarshal(raw, into)
	}
}

// Day describes a date; "" is the day runs are going to.
func (c *Core) Day(date string) DayInfo {
	c.loadPlans(c.activeBench()) // the schedule of a set plan needs its routines
	c.mu.Lock()
	defer c.mu.Unlock()
	today := c.days().Today
	if date == "" {
		date = today
	}
	bench := c.bench()
	runs := c.benchRuns(bench)
	out := DayInfo{Date: date, Today: today, Custom: []CustomItem{}, LastCustom: []CustomItem{}, Practice: []string{}}
	if t, err := time.Parse("2006-01-02", today); err == nil {
		out.Last = t.AddDate(0, 0, daysAhead).Format("2006-01-02")
	}
	out.N, out.Base, out.Kind, out.Plan = c.sched(bench).dayFacts(runs, today, date)
	out.HasRuns = slices.ContainsFunc(runs, func(r store.Run) bool { return r.Date == date })

	custom := map[string][]CustomItem{}
	c.setting(bench, "custom", &custom)
	if list := custom[date]; len(list) > 0 {
		out.Custom = list
	}
	for d, list := range custom {
		if d != date && len(list) > 0 && d > out.LastCustomDate {
			out.LastCustomDate, out.LastCustom = d, list
		}
	}
	practice := map[string][]string{}
	_ = json.Unmarshal(c.data.Plans[bench].Practice, &practice)
	if list := practice[date]; len(list) > 0 {
		out.Practice = list
	}
	return out
}

// PlanInputs is what the website's plan engine is given, for previewing a day that has not arrived.
type PlanInputs struct {
	Settings map[string]json.RawMessage `json:"settings"`
	Focus    json.RawMessage            `json:"focus"`
	Practice json.RawMessage            `json:"practice"`
	Sens     json.RawMessage            `json:"sens"`
}

// PlanInputs returns the stored plan of the active difficulty.
func (c *Core) PlanInputs() PlanInputs {
	c.mu.Lock()
	defer c.mu.Unlock()
	p := c.data.Plans[c.bench()]
	var profile map[string]json.RawMessage
	_ = json.Unmarshal(c.data.Profile["profile"], &profile)
	return PlanInputs{Settings: maps.Clone(p.Settings), Focus: p.Focus, Practice: p.Practice, Sens: profile["sens_cm"]}
}

// fresh brings the cache up to date before a change is worked out from it.
func (c *Core) fresh() (bench string, problem string) {
	c.mu.Lock()
	problem = c.blockedReason()
	if problem == "" && c.data.Rev == 0 {
		problem = "Your data is still loading from Cherry. Try again in a moment."
	}
	c.mu.Unlock()
	if problem != "" {
		return "", problem
	}
	c.pullNow()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.bench(), ""
}

func (c *Core) putPlan(bench string, patch map[string]any) string {
	patch["bench"] = bench
	return c.write(http.MethodPut, "/plan", patch, true)
}

// ---------- the type of a day ----------

// SetKind picks a day's session type. The week's own type is stored as no choice at all.
func (c *Core) SetKind(date, kind string) string {
	bench, problem := c.fresh()
	if problem != "" {
		return problem
	}
	info := c.Day(date)
	c.mu.Lock()
	s := c.sched(bench)
	kinds := maps.Clone(s.kinds)
	c.mu.Unlock()
	if kind != "" && !slices.Contains(s.kindsOf(info.Plan), kind) {
		return "That session type isn't on this day's plan."
	}
	if kinds == nil {
		kinds = map[string]string{}
	}
	if kind == "" || kind == info.Base {
		delete(kinds, info.Date)
	} else {
		kinds[info.Date] = kind
	}
	return c.putPlan(bench, map[string]any{"settings": map[string]any{"kinds": kinds}})
}

// SetCustom saves a self-built session and makes the day Custom, in one change.
func (c *Core) SetCustom(date string, list []CustomItem) string {
	if date == "" || len(list) == 0 {
		return "Add at least one scenario."
	}
	if len(list) > 60 {
		return "A session holds at most 60 scenarios."
	}
	for i := range list {
		list[i].Runs = max(1, min(list[i].Runs, 10))
	}
	bench, problem := c.fresh()
	if problem != "" {
		return problem
	}
	if c.Day(date).Plan != cherryPlan {
		return "Custom sessions are only on Cherry's splits."
	}
	c.mu.Lock()
	custom := map[string][]CustomItem{}
	c.setting(bench, "custom", &custom)
	kinds := map[string]string{}
	c.setting(bench, "kinds", &kinds)
	c.mu.Unlock()
	// the server replaces both maps, so every other day goes with them
	custom[date], kinds[date] = list, kindCustom
	return c.putPlan(bench, map[string]any{"settings": map[string]any{"custom": custom, "kinds": kinds}})
}

type planDoc struct {
	Focus struct {
		Auto []string        `json:"auto"`
		Subs []string        `json:"subs"`
		Rec  json.RawMessage `json:"rec"`
	} `json:"focus"`
	Tasks []struct {
		Block      string `json:"block"`
		ScenarioID string `json:"scenario_id"`
	} `json:"tasks"`
}

func (c *Core) planOf(date string) (planDoc, bool) {
	var p planDoc
	d := c.Plan(date)
	raw, ok := d.Body.(json.RawMessage)
	if !ok || d.Stale || json.Unmarshal(raw, &p) != nil {
		return p, false
	}
	return p, true
}

// SetFocus picks a day's focus subcategories, three or fewer where the benchmark has fewer; none goes back to
// Cherry's own pick. A set plan has no focus.
func (c *Core) SetFocus(date string, subs []string) string {
	bench, problem := c.fresh()
	if problem != "" {
		return problem
	}
	if len(subs) != 0 {
		c.mu.Lock()
		have := map[string]bool{}
		for _, s := range c.data.Benchmarks[bench].Scenarios {
			have[s.Category+"|"+s.Subcategory] = true
		}
		c.mu.Unlock()
		seen := map[string]bool{}
		for _, k := range subs {
			if !have[k] || seen[k] {
				return "Pick different subcategories from this benchmark."
			}
			seen[k] = true
		}
		if len(subs) > 3 {
			return "Pick three subcategories at most."
		}
	}
	if c.Day(date).Plan != cherryPlan {
		return "A set plan has no focus."
	}
	p, ok := c.planOf(date)
	if !ok {
		return "Cherry couldn't work out that day's focus. Try again."
	}
	var rec struct {
		Ranks map[string]int `json:"ranks"`
	}
	_ = json.Unmarshal(p.Focus.Rec, &rec)
	choice := map[string]any{"auto": p.Focus.Auto, "manual": false}
	if len(subs) > 0 && !slices.Equal(subs, p.Focus.Auto) {
		choice = map[string]any{"auto": p.Focus.Auto, "subs": subs, "manual": true, "ranks": rec.Ranks}
	}
	return c.putPlan(bench, map[string]any{"focus": map[string]any{date: choice}})
}

// SetPractice picks the scenarios listed under Practice on a day.
func (c *Core) SetPractice(date string, ids []string) string {
	if date == "" || len(ids) > 60 {
		return "Pick at most 60 scenarios."
	}
	if ids == nil {
		ids = []string{}
	}
	bench, problem := c.fresh()
	if problem != "" {
		return problem
	}
	return c.putPlan(bench, map[string]any{"practice": map[string]any{date: ids}})
}

// SetTime fits a day's plan to a number of minutes, 0 for the full plan.
func (c *Core) SetTime(date string, minutes int) string {
	if !slices.Contains([]int{0, 30, 45, 60, 90}, minutes) {
		return "Pick 30, 45, 60 or 90 minutes, or the full plan."
	}
	bench, problem := c.fresh()
	if problem != "" {
		return problem
	}
	if c.Day(date).Plan != cherryPlan {
		return "Choosing your time is only on Cherry's splits."
	}
	c.mu.Lock()
	times := map[string]int{}
	// the server replaces the whole map, so the other days have to go with it
	c.setting(bench, "time", &times)
	usual := 0
	c.setting(bench, "timeDefault", &usual)
	c.mu.Unlock()
	if minutes == usual {
		delete(times, date)
	} else {
		times[date] = minutes
	}
	return c.putPlan(bench, map[string]any{"settings": map[string]any{"time": times}})
}

// ---------- runs of a day ----------

// changeRuns makes a change to the runs of some days, then does what the website does afterwards: later
// sessions keep their types, and a day that got its first run keeps the focus that was shown.
func (c *Core) changeRuns(bench string, dates []string, change func() string) string {
	c.mu.Lock()
	before := c.benchRuns(bench)
	today := c.days().Today
	active := bench == c.bench()
	c.mu.Unlock()

	shown := map[string]json.RawMessage{} // the focus each still empty day shows now
	for _, d := range dates {
		if active && !slices.ContainsFunc(before, func(r store.Run) bool { return r.Date == d }) {
			if p, ok := c.planOf(d); ok && len(p.Focus.Rec) > 0 {
				shown[d] = p.Focus.Rec
			}
		}
	}
	if msg := change(); msg != "" {
		return msg
	}

	c.mu.Lock()
	after := c.benchRuns(bench)
	sc := c.sched(bench)
	c.mu.Unlock()
	patch := map[string]any{}
	if held, changed := sc.keepKinds(before, after, today); changed {
		patch["settings"] = map[string]any{"kinds": held}
	}
	focus := map[string]any{}
	for d, rec := range shown {
		if slices.ContainsFunc(after, func(r store.Run) bool { return r.Date == d }) {
			focus[d] = rec
		}
	}
	if len(focus) > 0 {
		patch["focus"] = focus
	}
	if len(patch) > 0 {
		if msg := c.putPlan(bench, patch); msg != "" {
			c.o.Log.Error("the day's plan bookkeeping was not saved: %s", msg)
		}
	}
	return ""
}

// NewRun is a run typed in by hand. RunNo 0 takes the next free place.
type NewRun struct {
	Bench      string  `json:"bench"`
	Date       string  `json:"date"`
	ScenarioID string  `json:"scenarioId"`
	Block      string  `json:"block"`
	RunNo      int     `json:"runNo"`
	Score      float64 `json:"score"`
}

// used lists the run numbers taken in one place. It needs c.mu held.
func (c *Core) used(bench, date, block, scenario string, except int64) map[int]bool {
	out := map[int]bool{}
	for _, r := range c.data.Runs {
		if r.ID != except && r.Bench == bench && r.Date == date && r.Block == block && r.ScenarioID == scenario {
			out[r.RunNo] = true
		}
	}
	return out
}

// AddRun logs a typed score. It never replaces a run: a taken place sends it to the next free one.
func (c *Core) AddRun(n NewRun) string {
	if n.ScenarioID == "" || n.Date == "" || !(n.Score > 0) {
		return "Pick a scenario and a date, and enter a score above 0."
	}
	if n.Block == "" {
		n.Block = "Practice"
	}
	if _, problem := c.fresh(); problem != "" {
		return problem
	}
	c.mu.Lock()
	if n.Date > c.days().Today {
		c.mu.Unlock()
		return "That day hasn't happened yet."
	}
	used := c.used(n.Bench, n.Date, n.Block, n.ScenarioID, 0)
	c.mu.Unlock()
	no := n.RunNo
	if no < 1 || used[no] {
		for no = 1; used[no]; no++ {
		}
	}
	if no > maxRunNo {
		return "That task has as many runs as a day can take."
	}
	return c.changeRuns(n.Bench, []string{n.Date}, func() string {
		return c.write(http.MethodPost, "/runs", map[string]any{"bench": n.Bench, "date": n.Date, "scenario_id": n.ScenarioID, "block": n.Block, "run_no": no, "score": n.Score}, false)
	})
}

// RemoveRun deletes any run of the account.
func (c *Core) RemoveRun(id int64) string {
	if _, problem := c.fresh(); problem != "" {
		return problem
	}
	c.mu.Lock()
	run, ok := c.data.Runs[id]
	c.mu.Unlock()
	if !ok {
		return "That run is not on Cherry any more."
	}
	return c.changeRuns(run.Bench, []string{run.Date}, func() string {
		return c.write(http.MethodDelete, "/runs/"+strconv.FormatInt(id, 10), nil, true)
	})
}

// MoveRun puts a run on another day: into the same task there if the day has it, else the same scenario in
// another block, else Practice. Nothing on that day is replaced.
func (c *Core) MoveRun(id int64, date string) string {
	bench, problem := c.fresh()
	if problem != "" {
		return problem
	}
	c.mu.Lock()
	run, ok := c.data.Runs[id]
	today := c.days().Today
	c.mu.Unlock()
	switch {
	case !ok:
		return "That run is not on Cherry any more."
	case run.Bench != bench:
		return "Switch to that difficulty to move this run."
	case date == run.Date:
		return ""
	case date > today:
		return "That day hasn't happened yet."
	}
	p, ok := c.planOf(date)
	if !ok {
		return "Cherry couldn't load that day's plan. Try again."
	}
	block := ""
	for _, t := range p.Tasks {
		if t.ScenarioID != run.ScenarioID {
			continue
		}
		if t.Block == run.Block {
			block = t.Block
			break
		}
		if block == "" {
			block = t.Block
		}
	}
	if block == "" {
		block = "Practice"
	}
	c.mu.Lock()
	used := c.used(run.Bench, date, block, run.ScenarioID, id)
	c.mu.Unlock()
	no := 1
	for used[no] {
		no++
	}
	if no > maxRunNo {
		return "That task has as many runs as a day can take."
	}
	return c.changeRuns(run.Bench, []string{date, run.Date}, func() string {
		return c.write(http.MethodPatch, "/runs/"+strconv.FormatInt(id, 10), map[string]any{"date": date, "block": block, "run_no": no}, true)
	})
}
