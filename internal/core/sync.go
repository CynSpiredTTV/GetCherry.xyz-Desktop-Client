package core

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"cherry-desktop/internal/api"
	"cherry-desktop/internal/store"
)

// startSync keeps the cache in step with Cherry. It needs c.mu held.
func (c *Core) startSync() {
	c.stopSync()
	if c.client == nil || c.stopped || c.o.NoSync {
		return
	}
	ctx, cancel := context.WithCancel(c.ctx)
	c.syncCancel = cancel
	c.wg.Add(1)
	go c.syncLoop(ctx, c.client, c.gen)
}

// stopSync needs c.mu held.
func (c *Core) stopSync() {
	if c.syncCancel != nil {
		c.syncCancel()
		c.syncCancel = nil
	}
	c.syncState = ""
}

// current reports whether work started for this sign-in may still touch the state. It needs c.mu held.
func (c *Core) current(ctx context.Context, gen int) bool { return ctx.Err() == nil && gen == c.gen }

func (c *Core) setSync(ctx context.Context, gen int, state string) {
	c.mu.Lock()
	if c.current(ctx, gen) {
		c.syncState = state
	}
	c.mu.Unlock()
	c.emit()
}

// syncLoop loads once, then listens to the live stream and fetches whatever it announces. When the stream is
// not there it polls, further apart each time.
func (c *Core) syncLoop(ctx context.Context, client *api.Client, gen int) {
	defer c.wg.Done()
	wait := c.o.SyncRetry
	for ctx.Err() == nil {
		err := c.syncOnce(ctx, client, gen)
		if err == nil {
			opened := time.Now()
			c.setSync(ctx, gen, "live")
			err = client.Live(ctx, func(event string, data []byte) { c.onLive(ctx, client, gen, event, data) })
			if time.Since(opened) > time.Minute {
				wait = c.o.SyncRetry
			}
		}
		if ctx.Err() != nil {
			return
		}
		e := api.AsError(err)
		pause := wait
		c.mu.Lock()
		if c.current(ctx, gen) {
			c.syncState = "waiting"
			switch e.Kind {
			case api.KindKey, api.KindBanned, api.KindUpdate:
				c.requestFailed(e)
				c.mu.Unlock()
				c.emit()
				return // nothing more is asked until the player acts
			case api.KindRate:
				pause = e.RetryAfter
			}
		}
		c.mu.Unlock()
		c.emit()
		select {
		case <-ctx.Done():
			return
		case <-time.After(pause):
		}
		wait = min(wait*2, 2*time.Minute)
	}
}

func (c *Core) onLive(ctx context.Context, client *api.Client, gen int, event string, data []byte) {
	var d struct {
		Rev int64 `json:"rev"`
	}
	_ = json.Unmarshal(data, &d)
	switch event {
	case "hello", "change":
		c.mu.Lock()
		behind := c.current(ctx, gen) && d.Rev > c.data.Rev
		if behind && event == "change" {
			c.stateDue = c.o.Now().Add(c.o.AfterSend)
		}
		c.mu.Unlock()
		if behind {
			if err := c.pull(ctx, client, gen); err != nil {
				c.o.Log.Error("changes not fetched: %v", err)
			}
		}
	case "newday":
		c.mu.Lock()
		c.stateDue = c.o.Now()
		c.dataRev++
		c.mu.Unlock()
		c.emit()
	}
}

