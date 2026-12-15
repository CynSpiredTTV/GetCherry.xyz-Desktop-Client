package core

// Play opens a task in KovaaK's. Play Auto keeps doing that: when the score of the scenario it opened is on
// Cherry, it opens the next run of the session, until nothing is left or the player stops it. It lives here and
// not in the window because the window is usually behind the game.

import (
	"encoding/json"
	"strings"
	"time"

	"cherry-desktop/internal/steam"
)

const (
	autoLate  = 3 * time.Minute // a score that sends later than this must not launch anything by surprise
	autoTries = 3               // at getting the plan that includes the new score
)

type autoPlay struct {
	seq         int    // identifies this start, so a load already on its way can tell it is no longer wanted
	bench, plan string // what it was started on: if the player switches either, it stops
	extras      bool   // started with only optional runs left, so those are what it plays
	id          string // the scenario it is waiting for
	name        string
	since       time.Time // when that was opened: older scores don't move it on
	loading     bool      // the score is in and the next one is about to open
}

// AutoView is what the window shows while Play Auto is on.
type AutoView struct {
	Scenario string `json:"scenario"`
	Loading  bool   `json:"loading"`
}

type autoTask struct {
	Key        string `json:"key"`
	Block      string `json:"block"`
	ScenarioID string `json:"scenario_id"`
	Scenario   string `json:"scenario"`
	Optional   bool   `json:"optional"`
	Cut        bool   `json:"cut"` // left out to fit the player's time
	Done       bool   `json:"done"`
	Logged     []struct {
		RunNo int `json:"run_no"`
	} `json:"logged"`
}

// autoDoc is the part of the plan that says what to play next. Order is the site's own playing order.
type autoDoc struct {
	Bench string `json:"bench"`
	Plan  string `json:"plan"`
	// Rotate keeps the site's order, which takes a group of scenarios one run at a time in turn. Off, every run of a
	// scenario is played before the next one.
	Rotate bool       `json:"-"`
	Tasks  []autoTask `json:"tasks"`
	Order  []struct {
		Key   string `json:"key"`
		RunNo int    `json:"run_no"`
	} `json:"order"`
}

// playOrder is the order runs are played in: the site's, or with each scenario's runs together, scenarios in the order
// the site first reaches them.
func (p autoDoc) playOrder() []struct {
	Key   string `json:"key"`
	RunNo int    `json:"run_no"`
} {
	if p.Rotate {
		return p.Order
	}
	var keys []string
	by := map[string][]int{}
	for _, o := range p.Order {
		if _, ok := by[o.Key]; !ok {
			keys = append(keys, o.Key)
		}
		by[o.Key] = append(by[o.Key], o.RunNo)
	}
	out := make([]struct {
		Key   string `json:"key"`
		RunNo int    `json:"run_no"`
	}, 0, len(p.Order))
	for _, k := range keys {
		for _, n := range by[k] {
			out = append(out, struct {
				Key   string `json:"key"`
				RunNo int    `json:"run_no"`
			}{k, n})
		}
	}
	return out
}

// pick is the task of the first run still to play, among the required tasks or the optional ones.
func (p autoDoc) pick(extras bool) (autoTask, bool) {
	tasks := map[string]autoTask{}
	for _, t := range p.Tasks {
		tasks[t.Key] = t
	}
next:
	for _, o := range p.playOrder() {
		t, ok := tasks[o.Key]
		if !ok || t.Done || t.Cut || t.Optional != extras || t.Block == "Kept" {
			continue
		}
		for _, r := range t.Logged {
			if r.RunNo == o.RunNo {
				continue next
			}
		}
		return t, true
	}
	return autoTask{}, false
}

// autoPlan is the plan of the day new runs go to, straight from Cherry: a kept copy would miss the last score.
func (c *Core) autoPlan(date string) (autoDoc, string) {
	var p autoDoc
	d := c.Plan(date)
	if d.Body == nil || d.Stale {
		return p, "Couldn't get your plan from Cherry."
	}
	data, err := json.Marshal(d.Body)
	if err == nil {
		err = json.Unmarshal(data, &p)
	}
	if err != nil {
		c.o.Log.Error("plan not understood: %v", err)
		return p, "Couldn't read your plan."
	}
	c.mu.Lock()
	p.Rotate = c.cfg.AutoRotate
	c.mu.Unlock()
	return p, ""
}

// open has Steam open KovaaK's on a scenario.
func (c *Core) open(name string) string {
	link := steam.ScenarioURL(name)
	if err := c.o.Launch(link); err != nil {
		c.o.Log.Error("open %s: %v", link, err)
		return "Steam didn't open. Is it installed?"
	}
	return ""
}

