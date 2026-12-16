package core

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"cherry-desktop/internal/api"
	"cherry-desktop/internal/config"
	"cherry-desktop/internal/hotkey"
	"cherry-desktop/internal/logx"
	"cherry-desktop/internal/secret"
	"cherry-desktop/internal/steam"
	"cherry-desktop/internal/watch"
)

const testKey = "cd_ABCDEFGHIJKLMNOPQRSTUVWXYZ012345"

type call struct {
	method, path, body string
	header             http.Header
}

// fake is enough of the site to drive the core.
type fake struct {
	mu       sync.Mutex
	url      string
	rev      int64
	runs     []map[string]any
	changes  []map[string]any // each with a seq
	calls    []call
	approved bool
	down     bool
	revoked  bool
	push     chan string // events for the live stream
	imported []api.ImportItem
	names    []string   // the benchmark's scenarios, when not just "A Viscose"
	plan     func() any // a day's plan that moves, for Play Auto
	opened   []string   // links the app asked to open

	// a site that knows more than Viscose: /benches, /bench, set plans. Off, it answers 404 to them as a 0.1.3 site did.
	multi      bool
	stateBench string // the benchmark the account is on, "medium" when empty
}

func (f *fake) run(id int, date, name string, score float64, src string) map[string]any {
	return map[string]any{"id": id, "bench": "medium", "date": date, "scenario_id": "medium/a", "scenario": name, "block": "Practice", "run_no": id, "score": score, "ts": 1000 + id, "src": src}
}

