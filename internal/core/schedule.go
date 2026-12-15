package core

// Which type each day is: Cherry's own week, or a set plan (VDIM) that carries on after the last routine played.
// This is the website's rule written again in Go: planOn, kindsOf, walker, plannedKind and kindFor in
// shared/engine.js, and keepKinds in shared/days.js, and the timeline of shared/activity.js for days that have not
// come yet. schedule_test.go runs the same cases through the JavaScript in Node and compares.

import (
	"maps"
	"slices"
	"time"

	"cherry-desktop/internal/store"
)

const cherryPlan = "cherry"

// schedule is what the rules need: the benchmark's week, its set plans, and the player's plan choices.
type schedule struct {
	cycle    []string            // the benchmark's own week, ending in Test
	routines map[string][]string // set plan key -> routine keys in play order (only plans that are loaded)
	plan     map[string]string   // settings.plan: the day a plan was switched to, and the plan
	hasPlan  bool                // settings.plan is there at all, and the benchmark has set plans: the site checks both
	kinds    map[string]string   // settings.kinds: the types the player pinned
}

// planOn is the plan a day is on: the last switch on or before it, else Cherry's splits. A plan the benchmark
// does not have counts as Cherry's.
func (s schedule) planOn(date string) string {
	at, key := "", cherryPlan
	for d, p := range s.plan {
		if d <= date && d > at {
			at, key = d, p
		}
	}
	if key == cherryPlan {
		return cherryPlan
	}
	if _, ok := s.routines[key]; !ok {
		return cherryPlan
	}
	return key
}

// kindsOf are the session types a day on a plan can be.
func (s schedule) kindsOf(plan string) []string {
	if plan == cherryPlan {
		return append(slices.Clone(s.cycle), kindCustom)
	}
	return append(slices.Clone(s.routines[plan]), "Test")
}

// defaultKind is Cherry's type for the nth session: session 1 is a baseline Test, then the week repeats.
func (s schedule) defaultKind(n int) string {
	if n <= 1 {
		return "Test"
	}
	return s.cycle[(n-2)%len(s.cycle)]
}

type step struct{ plan, auto, kind string }

// walker steps through days in date order and gives each its type. Each plan keeps its own place: Cherry's cycle
// counts the sessions played on Cherry's splits, and a set plan carries on after the last routine played on it.
// kinds is read as it goes, so a caller can pin days while walking.
type walker struct {
	s       schedule
	kinds   map[string]string
	cherry  int
	routine string // "" before any routine has been played
}

func (s schedule) walk(kinds map[string]string) *walker { return &walker{s: s, kinds: kinds} }

func (w *walker) step(date string, count bool) step {
	plan := w.s.planOn(date)
	var auto string
	if plan == cherryPlan {
		auto = w.s.defaultKind(w.cherry + 1)
	} else {
		rs := w.s.routines[plan]
		i := slices.Index(rs, w.routine) // -1 when no routine has been played, or it is another plan's
		if w.routine == "" {
			i = -1
		}
		auto = rs[(i+1)%len(rs)]
	}
	kind := auto
	if pin := w.kinds[date]; pin != "" && slices.Contains(w.s.kindsOf(plan), pin) {
		kind = pin
	}
	if count {
		if plan == cherryPlan {
			w.cherry++
		} else if kind != "Test" {
			w.routine = kind
		}
	}
	return step{plan: plan, auto: auto, kind: kind}
}

// plannedKind is the type the plan gives a day, whatever the player set it to. n is the session number.
func (s schedule) plannedKind(runs []store.Run, date string, n int) string {
	if !s.hasPlan {
		return s.defaultKind(n)
	}
	w := s.walk(s.kinds)
	for _, d := range sessionDates(runs) {
		if d < date {
			w.step(d, true)
		}
	}
	return w.step(date, true).auto
}

// kindFor is the type a day is: the player's pick when it is one the plan has, else the planned one.
func (s schedule) kindFor(runs []store.Run, date string, n int) string {
	if !s.hasPlan {
		if k := s.kinds[date]; k != "" {
			return k
		}
		return s.defaultKind(n)
	}
	w := s.walk(s.kinds)
	for _, d := range sessionDates(runs) {
		if d < date {
			w.step(d, true)
		}
	}
	return w.step(date, true).kind
}

// dayFacts is a day's session number, the type the plan gives it, its type and its plan. A day up to today is
// worked out the way the engine builds a session. A day to come is worked out the way the website's timeline does,
// where today counts as a session whether or not it has runs, and each planned day after it is one more.
func (s schedule) dayFacts(runs []store.Run, today, date string) (n int, base, kind, plan string) {
	dates := sessionDates(runs)
	if date <= today {
		n = sessionNo(dates, date)
		return n, s.plannedKind(runs, date, n), s.kindFor(runs, date, n), s.planOn(date)
	}
	w := s.walk(s.kinds)
	for _, d := range dates {
		if d < today {
			w.step(d, true)
		}
	}
	w.step(today, true)
	n = sessionNo(dates, today)
	var last step
	for d := today; d < date; {
		t, _ := time.Parse("2006-01-02", d)
		d = t.AddDate(0, 0, 1).Format("2006-01-02")
		last = w.step(d, true)
		n++
	}
	return n, last.auto, last.kind, last.plan
}

// keepKinds: filling in or emptying a day renumbers every session after it, and where a set plan is up to moves
// too, so each session (and today) whose type would change keeps the one it had. It returns the new kinds and
// whether any moved.
func (s schedule) keepKinds(before, after []store.Run, today string) (map[string]string, bool) {
	out := maps.Clone(s.kinds)
	if out == nil {
		out = map[string]string{}
	}
	trainedBefore := toSet(sessionDates(before))
	trainedAfter := toSet(sessionDates(after))
	keep := maps.Clone(trainedBefore)
	if today != "" {
		keep[today] = true
	}
	all := map[string]bool{}
	for d := range keep {
		all[d] = true
	}
	for d := range trainedAfter {
		all[d] = true
	}
	dates := make([]string, 0, len(all))
	for d := range all {
		dates = append(dates, d)
	}
	slices.Sort(dates)

	was := s.walk(s.kinds)
	now := s.walk(out)
	changed := false
	for _, d := range dates {
		a := was.step(d, trainedBefore[d])
		if !keep[d] {
			now.step(d, trainedAfter[d])
			continue
		}
		// look first, then pin, then step: a pin moves a set plan's place for the days after it
		pinned := out[d] != "" && slices.Contains(s.kindsOf(a.plan), out[d])
		if !pinned && now.step(d, false).auto != a.auto {
			out[d] = a.auto
			changed = true
		}
		now.step(d, trainedAfter[d])
	}
	return out, changed
}

func toSet(list []string) map[string]bool {
	out := make(map[string]bool, len(list))
	for _, x := range list {
		out[x] = true
	}
	return out
}
