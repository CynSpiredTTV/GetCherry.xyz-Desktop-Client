package core

import (
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"cherry-desktop/internal/api"
	"cherry-desktop/internal/config"
)

// a session of two runs of A then one of B, with a task cut for time in the middle and an optional one at the end
func autoRig(t *testing.T) *rig {
	t.Helper()
	r := newRig(t, true)
	names := []string{"A Viscose", "B Viscose", "Cut Viscose", "Extra Viscose"}
	r.site.set(func() {
		r.site.names = names
		r.site.plan = func() any {
			played := map[string]int{}
			for _, c := range r.site.find("POST", "/run") {
				var b api.RunBody
				json.Unmarshal([]byte(c.body), &b)
				played[b.Scenario]++
			}
			tasks, order := []any{}, []any{}
			for _, x := range []struct {
				key, name     string
				runs          int
				optional, cut bool
			}{{"w|a", "A Viscose", 2, false, false}, {"w|cut", "Cut Viscose", 1, true, true}, {"m|b", "B Viscose", 1, false, false}, {"x|e", "Extra Viscose", 1, true, false}} {
				logged := []any{}
				for n := 1; n <= x.runs; n++ {
					order = append(order, map[string]any{"key": x.key, "run_no": n})
					if n <= played[x.name] {
						logged = append(logged, map[string]any{"run_no": n})
					}
				}
				tasks = append(tasks, map[string]any{"key": x.key, "scenario_id": x.key, "scenario": x.name, "runs": x.runs,
					"optional": x.optional, "cut": x.cut, "done": len(logged) >= x.runs, "logged": logged})
			}
			return map[string]any{"tasks": tasks, "order": order}
		}
	})
	r.core.refresh() // so the new scenario names are known
	r.live()
	return r
}

func (r *rig) opened() []string {
	r.site.mu.Lock()
	defer r.site.mu.Unlock()
	out := []string{}
	for _, link := range r.site.opened {
		name, _, _ := strings.Cut(link[strings.Index(link, "name=")+5:], ";")
		out = append(out, strings.ReplaceAll(name, "%20", " "))
	}
	return out
}

func (r *rig) waitOpened(want ...string) {
	r.t.Helper()
	r.wait("opened "+strings.Join(want, ", "), func() bool { return strings.Join(r.opened(), ",") == strings.Join(want, ",") })
}

func (r *rig) waiting(name string) {
	r.t.Helper()
	r.wait("waiting for "+name, func() bool { a := r.core.Snapshot().Auto; return a != nil && !a.Loading && a.Scenario == name })
}

// settle gives a wrong extra launch the time to happen
func settle() { time.Sleep(300 * time.Millisecond) }

func TestPlayAutoGoesThroughTheSession(t *testing.T) {
	r := autoRig(t)
	if msg := r.core.StartAuto(); msg != "" {
		t.Fatal(msg)
	}
	r.waitOpened("A Viscose")
	r.old("A Viscose", 0, 100)
	r.waitOpened("A Viscose", "A Viscose") // run 2 of the same task
	r.waiting("A Viscose")
	r.old("A Viscose", 0, 110)
	r.waitOpened("A Viscose", "A Viscose", "B Viscose") // the cut task is passed over
	r.waiting("B Viscose")

	r.old("A Viscose", 0, 120) // something else played in between
	r.wait("sent", func() bool { return len(r.site.find("POST", "/run")) == 3 })
	settle()
	if len(r.opened()) != 3 {
		t.Fatal("only the awaited scenario moves it on", r.opened())
	}

	r.old("B Viscose", 0, 130)
	r.wait("done", func() bool { return r.core.Snapshot().Auto == nil })
	if ui := r.core.Snapshot(); ui.Notice.Text != "Session done. Play Auto is off." || len(r.opened()) != 3 {
		t.Fatal(ui.Notice.Text, r.opened()) // the optional extra is not played by itself
	}

	// started again with only optional runs left, it plays those
	if msg := r.core.StartAuto(); msg != "" {
		t.Fatal(msg)
	}
	r.waitOpened("A Viscose", "A Viscose", "B Viscose", "Extra Viscose")
	r.old("Extra Viscose", 0, 1)
	r.wait("done", func() bool { return r.core.Snapshot().Auto == nil })
	if msg := r.core.StartAuto(); msg != "Nothing is left to play in this session." {
		t.Fatal(msg)
	}
}

func TestPlayAutoStops(t *testing.T) {
	r := autoRig(t)
	r.core.StartAuto()
	r.core.StopAuto()
	r.old("A Viscose", 0, 100)
	r.wait("sent", func() bool { return len(r.site.find("POST", "/run")) == 1 })
	settle()
	if len(r.opened()) != 1 || r.core.Snapshot().Auto != nil {
		t.Fatal("stopped means stopped", r.opened())
	}

	r.core.StartAuto()
	r.core.Pause()
	if r.core.Snapshot().Auto != nil {
		t.Fatal("pausing stops it")
	}
	if msg := r.core.StartAuto(); !strings.HasPrefix(msg, "Resume watching") {
		t.Fatal(msg)
	}
}

func TestPlayAutoWaitsForTheShortcut(t *testing.T) {
	r := autoRig(t)
	r.core.SetMode(config.ModeHotkey)
	r.core.StartAuto()
	r.old("A Viscose", 0, 100)
	r.wait("held", func() bool { return len(r.core.Snapshot().Waiting) == 1 })
	settle()
	if len(r.opened()) != 1 {
		t.Fatal("nothing moves before the score is sent", r.opened())
	}
	r.core.SendNewest()
	r.waitOpened("A Viscose", "A Viscose")
}