// change records something that happened on the server and announces it.
func (f *fake) change(c map[string]any) {
	f.mu.Lock()
	f.rev++
	c["seq"] = f.rev
	f.changes = append(f.changes, c)
	rev := f.rev
	f.mu.Unlock()
	select {
	case f.push <- fmt.Sprintf("event: change\ndata: {\"rev\":%d}\n\n", rev):
	default:
	}
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/app/v1")
	body, _ := io.ReadAll(r.Body)
	reply := func(status int, v any) {
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(v)
	}
	f.mu.Lock()
	f.calls = append(f.calls, call{r.Method, path, string(body), r.Header.Clone()})
	down, revoked, rev := f.down, f.revoked, f.rev
	f.mu.Unlock()
	if down {
		w.WriteHeader(502)
		return
	}
	switch path {
	case "/link/start":
		reply(200, map[string]any{"device_code": "dc", "user_code": "ABCD-EFGH", "verification_uri_complete": "https://evil.example/link", "interval": 1})
		return
	case "/link/poll":
		f.mu.Lock()
		defer f.mu.Unlock()
		if !f.approved {
			reply(202, map[string]any{"status": "pending"})
			return
		}
		reply(200, map[string]any{"key": testKey})
		return
	}
	if r.Header.Get("Authorization") != "Bearer "+testKey || revoked {
		reply(401, map[string]any{"code": "key", "error": "no"})
		return
	}
	w.Header().Set("X-Cherry-Rev", strconv.FormatInt(rev, 10))
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	f.mu.Lock()
	plan, names, multi, benchKey := f.plan, f.names, f.multi, f.stateBench
	f.mu.Unlock()
	if benchKey == "" {
		benchKey = "medium"
	}
	if names == nil && benchKey == "voltaic_novice" {
		names = []string{"Voltaic One"}
	}
	if names == nil {
		names = []string{"A Viscose"}
	}
	if plan != nil && r.Method+" "+path == "GET /plan" {
		reply(200, plan())
		return
	}
	if plan != nil && r.Method+" "+path == "POST /run" {
		var b api.RunBody
		json.Unmarshal(body, &b)
		reply(201, map[string]any{"ok": true, "label": "Warm-up 1/2", "scenario": b.Scenario, "score": b.Score})
		return
	}
	switch r.Method + " " + path {
	case "GET /state":
		day := func(d string) map[string]any { return map[string]any{"date": d, "done": 1, "total": 5} }
		reply(200, map[string]any{"user": map[string]any{"username": "tester"}, "bench": map[string]any{"key": benchKey, "label": map[string]string{"medium": "Medium", "voltaic_novice": "Novice"}[benchKey], "title": map[string]string{"medium": "Viscose Medium", "voltaic_novice": "Voltaic Novice"}[benchKey]},
			"scenarios": names, "days": map[string]any{"real": today, "active": today, "options": []any{day(today), day(yesterday)}}})
	case "GET /meta":
		reply(200, map[string]any{"build": "b1", "user": map[string]any{"username": "tester"}, "key": map[string]any{"id": 5, "scopes": []string{"app", "read"}}, "rev": rev,
			"import": map[string]any{"max_items": 2, "body_bytes": 524288}})
	case "GET /benchmarks":
		benches := map[string]any{"medium": map[string]any{"label": "Medium", "scenarios": []any{map[string]any{"id": "medium/a", "name": "A Viscose"}}}}
		if multi {
			benches["voltaic_novice"] = map[string]any{"label": "Novice", "family": "voltaic", "familyLabel": "Voltaic", "familyOrder": 2,
				"ranks": []string{"Bronze", "Silver"}, "colors": []string{"#000", "#111", "#222"},
				"planList":  []any{map[string]any{"key": "vdim_adept", "label": "VDIM Adept"}},
				"scenarios": []any{map[string]any{"id": "v/a", "name": "Voltaic One", "category": "Click", "subcategory": "Click", "thresholds": []float64{10, 20}, "sort": 1}}}
		}
		reply(200, map[string]any{"benches": benches})
	case "GET /benches":
		if !multi {
			reply(404, map[string]any{"code": "not_found", "error": "?"})
			return
		}
		reply(200, map[string]any{"bench": benchKey, "rev": rev, "benches": []any{
			map[string]any{"key": "medium", "label": "Medium", "title": "Viscose Medium", "family": "viscose", "family_label": "Viscose", "listed": true, "plans": []any{}, "plan": "cherry"},
			map[string]any{"key": "voltaic_novice", "label": "Novice", "title": "Voltaic Novice", "family": "voltaic", "family_label": "Voltaic", "listed": true, "plans": []any{map[string]any{"key": "vdim_adept", "label": "VDIM Adept"}}, "plan": "cherry"},
		}})
	case "POST /bench":
		var b struct {
			Bench string `json:"bench"`
		}
		json.Unmarshal(body, &b)
		f.mu.Lock()
		f.stateBench = b.Bench
		f.mu.Unlock()
		reply(200, map[string]any{"ok": true, "bench": b.Bench, "rev": rev})
	case "POST /plan/swap":
		var b struct{ Bench, Date, To string }
		json.Unmarshal(body, &b)
		reply(200, map[string]any{"ok": true, "bench": b.Bench, "date": b.Date, "plan": b.To, "matched": 2, "kept": 1, "moved": 0, "rev": rev})
	case "GET /benchmarks/voltaic_novice/plans":
		reply(200, map[string]any{"bench": "voltaic_novice", "plans": []any{map[string]any{"key": "vdim_adept", "label": "VDIM Adept", "routines": []any{map[string]any{"key": "C1", "name": "Click one"}, map[string]any{"key": "C2", "name": "Click two"}}}}, "extras": []any{map[string]any{"id": "x/1", "name": "Voltaic Practice"}}})
	case "GET /runs":
		f.mu.Lock()
		defer f.mu.Unlock()
		start, _ := strconv.Atoi(r.URL.Query().Get("cursor"))
		end := min(start+2, len(f.runs)) // small pages
		reply(200, map[string]any{"runs": f.runs[start:end], "more": end < len(f.runs), "next": strconv.Itoa(end)})
	case "GET /profile":
		reply(200, map[string]any{"username": "tester", "bench": "medium", "profile": map[string]any{"display_name": "T"}})
	case "GET /plan/settings":
		reply(200, map[string]any{"settings": map[string]any{"time": map[string]int{"2026-01-01": 30}}, "focus": map[string]any{}, "practice": map[string]any{}})
	case "GET /notes":
		reply(200, map[string]any{"notes": []any{map[string]any{"date": today, "text": "hello"}}})
	case "GET /changes":
		f.mu.Lock()
		defer f.mu.Unlock()
		since, _ := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
		list := []map[string]any{}
		for _, c := range f.changes {
			if c["seq"].(int64) > since {
				list = append(list, c)
			}
		}
		reply(200, map[string]any{"changes": list, "next": f.rev, "rev": f.rev, "more": false})
	case "GET /plan":
		if r.Header.Get("If-None-Match") == `"p"` {
			w.WriteHeader(304)
			return
		}
		w.Header().Set("ETag", `"p"`)
		reply(200, map[string]any{"date": today, "total": 5})
	case "GET /live":
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "event: hello\ndata: {\"rev\":%d}\n\n", rev)
		w.(http.Flusher).Flush()
		for {
			select {
			case <-r.Context().Done():
				return
			case e := <-f.push:
				fmt.Fprint(w, e)
				w.(http.Flusher).Flush()
			}
		}
	case "POST /run":
		reply(201, map[string]any{"ok": true, "label": "Practice", "practice": true, "scenario": "A Viscose", "score": 1})
	case "POST /runs/import":
		var b struct {
			Runs []api.ImportItem `json:"runs"`
		}
		json.Unmarshal(body, &b)
		f.mu.Lock()
		f.imported = append(f.imported, b.Runs...)
		f.mu.Unlock()
		reply(200, map[string]any{"ok": true, "imported": len(b.Runs)})
	case "DELETE /runs/import":
		reply(200, map[string]any{"ok": true, "removed": 3})
	case "POST /runs", "PUT /notes", "PUT /plan", "PUT /profile", "PATCH /runs/1", "DELETE /runs/1":
		reply(200, map[string]any{"ok": true})
	default:
		reply(404, map[string]any{"code": "not_found", "error": "?"})
	}
}