// syncOnce checks the key, refreshes the benchmarks when the server changed, and brings the cache up to date.
func (c *Core) syncOnce(ctx context.Context, client *api.Client, gen int) error {
	meta, err := client.Meta(ctx)
	if err != nil {
		return err
	}
	c.mu.Lock()
	if !c.current(ctx, gen) {
		c.mu.Unlock()
		return ctx.Err()
	}
	c.limits, c.scopes, c.keyID, c.importCap = meta.Limits, meta.Key.Scopes, meta.Key.ID, meta.Import
	stale := c.data.Build != meta.Build || len(c.data.Benchmarks) == 0 || len(c.data.Sequence) == 0
	full := c.data.Rev == 0 || c.data.User != meta.User.Username
	c.mu.Unlock()

	if stale {
		var b struct {
			Benches map[string]store.Bench `json:"benches"`
		}
		var raw struct {
			Benches json.RawMessage `json:"benches"`
		}
		if _, err := client.JSON(ctx, http.MethodGet, "/benchmarks", nil, nil, &raw, nil); err != nil {
			return err
		}
		if err := json.Unmarshal(raw.Benches, &b.Benches); err != nil {
			return err
		}
		c.mu.Lock()
		if c.current(ctx, gen) {
			c.data.Benchmarks, c.data.Build, c.data.Sequence = b.Benches, meta.Build, store.KeyOrder(raw.Benches)
			c.data.Docs = map[string]store.Doc{}
			c.data.ClearPlans() // set plans come with the build too
			c.plansTried = map[string]time.Time{}
			c.data.Touch()
			c.dataRev++
		}
		c.mu.Unlock()
	}
	c.probeBenches(ctx, client, gen, stale)
	if full {
		c.setSync(ctx, gen, "loading")
		if err := c.fullLoad(ctx, client, gen, meta.User.Username); err != nil {
			return err
		}
	}
	return c.pull(ctx, client, gen)
}

