package core

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"cherry-desktop/internal/api"
	"cherry-desktop/internal/config"
	"cherry-desktop/internal/queue"
	"cherry-desktop/internal/secret"
)

// tick does whatever is due: refreshing /state, expiring runs, looking for a missing folder.
func (c *Core) tick() {
	c.mu.Lock()
	now := c.o.Now()
	due := !c.stateDue.IsZero() && !now.Before(c.stateDue)
	every := now.Sub(c.stateTried) >= c.o.StateEvery
	again := (c.offline || c.wrongAddress || !c.stateOK) && now.Sub(c.stateTried) >= c.o.OfflineRetry
	if (due || every || again) && !c.refreshing && c.blockedReason() == "" && !c.stopped {
		c.refreshing, c.stateDue = true, time.Time{}
		c.wg.Add(1)
		go func() {
			defer c.wg.Done()
			c.refresh()
			c.mu.Lock()
			c.refreshing = false
			c.mu.Unlock()
			c.emit()
		}()
	}

	c.checkDayChoice()
	c.expireQueue()
	c.saveCache()
	for _, l := range c.lines {
		if l.status == stHeld && queue.Expired(l.body.PlayedAt, now) {
			l.status, l.note = stBad, "Too old to send"
		}
	}

	if c.folderGone && c.shouldWatch() && !now.Before(c.folderAt) {
		c.folderAt = now.Add(c.o.FolderRetry)
		if !c.cfg.StatsDirManual {
			c.detectFolder()
		}
		if isDir(c.cfg.StatsDir) {
			c.startWatching()
		}
	}
	c.mu.Unlock()
	c.emit()
}

// refresh calls GET /state. Only one runs at a time.
func (c *Core) refresh() {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	c.mu.Lock()
	if c.blockedReason() != "" {
		c.mu.Unlock()
		return
	}
	client, gen, tz := c.client, c.gen, c.tz()
	c.stateTried = c.o.Now()
	c.mu.Unlock()

	s, err := client.State(c.ctx, tz)

	c.mu.Lock()
	defer c.mu.Unlock()
	if gen != c.gen || c.ctx.Err() != nil {
		return
	}
	if err != nil {
		e := api.AsError(err)
		if e.Kind == api.KindNotFound {
			c.wrongAddress = true
		}
		c.requestFailed(e)
		return
	}
	c.applyState(s)
}

func older(version, minimum string) bool {
	a, b := strings.Split(version, "."), strings.Split(minimum, ".")
	for i := 0; i < 3; i++ {
		var x, y int
		if i < len(a) {
			x, _ = strconv.Atoi(a[i])
		}
		if i < len(b) {
			y, _ = strconv.Atoi(b[i])
		}
		if x != y {
			return x < y
		}
	}
	return false
}

// applyState takes in a successful /state.
func (c *Core) applyState(s *api.State) {
	now := c.o.Now()
	c.state, c.stateAt, c.stateOK = s, now, true
	c.stateTried = now

	user := s.User.Username
	c.display = s.User.DisplayName
	if user != c.user {
		c.user = user
		if key, _, err := c.vault.Get(); err == nil {
			if err := c.vault.Set(key, user); err != nil && err != secret.ErrNone {
				c.o.Log.Error("key not saved: %v", err)
			}
		}
	}
	if c.data.User != user { // another account: nothing cached belongs to it
		c.data.Clear()
		c.data.User = user
		c.data.Touch()
		c.dataRev++
	}
	c.cfg.ScenarioCache = &config.ScenarioCache{Bench: s.Bench.Key, Label: s.Bench.Label, Names: s.Scenarios, At: now}
	c.saveConfig()

	// queued runs that turn out to be on Cherry already are simply marked sent
	for _, sent := range s.Sent {
		e := c.q.Get(sent.ExtID)
		if e == nil || e.User != "" && e.User != user {
			continue
		}
		l := c.lineFor(e.Body)
		l.status, l.note, l.score, l.scenario = stSent, sent.Block, sent.Score, sent.Scenario
		if sent.Block == "Practice" {
			l.status = stPractice
		} else if sent.RunNo > 0 {
			l.note += " " + strconv.Itoa(sent.RunNo)
		}
		c.q.Remove(sent.ExtID)
	}

	c.answered()
	c.endOutage()
	if s.MinVersion != "" && older(c.o.Version, s.MinVersion) {
		c.update = s.MinVersion
		c.updateNeeded()
	}
	c.checkDayChoice()
	c.loadOpenBench(s.Bench.Key)
}