func (f *fake) set(change func()) { f.mu.Lock(); change(); f.mu.Unlock() }

// find returns the calls to one route.
func (f *fake) find(method, path string) []call {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []call
	for _, c := range f.calls {
		if c.method == method && c.path == path {
			out = append(out, c)
		}
	}
	return out
}

type quiet struct{}

func (quiet) Sound(string) {}
func (quiet) Toast(string) {}

type noKeys struct{}

func (noKeys) Register(hotkey.Combo, func()) error { return nil }
func (noKeys) Unregister()                         {}

type rig struct {
	t           *testing.T
	core        *Core
	site        *fake
	store       *secret.Memory
	stats, data string
	n           int
}

func newRig(t *testing.T, signedIn bool) *rig { return newRigWith(t, signedIn, nil) }

// newRigWith lets a test set things up (the site, files in the data folder) before the core starts.
func newRigWith(t *testing.T, signedIn bool, setup func(*rig)) *rig {
	t.Helper()
	site := &fake{rev: 3, approved: false, push: make(chan string, 8)}
	site.runs = []map[string]any{site.run(1, "2026-01-02", "A Viscose", 10, "site"), site.run(2, "2026-01-03", "A Viscose", 20, "app"), site.run(3, "2026-01-04", "A Viscose", 30, "import")}
	server := httptest.NewServer(site)
	site.url = server.URL
	r := &rig{t: t, site: site, store: &secret.Memory{}, stats: t.TempDir(), data: t.TempDir()}
	cfg := config.Default()
	cfg.Server, cfg.StatsDir, cfg.StatsDirManual = server.URL, r.stats, true
	if err := config.Save(filepath.Join(r.data, "config.json"), cfg); err != nil {
		t.Fatal(err)
	}
	if signedIn {
		r.store.Set(testKey, "tester")
	}
	t.Cleanup(func() { server.CloseClientConnections(); server.Close() })
	if setup != nil {
		setup(r)
	}
	r.start()
	return r
}

