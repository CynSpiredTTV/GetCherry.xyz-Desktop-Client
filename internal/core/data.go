package core

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"cherry-desktop/internal/api"
	"cherry-desktop/internal/picture"
	"cherry-desktop/internal/store"
)

// Doc is a computed answer for a screen. Stale means it is the last one fetched, not a fresh one.
type Doc struct {
	Body  any    `json:"body"`
	Stale bool   `json:"stale"`
	Error string `json:"error"`
}

func (c *Core) bench() string {
	if c.state != nil {
		return c.state.Bench.Key
	}
	var b string
	_ = json.Unmarshal(c.data.Profile["bench"], &b)
	if b == "" && c.cfg.ScenarioCache != nil {
		b = c.cfg.ScenarioCache.Bench
	}
	return b
}

// document fetches a computed answer with its ETag, falling back to the last one when Cherry can't be asked.
func (c *Core) document(key, path string, query url.Values) Doc {
	c.mu.Lock()
	cached, have := c.data.Docs[key]
	client, gen := c.client, c.gen
	blocked := c.blockedReason()
	c.mu.Unlock()

	old := func(problem string) Doc {
		if !have {
			return Doc{Error: problem}
		}
		return Doc{Body: cached.Body, Stale: true, Error: problem}
	}
	if client == nil || blocked != "" {
		return old(blocked)
	}
	headers := map[string]string{}
	if have {
		headers["If-None-Match"] = cached.ETag
	}
	res, err := client.Do(c.ctx, http.MethodGet, path, query, nil, headers)
	if err != nil {
		e := api.AsError(err)
		if e.Kind == api.KindKey || e.Kind == api.KindRate || e.Kind == api.KindUpdate || e.Kind == api.KindBanned {
			c.mu.Lock()
			if gen == c.gen {
				c.requestFailed(e)
			}
			c.mu.Unlock()
			c.emit()
		}
		return old(e.Message)
	}
	if res.NotModified {
		return Doc{Body: cached.Body}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if gen != c.gen {
		return Doc{Error: "Signed out."}
	}
	if len(c.data.Docs) > 60 {
		c.data.Docs = map[string]store.Doc{}
	}
	c.data.Docs[key] = store.Doc{ETag: res.ETag, Body: res.Body, At: c.o.Now().UnixMilli()}
	c.data.Touch()
	return Doc{Body: json.RawMessage(res.Body)}
}

// Plan is the routine of a date, or of the active day when date is "".
func (c *Core) Plan(date string) Doc {
	c.mu.Lock()
	bench, tz := c.bench(), c.tz()
	c.mu.Unlock()
	q := url.Values{"tz": {strconv.Itoa(tz)}}
	if bench != "" {
		q.Set("bench", bench)
	}
	if date != "" {
		q.Set("date", date)
	}
	return c.document("plan|"+bench+"|"+date, "/plan", q)
}

// Summary is the analysis of the last days.
func (c *Core) Summary(days int) Doc {
	days = max(7, min(days, 365))
	c.mu.Lock()
	bench, tz := c.bench(), c.tz()
	c.mu.Unlock()
	q := url.Values{"tz": {strconv.Itoa(tz)}, "days": {strconv.Itoa(days)}}
	if bench != "" {
		q.Set("bench", bench)
	}
	return c.document("summary|"+bench+"|"+strconv.Itoa(days), "/summary", q)
}

// Catalog is the benchmarks and which one the player trains on.
type Catalog struct {
	Bench   string                 `json:"bench"`
	Benches map[string]store.Bench `json:"benches"`
}

// Benchmarks returns the cached definitions.
func (c *Core) Benchmarks() Catalog {
	c.mu.Lock()
	defer c.mu.Unlock()
	return Catalog{Bench: c.bench(), Benches: c.data.Benchmarks}
}

// ScenarioName is the name KovaaK's knows a benchmark scenario by, or "".
func (c *Core) ScenarioName(id string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, b := range c.data.Benchmarks {
		for _, s := range b.Scenarios {
			if s.ID == id {
				return s.Name
			}
		}
	}
	return ""
}

// Filter picks runs for the history screen. Bench "" means all.
type Filter struct {
	Bench      string `json:"bench"`
	Query      string `json:"query"`
	ScenarioID string `json:"scenarioId"`
	From       string `json:"from"`
	To         string `json:"to"`
	Offset     int    `json:"offset"`
	Limit      int    `json:"limit"`
}

// Page is part of a filtered list, newest first.
type Page struct {
	Total int         `json:"total"`
	Runs  []store.Run `json:"runs"`
}

// Runs lists cached runs. It works without the server.
func (c *Core) Runs(f Filter) Page {
	c.mu.Lock()
	defer c.mu.Unlock()
	query := strings.ToLower(strings.TrimSpace(f.Query))
	list := slices.DeleteFunc(c.data.RunList(f.Bench), func(r store.Run) bool {
		return f.ScenarioID != "" && r.ScenarioID != f.ScenarioID ||
			query != "" && !strings.Contains(strings.ToLower(r.Scenario), query) ||
			f.From != "" && r.Date < f.From || f.To != "" && r.Date > f.To
	})
	p := Page{Total: len(list), Runs: []store.Run{}}
	if f.Offset >= 0 && f.Offset < len(list) {
		end := len(list)
		if f.Limit > 0 {
			end = min(end, f.Offset+f.Limit)
		}
		p.Runs = list[f.Offset:end]
	}
	return p
}

// Note is the day note of the active difficulty.
func (c *Core) Note(date string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.data.Notes[c.bench()+"|"+date]
}

func randomID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// write sends a change and then fetches what it did. It returns a sentence for the user, or "".
func (c *Core) write(method, path string, body any, ifMatch bool) string {
	c.mu.Lock()
	if msg := c.blockedReason(); msg != "" {
		c.mu.Unlock()
		return msg
	}
	client, gen := c.client, c.gen
	headers := map[string]string{"Idempotency-Key": randomID()}
	if ifMatch && c.data.Rev > 0 {
		headers["If-Match"] = `"` + strconv.FormatInt(c.data.Rev, 10) + `"`
	}
	c.mu.Unlock()

	_, err := client.Do(c.ctx, method, path, nil, body, headers)
	if err != nil {
		e := api.AsError(err)
		c.mu.Lock()
		if gen == c.gen {
			switch e.Kind {
			case api.KindKey, api.KindBanned, api.KindUpdate, api.KindRate:
				c.requestFailed(e)
			}
		}
		c.mu.Unlock()
		if e.Kind == api.KindConflict || e.Kind == api.KindNotFound {
			c.pullNow()
		}
		c.emit()
		if e.Kind == api.KindOffline {
			return "Can't reach Cherry, so nothing was saved. Try again."
		}
		return e.Message
	}
	c.pullNow()
	c.mu.Lock()
	c.stateDue = c.o.Now()
	c.mu.Unlock()
	c.emit()
	return ""
}

// SaveNote writes a day note; empty text removes it.
func (c *Core) SaveNote(date, text string) string {
	c.mu.Lock()
	bench, same := c.bench(), c.data.Notes[c.bench()+"|"+date] == text
	c.mu.Unlock()
	if same {
		return ""
	}
	return c.write(http.MethodPut, "/notes", map[string]any{"bench": bench, "date": date, "text": text}, true)
}

// Profile returns the cached profile document.
func (c *Core) Profile() map[string]json.RawMessage {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[string]json.RawMessage{}
	for k, v := range c.data.Profile {
		out[k] = v
	}
	return out
}

// Avatar fetches your profile picture for the ladder's share image. "" means draw initials: none is set,
// or it could not be fetched.
func (c *Core) Avatar() string {
	c.mu.Lock()
	var profile struct {
		Avatar string `json:"avatar"`
	}
	_ = json.Unmarshal(c.data.Profile["profile"], &profile)
	c.mu.Unlock()
	if profile.Avatar == "" {
		return ""
	}
	link, err := picture.Avatar(c.ctx, nil, profile.Avatar)
	if err != nil {
		c.o.Log.Info("avatar not loaded: %v", err)
	}
	return link
}

// SaveProfile changes the fields given: display_name, country, sens_cm, privacy or bench.
func (c *Core) SaveProfile(fields map[string]any) string {
	msg := c.write(http.MethodPut, "/profile", fields, true)
	if msg == "" {
		if _, ok := fields["bench"]; ok {
			c.refresh() // the scenario filter follows the difficulty
			c.mu.Lock()
			c.dataRev++
			c.mu.Unlock()
			c.emit()
		}
	}
	return msg
}

// EditRun changes a run's score.
func (c *Core) EditRun(id int64, score float64) string {
	if !(score > 0) {
		return "Enter a score above 0."
	}
	return c.write(http.MethodPatch, "/runs/"+strconv.FormatInt(id, 10), map[string]any{"score": score}, true)
}
