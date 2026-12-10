package kovaak

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const withStats = "Kill #,Timestamp\r\n\r\n" +
	"Weapon,Shots,Hits,Damage Done,Damage Possible,,Sens Scale,FOV\r\n" +
	"pistol,97,76,76.0,194.0,\r\n" +
	"rifle,3,1,1.0,6.0,\r\n\r\n" +
	"Kills:,76\r\nFight Time:,31.5\r\nAvg TTK:,0.41\r\nDamage Done:,77.0\r\n" +
	"Score:,1234.5\r\nScenario:,A\r\nHash:,secret\r\n" +
	"Horiz Sens:,1.52\r\nFOV:,103.0\r\nCrosshair:,x.png\r\nResolution:,2560x1080\r\nAvg Target Scale:,1.0\r\n"

func TestStats(t *testing.T) {
	r, err := Parse("A - Challenge - 2026.12.10-10.00.00 Stats.csv", []byte(withStats), time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	want := Stats{"shots": 100, "hits": 77, "accuracy": 77, "damage_possible": 200, "damage_done": 77, "kills": 76,
		"fight_time": 31.5, "avg_ttk": 0.41, "sens": 1.52, "fov": 103, "res_w": 2560, "res_h": 1080, "avg_target_scale": 1}
	if len(r.Stats) != len(want) {
		t.Fatalf("got %v", r.Stats)
	}
	for k, v := range want {
		if r.Stats[k] != v {
			t.Errorf("%s = %v, want %v", k, r.Stats[k], v)
		}
	}
}

func TestNoStats(t *testing.T) {
	r, err := Parse("A - Challenge - 2026.12.10-10.00.00 Stats.csv", []byte("Score:,5\n"), time.UTC)
	if err != nil || r.Stats != nil {
		t.Fatal(r.Stats, err)
	}
}

// Every real sample file gives stats the server will take.
func TestStatsFromRealFiles(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "kovaak")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Skip("no sample files")
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "synthetic-") {
			continue
		}
		r, err := Read(filepath.Join(dir, e.Name()), time.UTC, 0, 0)
		if err != nil {
			t.Fatal(e.Name(), err)
		}
		for _, k := range []string{"kills", "shots", "hits", "accuracy", "damage_done", "damage_possible", "sens", "fov", "res_w", "res_h"} {
			if _, ok := r.Stats[k]; !ok {
				t.Errorf("%s: no %s", e.Name(), k)
			}
		}
	}
}