func (r *rig) start() {
	log, err := logx.Open(r.data)
	if err != nil {
		r.t.Fatal(err)
	}
	c := New(Options{
		DataDir: r.data, Version: "0.1.0", Log: log,
		Secret: func(string) secret.Store { return r.store }, Notify: quiet{}, Hotkey: noKeys{},
		SteamEnv: func() steam.Env { return steam.Env{} },
		Launch: func(link string) error {
			r.site.set(func() { r.site.opened = append(r.site.opened, link) })
			return nil
		},
		AutoDelay: 30 * time.Millisecond,
		Watch:     watch.Options{Debounce: 20 * time.Millisecond, Rescan: 100 * time.Millisecond, Wait: 20 * time.Millisecond},
		Gap:       20 * time.Millisecond, Tick: 10 * time.Millisecond, AfterSend: 20 * time.Millisecond,
		OfflineRetry: 100 * time.Millisecond, SyncRetry: 50 * time.Millisecond, LinkInterval: 20 * time.Millisecond,
	})
	c.Start()
	r.core = c
	r.t.Cleanup(func() { c.Stop(); log.Close() })
}

func (r *rig) wait(what string, ok func() bool) {
	r.t.Helper()
	for end := time.Now().Add(4 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if ok() {
			return
		}
	}
	ui, _ := json.Marshal(r.core.Snapshot())
	r.t.Fatalf("timed out waiting for %s\n%s", what, ui)
}

func (r *rig) live() {
	r.t.Helper()
	r.wait("live", func() bool { return r.core.Snapshot().Sync.State == "live" })
}

// old writes a stats file for a run played some time ago.
func (r *rig) old(name string, ago time.Duration, score float64) string {
	r.t.Helper()
	r.n++
	stamp := time.Now().Add(-ago).Add(time.Duration(r.n) * time.Second).Format("2006.01.02-15.04.05")
	body := fmt.Sprintf("Weapon,Shots,Hits,Damage Done,Damage Possible\r\nx,10,5,5,10\r\n\r\nScore:,%v\r\nScenario:,%s\r\n", score, name)
	if err := os.WriteFile(filepath.Join(r.stats, name+" - Challenge - "+stamp+" Stats.csv"), []byte(body), 0o600); err != nil {
		r.t.Fatal(err)
	}
	return name + "|" + stamp
}

func TestSignInWithCodeAndLoad(t *testing.T) {
	r := newRig(t, false)
	if ui := r.core.Snapshot(); ui.SignedIn {
		t.Fatal("not signed in yet")
	}
	url, problem := r.core.StartLink()
	if problem != "" {
		t.Fatal(problem)
	}
	// a link to anywhere but the configured server is replaced
	if url != r.site.url+"/link?code=ABCD-EFGH" || r.core.ApproveURL() != url || r.core.Snapshot().Link.Code != "ABCD-EFGH" {
		t.Fatal(url)
	}
	start := r.site.find("POST", "/link/start")[0]
	if start.header.Get("Authorization") != "" || !strings.Contains(start.body, `"name":"Cherry desktop"`) {
		t.Fatal(start.body)
	}
	r.site.set(func() { r.site.approved = true })
	r.wait("signed in", func() bool { return r.core.Snapshot().SignedIn })
	r.live()
	if p := r.core.Runs(Filter{}); p.Total != 3 || p.Runs[0].ID != 3 {
		t.Fatalf("%+v", p)
	}
	ui := r.core.Snapshot()
	if ui.User.Username != "tester" || ui.Bench.Label != "Medium" || ui.Imported != 1 || ui.Link != nil {
		t.Fatalf("%+v", ui)
	}
	if key, _, _ := r.store.Get(); key != testKey {
		t.Fatal("key not stored")
	}
	entries, _ := os.ReadDir(r.data)
	for _, e := range entries {
		data, _ := os.ReadFile(filepath.Join(r.data, e.Name()))
		if strings.Contains(string(data), testKey) {
			t.Fatal("key found in", e.Name())
		}
	}

	r.core.Disconnect()
	if key, _, err := r.store.Get(); err == nil || key != "" {
		t.Fatal("key kept")
	}
	if p := r.core.Runs(Filter{}); p.Total != 0 || r.core.Snapshot().SignedIn {
		t.Fatal("data kept after signing out")
	}
}

