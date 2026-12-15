package core

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cherry-desktop/internal/config"
)

func multiSite(r *rig) { r.site.set(func() { r.site.multi = true }) }

// settled waits until the first state is in, so the run filter knows the benchmark.
func (r *rig) settled() {
	r.t.Helper()
	r.live()
	r.wait("state", func() bool { return len(r.site.find("GET", "/state")) > 0 && r.core.Snapshot().Days.Today != "" })
	time.Sleep(50 * time.Millisecond)
}

func rowFor(ui UI, id string) *Row {
	for _, list := range [][]Row{ui.Session, ui.Waiting} {
		for i := range list {
			if list[i].ID == id {
				return &list[i]
			}
		}
	}
	return nil
}

func TestEveryRequestAsksForAllBenchmarks(t *testing.T) {
	r := newRigWith(t, true, multiSite)
	r.settled()
	r.old("A Viscose", 0, 11)
	r.wait("sent", func() bool { return len(r.site.find("POST", "/run")) == 1 })
	r.site.mu.Lock()
	defer r.site.mu.Unlock()
	live := 0
	for _, c := range r.site.calls {
		if strings.HasPrefix(c.path, "/link") {
			continue
		}
		if c.header.Get("X-Cherry-Benches") != "all" {
			t.Fatalf("%s %s went without the header", c.method, c.path)
		}
		if c.path == "/live" {
			live++
		}
	}
	if live == 0 {
		t.Fatal("the live stream was never opened")
	}
	if ui := r.core.Snapshot(); !ui.Bench.Multi || ui.Bench.Title != "Viscose Medium" || ui.Bench.Family != "viscose" {
		t.Fatalf("%+v", ui.Bench)
	}
	if !strings.Contains(r.site.calls[len(r.site.calls)-1].body+r.postBody(), `"bench":"medium"`) {
		t.Fatal("a run is sent with the benchmark it was played on")
	}
}

func (r *rig) postBody() string {
	for _, c := range r.site.calls {
		if c.method == "POST" && c.path == "/run" {
			return c.body
		}
	}
	return ""
}

// With a site that has no /benches, the app is the 0.1.3 app: no header after the first look, no bench in a run.
func TestSiteWithoutBenchesWorksAsBefore(t *testing.T) {
	r := newRig(t, true)
	r.settled()
	if ui := r.core.Snapshot(); ui.Bench.Multi {
		t.Fatal("the switcher belongs to sites that have benchmarks")
	}
	if len(r.site.find("GET", "/benches")) != 1 {
		t.Fatal("the site is asked once")
	}
	r.old("A Viscose", 0, 11)
	r.wait("sent", func() bool { return len(r.site.find("POST", "/run")) == 1 })
	run := r.site.find("POST", "/run")[0]
	if run.header.Get("X-Cherry-Benches") != "" || strings.Contains(run.body, `"bench"`) {
		t.Fatalf("%v %s", run.header, run.body)
	}
	// a scenario from nowhere is quietly left out
	id := r.old("Somewhere Else", 0, 5)
	r.wait("line", func() bool { return rowFor(r.core.Snapshot(), id) != nil })
	if row := rowFor(r.core.Snapshot(), id); row.Note != "Not in Viscose Medium, not sent" || len(row.Actions) != 0 {
		t.Fatalf("%+v", row)
	}
}

