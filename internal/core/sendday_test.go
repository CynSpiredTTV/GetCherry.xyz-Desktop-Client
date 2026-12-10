package core

import (
	"testing"
	"time"
)

// Choosing where new runs go must not move the calendar: it once did, and Today then asked for one date and was
// given another, so it showed "Loading" for ever.
func TestSendingToYesterdayKeepsToday(t *testing.T) {
	r := newRig(t, true)
	r.live()
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	// until Cherry has answered, a day can't be picked
	r.wait("picked yesterday", func() bool { return r.core.SetDay("yesterday") == "" })

	days := r.core.Snapshot().Days
	if days.Today != today || days.Target != yesterday || days.Choice != "yesterday" {
		t.Fatalf("%+v", days)
	}
	if d := r.core.Day(""); d.Today != today || d.Date != today {
		t.Fatalf("%+v", d)
	}
	if d := r.core.Day(yesterday); d.Today != today || d.Date != yesterday {
		t.Fatalf("%+v", d)
	}
	// today can still be filled in while new runs go to yesterday
	if msg := r.core.AddRun(NewRun{Bench: "medium", Date: today, ScenarioID: "medium/a", Score: 5}); msg != "" {
		t.Fatal(msg)
	}
	r.core.SetDay("auto")
	if days := r.core.Snapshot().Days; days.Target != today {
		t.Fatalf("%+v", days)
	}
}