func TestLiveChangesAndOffline(t *testing.T) {
	r := newRig(t, true)
	r.live()
	before := r.core.Snapshot().DataRev
	r.site.change(map[string]any{"kind": "run", "op": "put", "id": 4, "bench": "medium", "data": r.site.run(4, "2026-01-05", "A Viscose", 40, "site")})
	r.wait("new run", func() bool { return r.core.Runs(Filter{}).Total == 4 })
	r.site.change(map[string]any{"kind": "run", "op": "del", "id": 1, "bench": "medium"})
	r.wait("deleted", func() bool { return r.core.Runs(Filter{}).Total == 3 })
	if r.core.Snapshot().DataRev <= before {
		t.Fatal("screens are told to reload")
	}
	if p := r.core.Runs(Filter{Query: "visc", From: "2026-01-04", Limit: 1}); p.Total != 2 || len(p.Runs) != 1 {
		t.Fatalf("%+v", p)
	}
	if d := r.core.Plan(""); d.Stale || d.Body == nil {
		t.Fatalf("%+v", d)
	}
	if d := r.core.Plan(""); d.Stale || d.Body == nil || r.site.find("GET", "/plan")[1].header.Get("If-None-Match") != `"p"` {
		t.Fatal("conditional read")
	}

	// restart with the server gone: history, notes and the last plan are still there
	r.core.Stop()
	r.site.set(func() { r.site.down = true })
	r.start()
	if r.core.Runs(Filter{}).Total != 3 || r.core.Note(time.Now().Format("2006-01-02")) != "hello" {
		t.Fatal("cache lost")
	}
	if d := r.core.Plan(""); !d.Stale || d.Body == nil || d.Error == "" {
		t.Fatalf("%+v", d)
	}
}

func TestWrites(t *testing.T) {
	r := newRig(t, true)
	r.live()
	r.wait("state", func() bool { return len(r.core.Snapshot().Days.Today) > 0 && len(r.site.find("GET", "/state")) > 0 })
	if msg := r.core.EditRun(1, 99); msg != "" {
		t.Fatal(msg)
	}
	patch := r.site.find("PATCH", "/runs/1")[0]
	if patch.header.Get("If-Match") != `"3"` || patch.header.Get("Idempotency-Key") == "" || patch.body != `{"score":99}` {
		t.Fatal(patch.header, patch.body)
	}
	// a typed run takes the next free place, never one that holds a run
	if msg := r.core.AddRun(NewRun{Bench: "medium", Date: "2026-01-02", ScenarioID: "medium/a", Score: 5}); msg != "" {
		t.Fatal(msg)
	}
	if body := r.site.find("POST", "/runs")[0].body; !strings.Contains(body, `"run_no":2`) || !strings.Contains(body, `"block":"Practice"`) {
		t.Fatal(body)
	}
	if msg := r.core.SaveNote(time.Now().Format("2006-01-02"), "hello"); msg != "" || len(r.site.find("PUT", "/notes")) != 0 {
		t.Fatal("an unchanged note is not written")
	}
	// the other days' training times are kept
	if msg := r.core.SetTime("2026-01-05", 60); msg != "" {
		t.Fatal(msg)
	}
	if body := r.site.find("PUT", "/plan")[0].body; !strings.Contains(body, `"2026-01-01":30`) || !strings.Contains(body, `"2026-01-05":60`) {
		t.Fatal(body)
	}
}

func TestRunsCarryStats(t *testing.T) {
	r := newRig(t, true)
	r.live()
	r.wait("state", func() bool { return len(r.site.find("GET", "/state")) > 0 })
	time.Sleep(50 * time.Millisecond)
	r.old("A Viscose", 0, 11)
	r.wait("sent", func() bool { return len(r.site.find("POST", "/run")) == 1 })
	if body := r.site.find("POST", "/run")[0].body; !strings.Contains(body, `"accuracy":50`) {
		t.Fatal(body)
	}
	r.core.SetSendStats(false)
	r.old("A Viscose", -time.Second*30, 12)
	r.wait("sent", func() bool { return len(r.site.find("POST", "/run")) == 2 })
	if body := r.site.find("POST", "/run")[1].body; strings.Contains(body, "stats") {
		t.Fatal(body)
	}
}