// A run from another benchmark is not sent; the player can switch and send it. Nothing switches by itself.
func TestRunFromAnotherBenchmarkOffersToSwitch(t *testing.T) {
	r := newRigWith(t, true, multiSite)
	r.settled()
	id := r.old("Voltaic One", 0, 15)
	r.wait("line", func() bool { return rowFor(r.core.Snapshot(), id) != nil })
	row := rowFor(r.core.Snapshot(), id)
	if row.Note != "From Voltaic Novice, not sent" || len(row.Actions) != 1 || row.Actions[0].Label != "Switch to Voltaic Novice and send" || row.Actions[0].Method != "SwitchAndSend" {
		t.Fatalf("%+v", row)
	}
	time.Sleep(100 * time.Millisecond)
	if len(r.site.find("POST", "/run")) != 0 || len(r.site.find("POST", "/bench")) != 0 {
		t.Fatal("nothing is sent or switched without asking")
	}
	if msg := r.core.SwitchAndSend(id); msg != "" {
		t.Fatal(msg)
	}
	r.wait("sent", func() bool { return len(r.site.find("POST", "/run")) == 1 })
	if body := r.site.find("POST", "/bench")[0].body; body != `{"bench":"voltaic_novice"}` {
		t.Fatal(body)
	}
	if body := r.site.find("POST", "/run")[0].body; !strings.Contains(body, `"bench":"voltaic_novice"`) || !strings.Contains(body, `"scenario":"Voltaic One"`) {
		t.Fatal(body)
	}
	if ui := r.core.Snapshot(); ui.Bench.Key != "voltaic_novice" || ui.Bench.Title != "Voltaic Novice" {
		t.Fatalf("%+v", ui.Bench)
	}
	// the new benchmark's set plans were fetched when it was opened
	if len(r.site.find("GET", "/benchmarks/voltaic_novice/plans")) == 0 {
		t.Fatal("set plans are fetched on opening a benchmark that has them")
	}
}

// A run waiting to be sent goes to the benchmark it was played on, even if the player switches in between.
func TestHeldRunKeepsItsBenchmark(t *testing.T) {
	r := newRigWith(t, true, multiSite)
	r.core.SetMode(config.ModeHotkey)
	r.settled()
	id := r.old("A Viscose", 0, 11)
	r.wait("held", func() bool { row := rowFor(r.core.Snapshot(), id); return row != nil && row.Tone == "waiting" })
	if msg := r.core.SetBench("voltaic_novice"); msg != "" {
		t.Fatal(msg)
	}
	r.core.SendNow(id)
	r.wait("sent", func() bool { return len(r.site.find("POST", "/run")) == 1 })
	if body := r.site.find("POST", "/run")[0].body; !strings.Contains(body, `"bench":"medium"`) {
		t.Fatalf("it was played on Viscose Medium: %s", body)
	}
}

// 0.1.3 left a cache without a version and a queue with a run in it. The new app fetches everything once,
// keeps the run, and sends it as 0.1.3 would have.
func TestUpgradeFromTheOldCacheKeepsTheQueue(t *testing.T) {
	r := newRigWith(t, true, func(r *rig) {
		multiSite(r)
		host := strings.NewReplacer(":", "_").Replace(mustHost(r.site.url))
		cache := `{"user":"tester","rev":3,"build":"b1","benchmarks":{"medium":{"label":"Medium","scenarios":[]}},"runs":{"1":{"id":1,"bench":"medium","date":"2026-01-02","scenario_id":"medium/a","scenario":"A Viscose","block":"Practice","run_no":1,"score":10,"ts":1001,"src":"site"}}}`
		when := time.Now().Add(-time.Minute).Format(time.RFC3339)
		queued := fmt.Sprintf(`[{"ext_id":"old-run","body":{"scenario":"A Viscose","score":7,"played_at":%q,"ext_id":"old-run","day":"auto"},"file":"old-run","added_at":%q,"next_at":%q,"user":"tester"}]`,
			when, when, when)
		for name, data := range map[string]string{"cache-" + host + ".json": cache, "queue-" + host + ".json": queued} {
			if err := os.WriteFile(filepath.Join(r.data, name), []byte(data), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	})
	r.settled()
	r.wait("sent", func() bool { return len(r.site.find("POST", "/run")) == 1 })
	if body := r.site.find("POST", "/run")[0].body; !strings.Contains(body, `"ext_id":"old-run"`) || strings.Contains(body, `"bench"`) {
		t.Fatalf("a run queued by the old version is sent as before: %s", body)
	}
	if len(r.site.find("GET", "/runs")) == 0 {
		t.Fatal("the account is loaded once more after the update")
	}
	if p := r.core.Runs(Filter{}); p.Total != 3 {
		t.Fatalf("%+v", p)
	}
	if key, _, _ := r.store.Get(); key != testKey {
		t.Fatal("the key stays")
	}
}

func mustHost(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	return u.Host
}
