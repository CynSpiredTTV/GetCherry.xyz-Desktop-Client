package core

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cherry-desktop/internal/store"
)

// The cases in testdata were answered by the website's own keepKinds and sessionNo.
func TestKeepKindsMatchesTheSite(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "keepkinds.json"))
	if err != nil {
		t.Fatal(err)
	}
	type run struct{ Date, Block string }
	var cases []struct {
		Before, After []run
		Kinds         map[string]string
		Today         string
		Expect        map[string]string
		Probe         string
		N             int
		Kind          string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	dates := func(list []run) []string {
		var out []store.Run
		for _, r := range list {
			out = append(out, store.Run{Date: r.Date, Block: r.Block})
		}
		return sessionDates(out)
	}
	for i, c := range cases {
		if n := sessionNo(dates(c.Before), c.Probe); n != c.N || defaultKind(n) != c.Kind {
			t.Fatalf("case %d: session %d %s, site says %d %s", i, n, defaultKind(n), c.N, c.Kind)
		}
		got, changed := keepKinds(dates(c.Before), dates(c.After), c.Kinds, c.Today)
		if changed != (c.Expect != nil) || changed && !maps.Equal(got, c.Expect) {
			t.Fatalf("case %d: got %v %v, site says %v", i, got, changed, c.Expect)
		}
	}
	if len(cases) < 100 {
		t.Fatal("too few cases")
	}
}

func TestDayAndTypes(t *testing.T) {
	r := newRig(t, true)
	r.live()
	r.wait("state", func() bool { return len(r.site.find("GET", "/state")) > 0 })
	today := time.Now().Format("2006-01-02")
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")

	// the fake account's runs are all Practice, so no session has happened: today is session 1, tomorrow 2
	if d := r.core.Day(""); d.Date != today || d.N != 1 || d.Base != "Test" || d.Last != time.Now().AddDate(0, 0, 4).Format("2006-01-02") {
		t.Fatalf("%+v", d)
	}
	if d := r.core.Day(tomorrow); d.N != 2 || d.Base != "Reactive" {
		t.Fatalf("%+v", d)
	}
	if msg := r.core.SetKind(tomorrow, "Flick"); msg != "" {
		t.Fatal(msg)
	}
	if body := r.site.find("PUT", "/plan")[0].body; !strings.Contains(body, `"kinds":{"`+tomorrow+`":"Flick"}`) {
		t.Fatal(body)
	}
	if msg := r.core.SetCustom(today, []CustomItem{{ID: "medium/a", Runs: 99}}); msg != "" {
		t.Fatal(msg)
	}
	puts := r.site.find("PUT", "/plan")
	if body := puts[len(puts)-1].body; !strings.Contains(body, `"runs":10`) || !strings.Contains(body, `"`+today+`":"Custom"`) {
		t.Fatal(body)
	}
	if msg := r.core.SetFocus(today, []string{"a", "a", "b"}); msg == "" {
		t.Fatal("three different")
	}
	if msg := r.core.SetPractice(today, []string{"medium/a"}); msg != "" {
		t.Fatal(msg)
	}
	puts = r.site.find("PUT", "/plan")
	if body := puts[len(puts)-1].body; !strings.Contains(body, `"practice":{"`+today+`":["medium/a"]}`) {
		t.Fatal(body)
	}
	if msg := r.core.AddRun(NewRun{Bench: "medium", Date: tomorrow, ScenarioID: "medium/a", Score: 5}); msg != "That day hasn't happened yet." {
		t.Fatal(msg)
	}
	// an extra run asks for a place; a taken one is never replaced
	if msg := r.core.AddRun(NewRun{Bench: "medium", Date: "2026-01-02", ScenarioID: "medium/a", Block: "Practice", RunNo: 1, Score: 5}); msg != "" {
		t.Fatal(msg)
	}
	posts := r.site.find("POST", "/runs")
	if body := posts[len(posts)-1].body; !strings.Contains(body, `"run_no":2`) {
		t.Fatal(body)
	}
}
