package core

// More than Viscose: the player's list of benchmarks, switching between them, set plans (VDIM) and where a run
// goes when a scenario name is in more than one benchmark.

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"cherry-desktop/internal/api"
	"cherry-desktop/internal/store"
)

// Catalog is the benchmarks and which one the player trains on.
type Catalog struct {
	Bench   string                 `json:"bench"`
	Benches map[string]store.Bench `json:"benches"`
	// Order is every benchmark key as the site lists them: families as the site orders them, easiest level first.
	Order []string `json:"order"`
	// List is GET /benches, in the order the site gives it, for the picker. Empty on a site that has none.
	List []api.BenchInfo `json:"list"`
	// Multi is false when the site does not know about more than Viscose: the app then behaves as 0.1.3 did.
	Multi bool `json:"multi"`
}

// activeBench is the benchmark being trained.
func (c *Core) activeBench() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.bench()
}

// ownBenches is the player's own list, in the order the site gives it. It needs c.mu held.
func (c *Core) ownBenches() []string {
	var out []string
	for _, b := range c.benchList {
		if b.Listed {
			out = append(out, b.Key)
		}
	}
	if len(out) == 0 && c.state != nil {
		out = append(out, c.state.Bench.Benches...)
	}
	return out
}

// benchTitle is the full name of a benchmark, "Voltaic Novice". It needs c.mu held.
func (c *Core) benchTitle(key string) string {
	if b, ok := c.data.Benchmarks[key]; ok {
		return b.Name()
	}
	for _, b := range c.benchList {
		if b.Key == key {
			return b.Title
		}
	}
	if c.state != nil && c.state.Bench.Key == key && c.state.Bench.Title != "" {
		return c.state.Bench.Title
	}
	return key
}

// refreshBenches reads the picker's list. A site that answers 404 has nothing beyond Viscose.
func (c *Core) refreshBenches() {
	c.mu.Lock()
	client, gen, tz, blocked := c.client, c.gen, c.tz(), c.blockedReason()
	c.mu.Unlock()
	if client == nil || blocked != "" {
		return
	}
	list, err := client.Benches(c.ctx, tz)
	c.mu.Lock()
	if gen == c.gen && err == nil {
		c.benchList = list.Benches
		c.dataRev++
	}
	c.mu.Unlock()
	if err != nil && api.AsError(err).Kind != api.KindNotFound {
		c.o.Log.Info("benchmark list not fetched: %v", err)
	}
	c.emit()
}

// Benchmarks returns the cached definitions and the picker's list.
func (c *Core) Benchmarks() Catalog {
	c.mu.Lock()
	defer c.mu.Unlock()
	list := c.benchList
	if list == nil {
		list = []api.BenchInfo{}
	}
	return Catalog{Bench: c.bench(), Benches: c.data.Benchmarks, Order: c.data.Order("", nil), List: list, Multi: c.multi}
}

// ---------- set plans ----------

// loadPlans fetches a benchmark's set plans the first time it is opened, and keeps them until the site's build changes.
func (c *Core) loadPlans(bench string) {
	if bench == "" {
		return
	}
	c.mu.Lock()
	done := c.data.PlansLoaded(bench)
	client, gen, blocked := c.client, c.gen, c.blockedReason()
	recent := c.o.Now().Sub(c.plansTried[bench]) < 30*time.Second
	c.mu.Unlock()
	if done || client == nil || blocked != "" || recent {
		return
	}
	c.plansMu.Lock()
	defer c.plansMu.Unlock()
	c.mu.Lock()
	if c.data.PlansLoaded(bench) {
		c.mu.Unlock()
		return
	}
	c.plansTried[bench] = c.o.Now()
	c.mu.Unlock()

	raw, err := client.Plans(c.ctx, bench)
	if err != nil {
		c.o.Log.Error("plans of %s not fetched: %v", bench, err)
		return
	}
	c.mu.Lock()
	if gen == c.gen {
		c.data.PutPlans(bench, raw)
		c.dataRev++
	}
	c.mu.Unlock()
	c.emit()
}

// BenchPlans is a benchmark's set plans and their practice scenarios, as the site sends them. nil when it has none.
func (c *Core) BenchPlans(key string) json.RawMessage {
	c.loadPlans(key)
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.data.SetPlans[key]
}

// loadBench brings in what a benchmark has that was not fetched with the rest: its plan settings, its notes and
// its set plans. A benchmark the player has just added is the usual case. Runs come with every load already.
func (c *Core) loadBench(bench string) error {
	c.mu.Lock()
	client, gen := c.client, c.gen
	have := c.data.Loaded[bench]
	c.mu.Unlock()
	if client == nil {
		return nil
	}
	if !have {
		var p store.Plan
		if _, err := client.JSON(c.ctx, http.MethodGet, "/plan/settings", url.Values{"bench": {bench}}, nil, &p, nil); err != nil {
			return err
		}
		notes := map[string]string{}
		var n struct {
			Notes []struct {
				Date string `json:"date"`
				Text string `json:"text"`
			} `json:"notes"`
		}
		if _, err := client.JSON(c.ctx, http.MethodGet, "/notes", url.Values{"bench": {bench}}, nil, &n, nil); err != nil {
			if k := api.AsError(err).Kind; k != api.KindScope {
				return err
			}
		}
		for _, x := range n.Notes {
			notes[bench+"|"+x.Date] = x.Text
		}
		c.mu.Lock()
		if gen == c.gen {
			c.data.Plans[bench] = p
			c.data.Loaded[bench] = true
			for k, v := range notes {
				c.data.Notes[k] = v
			}
			c.data.Touch()
			c.dataRev++
		}
		c.mu.Unlock()
	}
	c.loadPlans(bench)
	return nil
}

