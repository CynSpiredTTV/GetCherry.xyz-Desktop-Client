package core

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"cherry-desktop/internal/api"
	"cherry-desktop/internal/kovaak"
	"cherry-desktop/internal/store"
)

// ---------- reading old runs ----------

// OldBench counts old runs of one difficulty.
type OldBench struct {
	Bench string `json:"bench"`
	Label string `json:"label"`
	Runs  int    `json:"runs"`
	New   int    `json:"new"`
}

// OldRun is one line of the preview.
type OldRun struct {
	When     string  `json:"when"`
	Scenario string  `json:"scenario"`
	Score    float64 `json:"score"`
	OnCherry bool    `json:"onCherry"`
}

// Scan is what an import would find. Supported is false when the server can't take an import.
type Scan struct {
	Supported bool       `json:"supported"`
	Error     string     `json:"error"`
	Total     int        `json:"total"`
	New       int        `json:"new"`
	Days      int        `json:"days"`
	Since     string     `json:"since"`
	Benches   []OldBench `json:"benches"`
	Preview   []OldRun   `json:"preview"`
}

type oldRun struct {
	run      kovaak.Run
	bench    string
	onCherry bool
}

// collect reads the benchmark runs in the stats folder, newest first. Runs the app is still holding or sending
// are left to the normal flow, which puts them into the plan. A scenario name can be in more than one benchmark:
// the run belongs to the first that has it, in the order of store.Order, the same for every launch. The titles of
// the benchmarks come with it.
func (c *Core) collect() ([]oldRun, map[string]string, string) {
	c.mu.Lock()
	dir, loc := c.cfg.StatsDir, c.o.Location
	loaded := len(c.data.Benchmarks) > 0 && c.data.Rev > 0
	have := map[string]int{} // scenario id, date and score: how many Cherry has
	for _, r := range c.data.Runs {
		have[oldKey(r.ScenarioID, r.Date, r.Score)]++
	}
	active, own := c.bench(), c.ownBenches()
	labels := map[string]string{}
	for key, b := range c.data.Benchmarks {
		labels[key] = b.Name()
	}
	index := c.data.Index(active, own)
	busy := map[string]bool{}
	for _, l := range c.lines {
		if l.status == stPending || l.status == stHeld {
			busy[l.id] = true
		}
	}
	for _, e := range c.q.All() {
		busy[e.ExtID] = true
	}
	justNow := c.o.Now().Add(-time.Minute)
	known := func(name string) []store.Match { return index[store.NameKey(name)] }
	c.mu.Unlock()

	if !loaded {
		return nil, nil, "Your data is still loading from Cherry. Try again in a moment."
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, "The stats folder can't be read. Check it in Settings."
	}
	slices.SortFunc(entries, func(a, b os.DirEntry) int { return strings.Compare(stampOf(b.Name()), stampOf(a.Name())) })
	var out []oldRun
	for _, e := range entries {
		n, ok := kovaak.ParseName(e.Name())
		if !ok {
			continue
		}
		if len(known(n.Scenario)) == 0 {
			continue
		}
		run, err := kovaak.Read(filepath.Join(dir, e.Name()), loc, 0, 0)
		if err != nil || !(run.Score > 0) || busy[run.ExtID] || run.Time.After(justNow) {
			continue
		}
		ms := known(run.Scenario)
		if len(ms) == 0 {
			continue
		}
		// already on Cherry if any benchmark that has the scenario holds the run
		there := false
		for _, m := range ms {
			k := oldKey(m.Scenario.ID, run.Time.Format("2006-01-02"), run.Score)
			if have[k] > 0 {
				have[k]--
				there = true
				break
			}
		}
		out = append(out, oldRun{run: run, bench: ms[0].Bench, onCherry: there})
	}
	return out, labels, ""
}

func stampOf(name string) string {
	n, _ := kovaak.ParseName(name)
	return n.Stamp
}

// the server keeps scores to two decimals
func oldKey(scenario, date string, score float64) string {
	return scenario + "|" + date + "|" + strconv.FormatFloat(math.Round(score*100)/100, 'f', 2, 64)
}