// Play opens a benchmark scenario. It takes an id, so only known scenarios can be opened. With Play Auto on, it
// carries on from this one.
func (c *Core) Play(scenarioID string) string {
	name := c.ScenarioName(scenarioID)
	if name == "" {
		return "That scenario isn't in the benchmarks."
	}
	if msg := c.open(name); msg != "" {
		return msg
	}
	c.mu.Lock()
	if a := c.auto; a != nil {
		c.autoSeq++
		c.auto = &autoPlay{seq: c.autoSeq, extras: a.extras, id: scenarioID, name: name, since: c.o.Now()}
	}
	c.mu.Unlock()
	c.emit()
	return ""
}

// StartAuto opens the next run of the session and keeps going from there.
func (c *Core) StartAuto() string {
	c.mu.Lock()
	msg := c.blockedReason()
	switch {
	case msg != "":
	case c.paused:
		msg = "Resume watching first, so your scores are picked up."
	case c.folderGone:
		msg = "The stats folder isn't found, so your scores can't be picked up."
	}
	date := c.days().Target
	c.mu.Unlock()
	if msg != "" {
		return msg
	}

	plan, msg := c.autoPlan(date)
	if msg != "" {
		return msg
	}
	task, ok := plan.pick(false)
	extras := !ok
	if extras {
		task, ok = plan.pick(true)
	}
	if !ok {
		return "Nothing is left to play in this session."
	}
	if msg := c.open(task.Scenario); msg != "" {
		return msg
	}
	c.mu.Lock()
	c.autoSeq++
	c.auto = &autoPlay{seq: c.autoSeq, extras: extras, id: task.ScenarioID, name: task.Scenario, since: c.o.Now(), bench: plan.Bench, plan: plan.Plan}
	c.o.Log.Info("play auto on")
	c.mu.Unlock()
	c.emit()
	return ""
}

// StopAuto turns Play Auto off. The game is left as it is.
func (c *Core) StopAuto() string {
	c.mu.Lock()
	if c.auto != nil {
		c.auto = nil
		c.o.Log.Info("play auto off")
	}
	c.mu.Unlock()
	c.emit()
	return ""
}

// endAuto turns Play Auto off and says why. c.mu is held.
func (c *Core) endAuto(why string) {
	c.auto = nil
	c.o.Log.Info("%s", why)
	c.tell(why)
	c.toast(why)
}

func (c *Core) autoWants(scenario string) bool {
	return c.auto != nil && !c.auto.loading && strings.EqualFold(strings.TrimSpace(c.auto.name), strings.TrimSpace(scenario))
}

// autoScored moves on when the score it was waiting for has reached Cherry. c.mu is held.
func (c *Core) autoScored(l *line) {
	// a stats file is stamped to the second, hence the slack
	if c.stopped || !c.autoWants(l.scenario) || l.at.Before(c.auto.since.Add(-2*time.Second)) {
		return
	}
	if c.o.Now().Sub(l.at) > autoLate {
		c.endAuto("Play Auto stopped: that score took too long to send.")
		return
	}
	c.auto.loading = true
	c.wg.Add(1)
	go c.autoNext(c.auto.seq)
}

// autoNext waits long enough for the score to be seen, then opens what comes next.
func (c *Core) autoNext(seq int) {
	defer c.wg.Done()
	// current returns false once Play Auto was stopped or restarted
	current := func(f func(*autoPlay)) bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.auto == nil || c.auto.seq != seq {
			return false
		}
		f(c.auto)
		return true
	}
	end := func(why string) {
		if current(func(*autoPlay) { c.endAuto(why) }) {
			c.emit()
		}
	}

	var plan autoDoc
	var extras bool
	for try := 1; ; try++ {
		select {
		case <-c.ctx.Done():
			return
		case <-time.After(c.o.AutoDelay):
		}
		var date string
		if !current(func(a *autoPlay) { date, extras = c.days().Target, a.extras }) {
			return
		}
		var msg string
		if plan, msg = c.autoPlan(date); msg == "" {
			break
		}
		if try == autoTries {
			end("Play Auto stopped: couldn't get your plan from Cherry.")
			return
		}
	}
	var moved bool
	current(func(a *autoPlay) { moved = a.bench != plan.Bench || a.plan != plan.Plan })
	if moved {
		end("Play Auto stopped: your benchmark or plan changed.")
		return
	}
	task, ok := plan.pick(extras)
	if !ok {
		end("Session done. Play Auto is off.")
		return
	}
	if !current(func(*autoPlay) {}) {
		return
	}
	if msg := c.open(task.Scenario); msg != "" {
		end("Play Auto stopped: " + msg)
		return
	}
	current(func(a *autoPlay) {
		a.id, a.name, a.since, a.loading = task.ScenarioID, task.Scenario, c.o.Now(), false
		// the window is behind the game now, so a sensitivity of their own is said out loud
		if sens := c.cfg.ScenarioSens[task.ScenarioID]; sens != "" {
			c.toast("Next: " + task.Scenario + ". Use sens " + sens + ".")
		}
	})
	c.emit()
}