// After the app sends a run, the cache holds it straight away rather than waiting for the live change event.
func TestSentRunReachesCache(t *testing.T) {
	r := newRig(t, true)
	r.live()
	r.wait("state", func() bool { return len(r.site.find("GET", "/state")) > 0 })
	before := len(r.site.find("GET", "/changes"))
	// the server adds the run as a change, but nothing is pushed on the live stream here
	r.site.set(func() {
		r.site.rev++
		r.site.changes = append(r.site.changes, map[string]any{"seq": r.site.rev, "kind": "run", "op": "put", "id": 4, "bench": "medium", "data": r.site.run(4, "2026-01-05", "A Viscose", 40, "app")})
	})
	r.old("A Viscose", 0, 11)
	r.wait("sent and pulled", func() bool { return len(r.site.find("GET", "/changes")) > before && r.core.Runs(Filter{}).Total == 4 })
}

func TestImportOldRuns(t *testing.T) {
	r := newRigWith(t, true, multiSite)
	ids := []string{
		r.old("A Viscose", 72*time.Hour, 1), r.old("a viscose", 48*time.Hour, 2),
		r.old("A Viscose", 24*time.Hour, 3), r.old("A Viscose", 2*time.Hour, 4), r.old("A Viscose", time.Hour, 5),
	}
	r.old("1wall6targets", time.Hour, 6)
	r.live()
	scan := r.core.ScanOld()
	if !scan.Supported || scan.Total != 5 || scan.New != 5 || len(scan.Benches) != 1 || scan.Benches[0].Label != "Viscose Medium" {
		t.Fatalf("%+v", scan)
	}
	if len(r.site.find("POST", "/runs/import")) != 0 {
		t.Fatal("scanning sends nothing")
	}
	if msg := r.core.StartImport([]string{"medium"}); msg != "" {
		t.Fatal(msg)
	}
	r.wait("done", func() bool { p := r.core.Snapshot().Import; return !p.Running && p.Done == 5 })
	if p := r.core.Snapshot().Import; p.Imported != 5 || !strings.HasPrefix(p.Message, "Imported 5 runs.") {
		t.Fatalf("%+v", p)
	}
	if body := r.site.find("POST", "/runs/import")[0].body; !strings.Contains(body, `"benches":["medium"]`) {
		t.Fatal("the chosen benchmarks go with the import:", body)
	}
	if n := len(r.site.find("POST", "/runs/import")); n != 3 {
		t.Fatal("batches of 2:", n)
	}
	sent := map[string]bool{}
	for _, it := range r.site.imported {
		sent[it.ExtID] = it.Stats["accuracy"] == 50 && it.PlayedAt != ""
	}
	for _, id := range ids[2:] {
		if !sent[id] {
			t.Fatal("missing", id, r.site.imported)
		}
	}
	if msg := r.core.RemoveImported(); msg != "" || r.core.Snapshot().Import.Message != "Removed 3 imported runs." {
		t.Fatal(msg, r.core.Snapshot().Import)
	}
}

func TestBatches(t *testing.T) {
	items := make([]api.ImportItem, 1200)
	for i := range items {
		items[i] = api.ImportItem{ExtID: fmt.Sprintf("x|%d", i), Scenario: "A", Score: 1, PlayedAt: "2026-01-01T00:00:00Z"}
	}
	got := batches(items, api.ImportLimits{MaxItems: 500, BodyBytes: 524288})
	if len(got) != 3 || len(got[0]) != 500 || len(got[2]) != 200 {
		t.Fatal(len(got))
	}
	small := batches(items, api.ImportLimits{MaxItems: 500, BodyBytes: 5000})
	total := 0
	for _, b := range small {
		data, _ := json.Marshal(map[string]any{"runs": b})
		if len(data) > 5000 {
			t.Fatal("too big", len(data))
		}
		total += len(b)
	}
	if total != 1200 {
		t.Fatal(total)
	}
}

func TestSignedOutByServer(t *testing.T) {
	r := newRig(t, true)
	r.live()
	r.site.set(func() { r.site.revoked = true })
	r.core.EditRun(1, 5)
	r.wait("signed out", func() bool { return !r.core.Snapshot().SignedIn })
	n := len(r.site.find("GET", "/meta"))
	time.Sleep(200 * time.Millisecond)
	if len(r.site.find("GET", "/meta")) != n {
		t.Fatal("must not keep asking with a dead key")
	}
}