// ScanOld says which Viscose runs are in the stats folder. Nothing is sent.
func (c *Core) ScanOld() Scan {
	runs, labels, problem := c.collect()
	c.mu.Lock()
	supported := c.importCap != nil
	c.mu.Unlock()
	out := Scan{Supported: supported, Error: problem, Benches: []OldBench{}, Preview: []OldRun{}}
	benches := map[string]*OldBench{}
	days := map[string]bool{}
	for _, o := range runs {
		b := benches[o.bench]
		if b == nil {
			b = &OldBench{Bench: o.bench, Label: labels[o.bench]}
			benches[o.bench] = b
		}
		date := o.run.Time.Format("2006-01-02")
		out.Total++
		b.Runs++
		if !o.onCherry {
			out.New++
			b.New++
		}
		days[date] = true
		if out.Since == "" || date < out.Since {
			out.Since = date
		}
		if len(out.Preview) < 100 {
			out.Preview = append(out.Preview, OldRun{When: o.run.PlayedAt, Scenario: o.run.Scenario, Score: o.run.Score, OnCherry: o.onCherry})
		}
	}
	out.Days = len(days)
	for _, b := range benches {
		out.Benches = append(out.Benches, *b)
	}
	slices.SortFunc(out.Benches, func(a, b OldBench) int { return strings.Compare(a.Bench, b.Bench) })
	return out
}

// ---------- sending them ----------

// Importing is the progress of an import.
type Importing struct {
	Running   bool   `json:"running"`
	Total     int    `json:"total"`
	Done      int    `json:"done"`
	Imported  int    `json:"imported"`
	Duplicate int    `json:"duplicate"`
	Skipped   int    `json:"skipped"`
	Message   string `json:"message"`
}

// batches cuts the items to the server's limits, by count and by size.
func batches(items []api.ImportItem, limits api.ImportLimits) [][]api.ImportItem {
	maxItems, maxBytes := max(1, limits.MaxItems), max(4096, limits.BodyBytes)-1024
	var out [][]api.ImportItem
	start, size := 0, 0
	for i, it := range items {
		b, _ := json.Marshal(it)
		n := len(b) + 1
		if i > start && (i-start >= maxItems || size+n > maxBytes) {
			out = append(out, items[start:i])
			start, size = i, 0
		}
		size += n
	}
	if start < len(items) {
		out = append(out, items[start:])
	}
	return out
}

// StartImport sends the old runs of the chosen difficulties. The server recognises what it already has.
func (c *Core) StartImport(benches []string) string {
	c.mu.Lock()
	msg := c.blockedReason()
	switch {
	case msg != "":
	case c.importing.Running:
		msg = "An import is already running."
	case c.importCap == nil:
		msg = "This Cherry server can't import old runs yet."
	case len(benches) == 0:
		msg = "Tick at least one difficulty."
	}
	if msg != "" {
		c.mu.Unlock()
		return msg
	}
	ctx, cancel := context.WithCancel(c.ctx)
	c.importStop = cancel
	c.importing = Importing{Running: true, Message: "Reading your stats folder…"}
	client, gen, limits, withStats := c.client, c.gen, *c.importCap, c.cfg.SendStats
	c.wg.Add(1)
	c.mu.Unlock()
	c.emit()
	go c.runImport(ctx, client, gen, limits, withStats, benches)
	return ""
}