// a VDIM routine on Voltaic: tasks in stages, played in the site's order, with a leftover run from another plan
func vdimRig(t *testing.T, plan *atomic.Value) *rig {
	t.Helper()
	r := newRigWith(t, true, func(r *rig) {
		r.site.set(func() {
			r.site.multi, r.site.stateBench = true, "voltaic_novice"
			r.site.names = []string{"Routine A", "Routine B", "Kept Z"}
			r.site.plan = func() any {
				played := map[string]int{}
				for _, c := range r.site.find("POST", "/run") {
					var b api.RunBody
					json.Unmarshal([]byte(c.body), &b)
					played[b.Scenario]++
				}
				tasks := []any{}
				for _, x := range []struct {
					block, key, name, stage string
					runs                    int
					optional                bool
				}{{"Routine", "r|a", "Routine A", "Clicking", 1, false}, {"Routine", "r|b", "Routine B", "Tracking", 2, false}, {"Kept", "k|z", "Kept Z", "", 1, true}} {
					logged := []any{}
					for n := 1; n <= min(x.runs, played[x.name]); n++ {
						logged = append(logged, map[string]any{"run_no": n})
					}
					tasks = append(tasks, map[string]any{"key": x.key, "block": x.block, "scenario_id": x.key, "scenario": x.name, "runs": x.runs,
						"optional": x.optional, "cut": false, "done": len(logged) >= x.runs && !x.optional, "logged": logged})
				}
				return map[string]any{"bench": "voltaic_novice", "plan": plan.Load().(string), "tasks": tasks, "order": []any{
					map[string]any{"key": "r|a", "run_no": 1}, map[string]any{"key": "r|b", "run_no": 1}, map[string]any{"key": "r|b", "run_no": 2}, map[string]any{"key": "k|z", "run_no": 1}}}
			}
		})
	})
	r.settled()
	return r
}

func TestPlayAutoFollowsARoutineAndLeavesKeptRunsAlone(t *testing.T) {
	plan := &atomic.Value{}
	plan.Store("vdim_adept")
	r := vdimRig(t, plan)
	if msg := r.core.StartAuto(); msg != "" {
		t.Fatal(msg)
	}
	r.waitOpened("Routine A")
	r.old("Routine A", 0, 100)
	r.waitOpened("Routine A", "Routine B")
	r.waiting("Routine B")
	r.old("Routine B", 0, 50)
	r.waitOpened("Routine A", "Routine B", "Routine B")
	r.waiting("Routine B")
	r.old("Routine B", 0, 60)
	// the routine is done; the leftover run of another plan is optional and is never played
	r.wait("done", func() bool { return r.core.Snapshot().Auto == nil })
	settle()
	if got := r.opened(); len(got) != 3 {
		t.Fatalf("Kept runs are not played: %v", got)
	}
	if msg := r.core.StartAuto(); msg != "Nothing is left to play in this session." {
		t.Fatal(msg)
	}
}

func TestPlayAutoStopsWhenThePlanChanges(t *testing.T) {
	plan := &atomic.Value{}
	plan.Store("vdim_adept")
	r := vdimRig(t, plan)
	r.core.StartAuto()
	r.waitOpened("Routine A")
	plan.Store("cherry") // the player switched plan on the website while it ran
	r.old("Routine A", 0, 100)
	r.wait("stopped", func() bool { return r.core.Snapshot().Auto == nil })
	settle()
	if got := r.opened(); len(got) != 1 {
		t.Fatalf("it must not carry on into another plan: %v", got)
	}
}

func TestSwitchingStopsPlayAuto(t *testing.T) {
	plan := &atomic.Value{}
	plan.Store("vdim_adept")
	r := vdimRig(t, plan)
	r.core.StartAuto()
	r.waitOpened("Routine A")
	if res := r.core.SwapPlan(time.Now().Format("2006-01-02"), "cherry"); res.Problem != "" {
		t.Fatal(res.Problem)
	}
	if r.core.Snapshot().Auto != nil {
		t.Fatal("switching plan ends Play Auto")
	}
}

// A group of scenarios is played one run each in turn on the site. By default Play Auto plays every run of a scenario
// before the next one, and the setting brings the rotation back.
func TestPickOrderTopToBottomOrRotating(t *testing.T) {
	doc := func(rotate bool) autoDoc {
		p := autoDoc{Rotate: rotate}
		for _, k := range []string{"A", "B", "C"} {
			p.Tasks = append(p.Tasks, autoTask{Key: k, Scenario: k})
		}
		for r := 1; r <= 2; r++ {
			for _, k := range []string{"A", "B", "C"} {
				p.Order = append(p.Order, struct {
					Key   string `json:"key"`
					RunNo int    `json:"run_no"`
				}{k, r})
			}
		}
		return p
	}
	walk := func(p autoDoc) string {
		var got []string
		for i := 0; i < 6; i++ {
			task, ok := p.pick(false)
			if !ok {
				t.Fatalf("ran out after %v", got)
			}
			n := 1
			for i := range p.Tasks {
				if p.Tasks[i].Key == task.Key {
					n = len(p.Tasks[i].Logged) + 1
					p.Tasks[i].Logged = append(p.Tasks[i].Logged, struct {
						RunNo int `json:"run_no"`
					}{n})
				}
			}
			got = append(got, task.Key+itoa(n))
		}
		return strings.Join(got, " ")
	}
	if got := walk(doc(false)); got != "A1 A2 B1 B2 C1 C2" {
		t.Fatalf("top to bottom: %s", got)
	}
	if got := walk(doc(true)); got != "A1 B1 C1 A2 B2 C2" {
		t.Fatalf("rotating: %s", got)
	}
}