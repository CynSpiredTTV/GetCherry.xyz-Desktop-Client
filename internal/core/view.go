package core

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"cherry-desktop/internal/config"
	"cherry-desktop/internal/update"
)

// UI is the live part of what the window shows: sign-in, status, today's runs and settings. Screens fetch the
// rest with their own calls, and again whenever DataRev changes.
type UI struct {
	SignedIn  bool      `json:"signedIn"`
	Version   string    `json:"version"`
	Server    string    `json:"server"`
	DevServer bool      `json:"devServer"`
	User      User      `json:"user"`
	Bench     Bench     `json:"bench"`
	Status    Status    `json:"status"`
	Folder    Folder    `json:"folder"`
	Link      *Link     `json:"link"`
	LinkError string    `json:"linkError"`
	Sync      Sync      `json:"sync"`
	DataRev   int       `json:"dataRev"`
	Days      Days      `json:"days"`
	Session   []Row     `json:"session"`
	Waiting   []Row     `json:"waiting"`
	SendAll   bool      `json:"sendAll"`
	Settings  Settings  `json:"settings"`
	Notice    Notice    `json:"notice"`
	Import    Importing `json:"import"`
	Imported  int       `json:"imported"` // runs on Cherry that came from an import
	Auto      *AutoView `json:"auto"`

	NewVersion string      `json:"newVersion"` // a newer release to download, or ""
	Update     UpdateState `json:"update"`     // an update being installed, if any
	CanUpdate  bool        `json:"canUpdate"`  // false when this build has no updater, so the window offers the downloads page instead
}

// UpdateState is what the window shows while an update is being installed.
type UpdateState struct {
	Version string `json:"version"` // the version being installed, or ""
	Percent int    `json:"percent"`
	Error   string `json:"error"` // why the last attempt stopped, or ""
}

// User is who is signed in.
type User struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}

// Bench is the benchmark being trained. Title is its full name ("Voltaic Novice"); Label is only the difficulty.
// Multi is false on a site that has nothing but Viscose: the switcher and the plan control are then left out.
type Bench struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Title  string `json:"title"`
	Family string `json:"family"`
	Multi  bool   `json:"multi"`
}

// Link is a sign-in waiting to be approved.
type Link struct {
	Code string `json:"code"`
}

// Sync says how the local copy is doing.
type Sync struct {
	State string `json:"state"` // "", "loading", "live", "waiting"
	At    string `json:"at"`
}

// Action is a button: the bound method it calls.
type Action struct {
	Label  string `json:"label"`
	Method string `json:"method"`
}

// Status is the status line.
type Status struct {
	Tone   string  `json:"tone"`
	Text   string  `json:"text"`
	Action *Action `json:"action"`
}

// Folder is the stats folder.
type Folder struct {
	Path   string `json:"path"`
	Found  bool   `json:"found"`
	Manual bool   `json:"manual"`
}

// Late says runs still go to last night's session.
type Late struct {
	Text   string `json:"text"`
	Button string `json:"button"`
}

// Days is where new runs go.
type Days struct {
	Choice    string `json:"choice"`
	Today     string `json:"today"`  // the calendar's current day
	Target    string `json:"target"` // the day new runs go to
	Yesterday string `json:"yesterday"`

	Late  *Late  `json:"late"`
	Armed string `json:"armed"`
}

// Row is one run in a list.
type Row struct {
	ID       string   `json:"id"`
	Time     string   `json:"time"`
	Scenario string   `json:"scenario"`
	Score    string   `json:"score"`
	PB       string   `json:"pb"` // "+47" when it was a new best
	Note     string   `json:"note"`
	Tone     string   `json:"tone"`
	Actions  []Action `json:"actions"`
}

// Settings are the choices kept on this PC.
type Settings struct {
	Mode        string            `json:"mode"`
	Hotkey      string            `json:"hotkey"`
	HotkeyError string            `json:"hotkeyError"`
	Sound       bool              `json:"sound"`
	Toasts      bool              `json:"toasts"`
	Autostart   bool              `json:"autostart"`
	SendStats   bool              `json:"sendStats"`
	AutoRotate  bool              `json:"autoRotate"`
	Sens        map[string]string `json:"sens"`
}

// Notice is a passing message; a new ID means a new message.
type Notice struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