// connect checks a key with the server and keeps it if it is accepted.
func (c *Core) connect(key string) string {
	if !secret.ValidKey(key) {
		return "Cherry sent a key the app can't use."
	}
	c.mu.Lock()
	client, server, tz := c.newClient(key), c.cfg.Server, c.tz()
	c.mu.Unlock()

	s, err := client.State(c.ctx, tz)
	if err != nil {
		switch e := api.AsError(err); e.Kind {
		case api.KindOffline:
			return "Can't reach Cherry. Check your internet connection and try again."
		default:
			return e.Message
		}
	}

	c.mu.Lock()
	if server != c.cfg.Server || c.stopped {
		c.mu.Unlock()
		return "The server changed while signing in. Try again."
	}
	if err := c.vault.Set(key, s.User.Username); err != nil {
		c.o.Log.Error("key not saved: %v", err)
		c.mu.Unlock()
		return "Windows couldn't save the sign-in."
	}
	c.o.Log.Info("signed in as @%s", s.User.Username)
	c.gen++
	c.client, c.user, c.prefix = client, s.User.Username, key[:7]
	c.clearBlocks()
	if !c.cfg.StatsDirManual {
		c.detectFolder()
	}
	c.applyState(s)
	if c.watcher == nil {
		c.restartAfterFolderChange()
	}
	c.startSync()
	c.mu.Unlock()
	c.emit()
	return ""
}

// Disconnect signs this PC out. The device stays listed on the website until the player removes it there.
func (c *Core) Disconnect() string {
	c.mu.Lock()
	if err := c.vault.Delete(); err != nil {
		c.o.Log.Error("key not removed: %v", err)
		c.mu.Unlock()
		return "Windows couldn't remove the sign-in."
	}
	c.stopWatching()
	c.stopSync()
	c.stopImport()
	c.importing, c.importCap = Importing{}, nil
	c.gen++
	c.client, c.state, c.stateOK = nil, nil, false
	c.user, c.display, c.prefix, c.limits, c.scopes = "", "", "", nil, nil
	c.data.Clear()
	c.dataRev++
	// this account's finished runs leave the list; ones not sent yet stay with it
	c.lines = slices.DeleteFunc(c.lines, func(l *line) bool { return l.status != stPending && l.status != stHeld })
	c.cfg.ScenarioCache = nil
	c.saveConfig()
	c.clearBlocks()
	c.folderGone = false
	c.o.Log.Info("signed out")
	c.mu.Unlock()
	c.emit()
	return ""
}

// ---------- days and tasks ----------

// checkDayChoice goes back to Auto when a day picked by hand has gone stale.
func (c *Core) checkDayChoice() {
	if c.manualDay == "" {
		return
	}
	now := c.o.Now()
	last := c.manualAt
	if c.lastSend.After(last) {
		last = c.lastSend
	}
	today := now.In(c.o.Location)
	valid := c.manualDay == today.Format("2006-01-02") || c.manualDay == today.AddDate(0, 0, -1).Format("2006-01-02")
	if c.state != nil && len(c.state.Days.Options) == 2 {
		valid = c.manualDay == c.state.Days.Options[0].Date || c.manualDay == c.state.Days.Options[1].Date
		// a /state from before midnight must not keep an old day alive
		valid = valid && c.manualDay >= today.AddDate(0, 0, -1).Format("2006-01-02")
	}
	if now.Sub(last) > 4*time.Hour || !valid {
		c.manualDay, c.armed = "", nil
		c.tell("Back to Auto")
	}
}

// SetDay picks "auto", "today" or "yesterday". A hand pick is kept as a date.
func (c *Core) SetDay(choice string) string {
	c.mu.Lock()
	date := ""
	if choice != "auto" {
		i := 0
		if choice == "yesterday" {
			i = 1
		}
		if c.state == nil || len(c.state.Days.Options) <= i {
			c.mu.Unlock()
			return "Cherry hasn't answered yet, so only Auto is available."
		}
		date = c.state.Days.Options[i].Date
	}
	if date != c.manualDay {
		c.manualDay, c.manualAt, c.armed = date, c.o.Now(), nil
	}
	c.mu.Unlock()
	c.emit()
	return ""
}

// ArmTask sends the next run of a scenario to one task of the day's plan.
func (c *Core) ArmTask(key, scenario, label string) string {
	if key == "" || scenario == "" {
		return "Pick a task from today's plan."
	}
	c.mu.Lock()
	c.armed = &override{key: key, scenario: scenario, text: "Next " + scenario + " run goes to " + label}
	c.mu.Unlock()
	c.emit()
	return ""
}

// DisarmTask clears the override.
func (c *Core) DisarmTask() string {
	c.mu.Lock()
	c.armed = nil
	c.mu.Unlock()
	c.emit()
	return ""
}

// StartNewDay sends runs to today although last night's session is under four hours old.
func (c *Core) StartNewDay() string {
	c.mu.Lock()
	if msg := c.blockedReason(); msg != "" {
		c.mu.Unlock()
		return msg
	}
	client, gen, tz, bench := c.client, c.gen, c.tz(), c.benchOfRun()
	c.mu.Unlock()

	err := client.NewDay(c.ctx, tz, bench)

	c.mu.Lock()
	if gen != c.gen {
		c.mu.Unlock()
		return ""
	}
	if err != nil {
		e := api.AsError(err)
		c.requestFailed(e)
		c.mu.Unlock()
		c.emit()
		return "Couldn't start a new day. " + e.Message
	}
	c.answered()
	c.manualDay, c.armed = "", nil
	c.mu.Unlock()
	c.refresh()
	c.emit()
	return ""
}

// Focused refreshes when the window comes to the front, at most every 30 seconds.
func (c *Core) Focused() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if now := c.o.Now(); now.Sub(c.stateTried) > 30*time.Second {
		c.stateDue = now
	}
}