func (c *Core) runImport(ctx context.Context, client *api.Client, gen int, limits api.ImportLimits, withStats bool, benches []string) {
	defer c.wg.Done()
	// update changes the progress, unless the account or server changed meanwhile
	update := func(change func(*Importing)) {
		c.mu.Lock()
		if gen == c.gen {
			change(&c.importing)
		}
		c.mu.Unlock()
		c.emit()
	}
	finish := func(message string) {
		update(func(p *Importing) { p.Running, p.Message = false, message })
	}

	runs, _, problem := c.collect()
	if problem != "" {
		finish(problem)
		return
	}
	// the server looks scenario names up in this list, in this order: the same order that picked each run's benchmark
	c.mu.Lock()
	var chosen []string
	if c.multi {
		for _, k := range c.data.Order(c.bench(), c.ownBenches()) {
			if slices.Contains(benches, k) {
				chosen = append(chosen, k)
			}
		}
	}
	c.mu.Unlock()
	var items []api.ImportItem
	for _, o := range runs {
		if !slices.Contains(benches, o.bench) || limits.MinDate != "" && o.run.Time.Format("2006-01-02") < limits.MinDate {
			continue
		}
		it := api.ImportItem{ExtID: o.run.ExtID, Scenario: o.run.Scenario, Score: o.run.Score, PlayedAt: o.run.PlayedAt}
		if withStats {
			it.Stats = o.run.Stats
		}
		items = append(items, it)
	}
	if len(items) == 0 {
		finish("There are no old runs to import.")
		return
	}
	update(func(p *Importing) { p.Total, p.Message = len(items), "" })

	for _, batch := range batches(items, limits) {
		var res *api.ImportResult
		var err error
		for {
			if ctx.Err() != nil {
				finish("Stopped. What was already imported stays; press Import to carry on.")
				c.pullNow()
				return
			}
			res, err = client.Import(ctx, batch, chosen)
			if e := api.AsError(err); err != nil && e.Kind == api.KindRate && e.RetryAfter <= 2*time.Minute {
				update(func(p *Importing) { p.Message = "Cherry asked the app to slow down. Carrying on shortly." })
				select {
				case <-ctx.Done():
				case <-time.After(e.RetryAfter):
				}
				continue
			}
			break
		}
		if err != nil {
			if ctx.Err() != nil {
				finish("Stopped. What was already imported stays; press Import to carry on.")
				c.pullNow()
				return
			}
			e := api.AsError(err)
			c.mu.Lock()
			if gen == c.gen && (e.Kind == api.KindKey || e.Kind == api.KindBanned || e.Kind == api.KindUpdate) {
				c.requestFailed(e)
			}
			c.mu.Unlock()
			finish("The import stopped: " + e.Message + " Pressing Import again is safe.")
			c.pullNow()
			return
		}
		n := len(batch)
		update(func(p *Importing) {
			p.Done, p.Message = p.Done+n, ""
			p.Imported, p.Duplicate, p.Skipped = p.Imported+res.Imported, p.Duplicate+res.Duplicate, p.Skipped+res.Skipped
		})
	}
	c.pullNow()
	update(func(p *Importing) {
		p.Running = false
		p.Message = fmt.Sprintf("Imported %s. %d already on Cherry, %d skipped.", plural(p.Imported, "run", "runs"), p.Duplicate, p.Skipped)
		c.o.Log.Info("import: %d imported, %d duplicate, %d skipped", p.Imported, p.Duplicate, p.Skipped)
	})
}

// stopImport needs c.mu held.
func (c *Core) stopImport() {
	if c.importStop != nil {
		c.importStop()
		c.importStop = nil
	}
}

// StopImport ends an import after the batch in flight.
func (c *Core) StopImport() string {
	c.mu.Lock()
	c.stopImport()
	c.mu.Unlock()
	return ""
}

// RemoveImported takes every imported run off Cherry. Runs logged any other way are not touched.
func (c *Core) RemoveImported() string {
	c.mu.Lock()
	msg := c.blockedReason()
	if msg == "" && c.importing.Running {
		msg = "Stop the import first."
	}
	client := c.client
	c.mu.Unlock()
	if msg != "" {
		return msg
	}
	removed, err := client.UndoImport(c.ctx)
	if err != nil {
		return "Nothing was removed: " + api.AsError(err).Message
	}
	c.pullNow()
	c.mu.Lock()
	c.importing = Importing{Message: "Removed " + plural(removed, "imported run.", "imported runs.")}
	c.mu.Unlock()
	c.emit()
	return ""
}