// loadOpenBench brings in the benchmark the site says is being trained when its plan and notes are not here yet,
// for one the player switched to on the website. It needs c.mu held, and works in the background.
func (c *Core) loadOpenBench(key string) {
	if key == "" || c.data.Loaded[key] || c.client == nil {
		return
	}
	tried := "open|" + key
	if c.o.Now().Sub(c.plansTried[tried]) < 30*time.Second {
		return
	}
	c.plansTried[tried] = c.o.Now()
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		if err := c.loadBench(key); err != nil {
			c.o.Log.Error("benchmark %s not loaded: %v", key, err)
		}
		c.emit()
	}()
}

// ---------- the user's choices ----------

// SetBench makes another benchmark the one trained on, here and on the website. It joins the player's list and
// nothing moves. The benchmark's own plan and notes are fetched if this is the first time.
func (c *Core) SetBench(key string) string {
	c.mu.Lock()
	msg := c.blockedReason()
	client, gen := c.client, c.gen
	same := key == c.bench()
	c.mu.Unlock()
	switch {
	case msg != "":
		return msg
	case same:
		return ""
	}
	if err := client.SetBench(c.ctx, key); err != nil {
		e := api.AsError(err)
		c.mu.Lock()
		if gen == c.gen {
			switch e.Kind {
			case api.KindKey, api.KindBanned, api.KindUpdate, api.KindRate, api.KindOffline:
				c.requestFailed(e)
			}
		}
		c.mu.Unlock()
		c.emit()
		if e.Kind == api.KindOffline {
			return "Can't reach Cherry, so the benchmark wasn't changed. Try again."
		}
		return e.Message
	}
	if err := c.loadBench(key); err != nil {
		c.o.Log.Error("benchmark %s not loaded: %v", key, err)
	}
	c.pullNow()
	c.refreshBenches()
	c.refresh() // the filter of scenarios follows the benchmark
	c.mu.Lock()
	c.armed, c.toldNotViscose = nil, map[string]bool{}
	if c.auto != nil {
		c.endAuto("Play Auto stopped: you switched benchmark.")
	}
	c.dataRev++
	c.mu.Unlock()
	c.emit()
	return ""
}

// Swapped is what switching a day's plan did to the runs already on it.
type Swapped struct {
	Problem string `json:"problem"`
	Matched int    `json:"matched"` // runs that now fill a slot of the new plan
	Kept    int    `json:"kept"`    // runs that stay on the day as extra
}

// SwapPlan puts a day, and the days after it, on Cherry's splits ("cherry") or a set plan. It works part-way
// through a day: every run stays, and a run goes to the task it fits in the new plan.
func (c *Core) SwapPlan(date, to string) Swapped {
	c.mu.Lock()
	msg := c.blockedReason()
	client, gen, bench := c.client, c.gen, c.bench()
	c.mu.Unlock()
	if msg != "" {
		return Swapped{Problem: msg}
	}
	res, err := client.SwapPlan(c.ctx, bench, date, to)
	if err != nil {
		e := api.AsError(err)
		c.mu.Lock()
		if gen == c.gen {
			switch e.Kind {
			case api.KindKey, api.KindBanned, api.KindUpdate, api.KindRate, api.KindOffline:
				c.requestFailed(e)
			}
		}
		c.mu.Unlock()
		c.emit()
		if e.Kind == api.KindOffline {
			return Swapped{Problem: "Can't reach Cherry, so the plan wasn't changed. Try again."}
		}
		return Swapped{Problem: e.Message}
	}
	c.pullNow() // runs change block and number, so the cache needs them before the day is drawn again
	c.mu.Lock()
	if c.auto != nil {
		c.endAuto("Play Auto stopped: you switched plan.")
	}
	c.stateDue = c.o.Now()
	c.dataRev++
	c.mu.Unlock()
	c.emit()
	c.o.Log.Info("plan on %s is now %s: %d matched, %d kept, %d moved", date, res.Plan, res.Matched, res.Kept, res.Moved)
	return Swapped{Matched: res.Matched, Kept: res.Kept}
}

// SwitchAndSend is the button on a run that is from another benchmark: switch to it, then send the run there.
func (c *Core) SwitchAndSend(id string) string {
	c.mu.Lock()
	l := c.find(id)
	if l == nil || l.switchTo == "" {
		c.mu.Unlock()
		return ""
	}
	target := l.switchTo
	c.mu.Unlock()
	if msg := c.SetBench(target); msg != "" {
		return msg
	}
	c.mu.Lock()
	if l = c.find(id); l != nil && l.switchTo == target {
		body := l.body
		body.Bench = target
		l.switchTo = ""
		c.put(l, body)
	}
	c.mu.Unlock()
	c.emit()
	return ""
}

// ---------- where a run goes ----------

// target is the benchmark a scenario's run belongs to: the one being trained when it is in it, else the first of
// the rest of the player's list, then of every other benchmark. "" means no benchmark has it. It needs c.mu held.
func (c *Core) target(name string) (store.Match, bool) {
	return c.data.Lookup(name, c.bench(), c.ownBenches())
}

// benchOfRun is what to send as `bench` with a run: the benchmark it was played on, or nothing for a site that
// only knows Viscose, which then files it under the one being trained. It needs c.mu held.
func (c *Core) benchOfRun() string {
	if !c.multi {
		return ""
	}
	return c.bench()
}

func itoa(n int) string { return strconv.Itoa(n) }