// formatScore matches the site: thousands separators, no decimals.
func formatScore(v float64) string {
	if v <= 0 || math.IsNaN(v) {
		return ""
	}
	s := strconv.FormatFloat(math.Round(v), 'f', 0, 64)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func title(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func dayName(date string) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return t.Format("Mon 2 Jan")
}

// Snapshot is the current window contents.
func (c *Core) Snapshot() UI {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.view()
}

// emit tells the window when anything it shows has changed. Never call it with c.mu held.
func (c *Core) emit() {
	c.emitMu.Lock()
	defer c.emitMu.Unlock()
	ui := c.Snapshot()
	data, err := json.Marshal(ui)
	if err != nil || string(data) == c.lastUI {
		return
	}
	c.lastUI = string(data)
	c.o.OnUI(ui)
}

func (c *Core) status() Status {
	now := c.o.Now()
	action := func(label, method string) *Action { return &Action{Label: label, Method: method} }
	switch {
	case c.banned != "":
		return Status{Tone: "bad", Text: c.banned}
	case c.update != "":
		return Status{Tone: "bad", Text: "This version is too old. Download version " + c.update + " or newer.", Action: action("Download", "Download")}
	case c.client == nil:
		return Status{Tone: "bad", Text: "Not signed in"}
	case c.keyBad:
		return Status{Tone: "bad", Text: "Signed out. Sign in again."}
	case c.paused:
		return Status{Tone: "quiet", Text: "Paused. Runs you play now won't be sent.", Action: action("Resume", "Resume")}
	case c.folderGone:
		return Status{Tone: "bad", Text: "Stats folder not found", Action: action("Browse", "BrowseFolder")}
	case now.Before(c.rateUntil):
		return Status{Tone: "accent", Text: fmt.Sprintf("Sending too fast. Carrying on in %d s.", int(math.Ceil(c.rateUntil.Sub(now).Seconds())))}
	case c.wrongAddress:
		return Status{Tone: "accent", Text: "Can't reach Cherry at this address."}
	case c.offline:
		return Status{Tone: "accent", Text: "Offline. Runs will be sent when Cherry is back."}
	case c.benchMsg != "":
		return Status{Tone: "accent", Text: c.benchMsg}
	}
	return Status{Tone: "good", Text: "Watching KovaaK's", Action: action("Pause", "Pause")}
}

func (c *Core) days() Days {
	local := c.o.Now().In(c.o.Location)
	d := Days{Choice: "auto", Today: local.Format("2006-01-02"), Target: local.Format("2006-01-02"), Yesterday: local.AddDate(0, 0, -1).Format("2006-01-02")}
	if c.armed != nil {
		d.Armed = c.armed.text
	}
	s := c.state
	if s == nil || len(s.Days.Options) != 2 {
		return d
	}
	d.Today, d.Target, d.Yesterday = s.Days.Active, s.Days.Active, s.Days.Options[1].Date
	// only where new runs go changes: today stays today, or every screen would be asking about another date
	switch c.manualDay {
	case "":
	case s.Days.Options[0].Date:
		d.Choice, d.Target = "today", c.manualDay
	default:
		d.Choice, d.Target = "yesterday", c.manualDay
	}
	if s.Days.Late && c.manualDay == "" {
		d.Late = &Late{
			Text:   "Still on last night's session. Runs go to " + dayName(s.Days.Active) + " until you start a new day.",
			Button: "Start " + dayName(s.Days.Real),
		}
	}
	return d
}

// rows splits the runs of this session into those with an outcome and those still waiting.
func (c *Core) rows() (session, waiting []Row) {
	session, waiting = []Row{}, []Row{}
	now := c.o.Now()
	blocked := c.blockedReason()
	for _, l := range c.lines {
		r := Row{ID: l.id, Time: l.at.In(c.o.Location).Format("15:04"), Scenario: l.scenario, Score: formatScore(l.score), Note: l.note, Tone: l.status, Actions: []Action{}}
		act := func(label, method string) { r.Actions = append(r.Actions, Action{Label: label, Method: method}) }
		wait := false
		switch l.status {
		case stHeld:
			wait = true
			r.Tone, r.Note = "waiting", "Waiting for your shortcut"
			act("Send", "SendNow")
			act("Discard", "Dismiss")
		case stPending:
			r.Tone, r.Note = "waiting", "Sending…"
			e := c.q.Get(l.id)
			if e != nil && (e.Attempts > 0 || blocked != "" || !c.stateOK) {
				wait = true
				switch {
				case c.keyBad || c.client == nil:
					r.Note = "Sign in to send"
				case c.update != "":
					r.Note = "Update needed"
				case now.Before(c.rateUntil):
					r.Note = "Sending too fast"
				default:
					reason := e.LastError
					if reason == "" {
						reason = "Waiting for Cherry"
					}
					r.Note = reason
					if left := e.NextAt.Sub(now); left > 0 {
						r.Note = fmt.Sprintf("%s, next try in %d s", strings.TrimSuffix(reason, "."), int(math.Ceil(left.Seconds())))
					}
				}
				act("Send now", "SendNow")
			}
		case stSent, stPractice:
			if l.record > 0 {
				r.PB = "+" + formatScore(math.Max(l.record, 1))
			}
			act("Undo", "Undo")
		case stUndoing:
			r.Tone, r.Note = "waiting", "Taking back…"
		case stTakenBack:
			r.Tone = "quiet"
			act("Send again", "Retry")
		case stQuiet:
			if l.switchTo != "" {
				act("Switch to "+c.benchTitle(l.switchTo)+" and send", "SwitchAndSend")
			}
		case stReadError:
			r.Tone = "bad"
			act("Retry", "Retry")
			act("Dismiss", "Dismiss")
		case stBad:
			if l.retry != retryNone {
				act("Retry", "Retry")
			}
			if l.switchTo != "" {
				act("Switch to "+c.benchTitle(l.switchTo)+" and send", "SwitchAndSend")
			}
			act("Dismiss", "Dismiss")
		}
		if wait {
			waiting = append(waiting, r)
		} else {
			session = append(session, r)
		}
	}
	return session, waiting
}

func (c *Core) view() UI {
	ui := UI{
		SignedIn: c.client != nil && !c.keyBad,
		Version:  c.o.Version,

		NewVersion: c.newVersion,
		Update:     UpdateState{Version: c.updating, Percent: c.updatePercent, Error: c.updateErr},
		CanUpdate:  c.o.UpdateDir != "" && c.o.Updater != nil && update.Ready(),

		Server:    c.cfg.Server,
		DevServer: c.cfg.Server != config.DefaultServer,
		User:      User{Username: c.user, DisplayName: c.display},
		Bench:     Bench{Key: c.bench(), Multi: c.multi},
		Status:    c.status(),
		Folder:    Folder{Path: c.cfg.StatsDir, Found: c.cfg.StatsDir != "" && !c.folderGone, Manual: c.cfg.StatsDirManual},
		LinkError: c.linkError,
		Sync:      Sync{State: c.syncState},
		DataRev:   c.dataRev,
		Days:      c.days(),
		Settings: Settings{Mode: c.cfg.Mode, Hotkey: c.cfg.Hotkey, HotkeyError: c.hotkeyError,
			Sound: c.cfg.Sound, Toasts: c.cfg.Toasts, Autostart: c.cfg.Autostart, SendStats: c.cfg.SendStats, AutoRotate: c.cfg.AutoRotate},
		Notice: Notice{ID: c.noticeID, Text: c.notice},
		Import: c.importing,
	}
	if c.auto != nil {
		ui.Auto = &AutoView{Scenario: c.auto.name, Loading: c.auto.loading}
	}
	ui.Settings.Sens = map[string]string{}
	maps.Copy(ui.Settings.Sens, c.cfg.ScenarioSens)
	for _, r := range c.data.Runs {
		if r.Src == "import" {
			ui.Imported++
		}
	}
	if c.link != nil {
		ui.Link = &Link{Code: c.link.code}
	}
	if !c.syncedAt.IsZero() {
		ui.Sync.At = c.syncedAt.In(c.o.Location).Format("15:04")
	}
	if b, ok := c.data.Benchmarks[ui.Bench.Key]; ok {
		ui.Bench.Label, ui.Bench.Family = b.Label, b.Family
	} else if _, label, _ := c.scenarios(); label != "" {
		ui.Bench.Label = label
	}
	if ui.Bench.Family == "" {
		ui.Bench.Family = "viscose"
	}
	ui.Bench.Title = c.benchTitle(ui.Bench.Key)
	ui.Session, ui.Waiting = c.rows()
	ui.SendAll = c.cfg.Mode == config.ModeAuto && slices.ContainsFunc(c.lines, func(l *line) bool { return l.status == stHeld })
	return ui
}