// fullLoad fetches everything. The rev of the first answer is where change pulling starts, so nothing that
// happens during the load is missed.
func (c *Core) fullLoad(ctx context.Context, client *api.Client, gen int, user string) error {
	c.syncMu.Lock()
	defer c.syncMu.Unlock()

	var rev int64
	note := func(r *api.Response) {
		if rev == 0 {
			rev = r.Rev
		}
	}
	runs := map[int64]store.Run{}
	cursor := ""
	for {
		q := url.Values{"bench": {"all"}}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var page struct {
			Runs []store.Run `json:"runs"`
			More bool        `json:"more"`
			Next string      `json:"next"`
		}
		res, err := client.JSON(ctx, http.MethodGet, "/runs", q, nil, &page, nil)
		if err != nil {
			return err
		}
		note(res)
		for _, r := range page.Runs {
			runs[r.ID] = r
		}
		if !page.More || page.Next == "" {
			break
		}
		cursor = page.Next
	}

	profile := map[string]json.RawMessage{}
	res, err := client.JSON(ctx, http.MethodGet, "/profile", nil, nil, &profile, nil)
	if err != nil {
		return err
	}
	note(res)

	// only the player's own benchmarks are loaded now; any other comes when it is opened
	c.mu.Lock()
	benches := slices.Clone(c.ownBenches())
	if b := c.bench(); b != "" && !slices.Contains(benches, b) {
		benches = append(benches, b)
	}
	benches = slices.DeleteFunc(benches, func(k string) bool { _, ok := c.data.Benchmarks[k]; return !ok })
	if len(benches) == 0 { // a site without a list of its own: everything, as before
		for k := range c.data.Benchmarks {
			benches = append(benches, k)
		}
		slices.Sort(benches)
	}
	c.mu.Unlock()
	plans, notes, loaded := map[string]store.Plan{}, map[string]string{}, map[string]bool{}
	for _, bench := range benches {
		var p store.Plan
		if _, err := client.JSON(ctx, http.MethodGet, "/plan/settings", url.Values{"bench": {bench}}, nil, &p, nil); err != nil {
			if api.AsError(err).Kind == api.KindBench {
				continue
			}
			return err
		}
		plans[bench], loaded[bench] = p, true
		var n struct {
			Notes []struct {
				Date string `json:"date"`
				Text string `json:"text"`
			} `json:"notes"`
		}
		if _, err := client.JSON(ctx, http.MethodGet, "/notes", url.Values{"bench": {bench}}, nil, &n, nil); err != nil {
			if k := api.AsError(err).Kind; k == api.KindScope || k == api.KindBench {
				continue
			}
			return err
		}
		for _, x := range n.Notes {
			notes[bench+"|"+x.Date] = x.Text
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.current(ctx, gen) {
		return ctx.Err()
	}
	c.data.User, c.data.Runs, c.data.Profile, c.data.Plans, c.data.Notes = user, runs, profile, plans, notes
	c.data.Loaded = loaded
	c.data.Rev = rev
	c.data.Docs = map[string]store.Doc{}
	c.data.Touch()
	c.dataRev++
	c.saveCache()
	c.o.Log.Info("loaded %d runs, rev %d", len(runs), rev)
	return nil
}

// probeBenches finds out whether the site knows more than Viscose, and reads the player's list. A site that has no
// /benches is an older one: the app then asks for nothing new and hides the new controls, as 0.1.3 did. It looks
// again whenever the site's build changes (stale).
func (c *Core) probeBenches(ctx context.Context, client *api.Client, gen int, stale bool) {
	c.mu.Lock()
	known := c.multi && c.benchList != nil
	tz := c.tz()
	c.mu.Unlock()
	if !stale && (known || !c.multi) {
		return
	}
	client.AskForAll(true)
	list, err := client.Benches(ctx, tz)
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.current(ctx, gen) {
		return
	}
	switch e := api.AsError(err); {
	case err == nil:
		c.multi, c.benchList = true, list.Benches
	case e.Kind == api.KindNotFound:
		c.multi, c.benchList = false, nil
		client.AskForAll(false)
		c.o.Log.Info("this site has no /benches: working as 0.1.3 did")
	default:
		c.o.Log.Error("benchmark list not fetched: %v", err)
	}
	c.dataRev++
}

// pull applies everything that changed since the cache's rev.
func (c *Core) pull(ctx context.Context, client *api.Client, gen int) error {
	c.syncMu.Lock()
	defer c.syncMu.Unlock()
	for {
		c.mu.Lock()
		since := c.data.Rev
		c.mu.Unlock()
		var page struct {
			Next    int64          `json:"next"`
			Rev     int64          `json:"rev"`
			More    bool           `json:"more"`
			Changes []store.Change `json:"changes"`
		}
		_, err := client.JSON(ctx, http.MethodGet, "/changes", url.Values{"since": {strconv.FormatInt(since, 10)}}, nil, &page, nil)
		if err != nil {
			if api.AsError(err).Kind == api.KindResync {
				c.mu.Lock()
				c.data.Rev = 0 // the next round loads everything again
				c.mu.Unlock()
			}
			return err
		}
		c.mu.Lock()
		if !c.current(ctx, gen) {
			c.mu.Unlock()
			return ctx.Err()
		}
		if err := c.data.Apply(page.Changes); err != nil {
			c.data.Rev = 0
			c.mu.Unlock()
			return err
		}
		if page.Next != c.data.Rev {
			c.data.Rev = page.Next
			c.data.Touch()
		}
		if len(page.Changes) > 0 {
			c.dataRev++
		}
		c.syncedAt = c.o.Now()
		c.mu.Unlock()
		c.emit()
		if !page.More {
			return nil
		}
	}
}

// pullNow fetches changes at once, after the app itself wrote something.
func (c *Core) pullNow() {
	c.mu.Lock()
	client, gen, loaded := c.client, c.gen, c.data.Rev > 0
	c.mu.Unlock()
	if client == nil || !loaded {
		return
	}
	if err := c.pull(c.ctx, client, gen); err != nil {
		c.o.Log.Error("changes not fetched: %v", err)
	}
}

// saveCache needs c.mu held.
func (c *Core) saveCache() {
	if err := c.data.Save(); err != nil {
		c.o.Log.Error("cache not saved: %v", err)
	}
}
