package kovaak

import (
	"math"
	"strconv"
	"strings"
)

// Stats are the numbers about a run that Cherry accepts. A line that is missing or unreadable is left out.
// Nothing else from the file is ever kept: no per-kill rows, hash, paths or crosshair.
type Stats map[string]float64

// statLines maps "Key:,Value" lines of the stats file to the names Cherry uses.
var statLines = map[string]string{
	"Kills:":            "kills",
	"Fight Time:":       "fight_time",
	"Avg TTK:":          "avg_ttk",
	"Damage Done:":      "damage_done",
	"Avg Target Scale:": "avg_target_scale",
	"Horiz Sens:":       "sens",
	"FOV:":              "fov",
}

func number(s string) (float64, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v, err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
}

// parseStats reads the run's numbers. Shots, hits and damage possible are columns of the weapon summary table.
func parseStats(lines []string) Stats {
	out := Stats{}
	var columns map[string]int // set while inside the weapon table
	var shots, hits, possible float64
	weapons := false
	for _, line := range lines {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "Weapon,Shots,Hits") {
			columns = map[string]int{}
			for i, name := range strings.Split(line, ",") {
				if _, seen := columns[name]; !seen && name != "" {
					columns[name] = i
				}
			}
			continue
		}
		if columns != nil {
			if strings.TrimSpace(line) == "" {
				columns = nil
				continue
			}
			cells := strings.Split(line, ",")
			cell := func(name string) (float64, bool) {
				i, ok := columns[name]
				if !ok || i >= len(cells) {
					return 0, false
				}
				return number(cells[i])
			}
			s, okS := cell("Shots")
			h, okH := cell("Hits")
			if okS && okH {
				shots, hits, weapons = shots+s, hits+h, true
			}
			if d, ok := cell("Damage Possible"); ok {
				possible += d
			}
			continue
		}
		key, value, found := strings.Cut(line, ",")
		if !found {
			continue
		}
		if name, ok := statLines[key]; ok {
			first, _, _ := strings.Cut(value, ",")
			if v, ok := number(first); ok {
				out[name] = v
			}
		}
		if key == "Resolution:" {
			w, h, _ := strings.Cut(strings.TrimSpace(value), "x")
			if wv, ok := number(w); ok {
				if hv, ok := number(h); ok {
					out["res_w"], out["res_h"] = math.Round(wv), math.Round(hv)
				}
			}
		}
	}
	if weapons {
		out["shots"], out["hits"] = math.Round(shots), math.Round(hits)
		if shots > 0 {
			out["accuracy"] = math.Round(math.Min(100, hits/shots*100)*100) / 100
		}
		if possible > 0 {
			out["damage_possible"] = possible
		}
	}
	if v, ok := out["kills"]; ok {
		out["kills"] = math.Round(v)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
