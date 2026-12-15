package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"cherry-desktop/internal/config"
	"cherry-desktop/internal/core"
	"cherry-desktop/internal/logx"
	"cherry-desktop/internal/picture"
	"cherry-desktop/internal/update"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App is bound to the frontend: a thin layer over internal/core. Methods that change something return a
// sentence to show, or "".
type App struct {
	ctx       context.Context
	core      *core.Core
	log       *logx.Logger
	dataDir   string
	minimized bool
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if w := a.core.Window(); w != nil && !a.minimized {
		a.place(*w)
	}
	a.core.Start()
}

// place puts the window where it was, kept on screen in case the monitors changed.
func (a *App) place(w config.Window) {
	screens, err := runtime.ScreenGetAll(a.ctx)
	if err != nil {
		return
	}
	for _, s := range screens {
		if s.IsCurrent {
			clamp := func(v, high int) int { return max(0, min(v, high)) }
			runtime.WindowSetPosition(a.ctx, clamp(w.X, s.Size.Width-w.W), clamp(w.Y, s.Size.Height-w.H))
			return
		}
	}
}

func (a *App) beforeClose(ctx context.Context) bool {
	if !runtime.WindowIsMinimised(ctx) && !runtime.WindowIsMaximised(ctx) {
		x, y := runtime.WindowGetPosition(ctx)
		w, h := runtime.WindowGetSize(ctx)
		a.core.SaveWindow(config.Window{X: x, Y: y, W: w, H: h})
	}
	warning := a.core.CloseWarning()
	if warning == "" {
		return false
	}
	runtime.WindowUnminimise(ctx)
	answer, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
		Type: runtime.QuestionDialog, Title: "Cherry Desktop", Message: warning, DefaultButton: "No",
	})
	return err == nil && answer != "Yes" // true keeps the app open
}

func (a *App) shutdown(context.Context) {
	a.core.Stop()
	a.log.Close()
}

func (a *App) secondInstance(options.SecondInstanceData) {
	if a.ctx != nil {
		runtime.WindowUnminimise(a.ctx)
		runtime.WindowShow(a.ctx)
	}
}

func (a *App) emit(ui core.UI) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "ui", ui)
	}
}

// GetUI returns the current snapshot.
func (a *App) GetUI() core.UI { return a.core.Snapshot() }

// ---------- signing in ----------

// StartLink gets a code and opens the page that approves it.
func (a *App) StartLink() string {
	url, problem := a.core.StartLink()
	if problem == "" && os.Getenv("CHERRY_DESKTOP_NO_BROWSER") == "" { // set by test runs
		runtime.BrowserOpenURL(a.ctx, url)
	}
	return problem
}

// OpenApproval opens the approval page again.
func (a *App) OpenApproval() string {
	if url := a.core.ApproveURL(); url != "" {
		runtime.BrowserOpenURL(a.ctx, url)
	}
	return ""
}

func (a *App) CancelLink() string { return a.core.CancelLink() }
func (a *App) Disconnect() string { return a.core.Disconnect() }

// ---------- this PC ----------

// BrowseFolder asks for the stats folder.
func (a *App) BrowseFolder() string {
	o := runtime.OpenDialogOptions{Title: "Choose KovaaK's stats folder"}
	path := a.core.Snapshot().Folder.Path
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		o.DefaultDirectory = path
	}
	dir, err := runtime.OpenDirectoryDialog(a.ctx, o)
	if err != nil {
		a.log.Error("folder dialog: %v", err)
		return "The folder picker didn't open."
	}
	if dir == "" {
		return ""
	}
	return a.core.ChooseFolder(dir)
}

func (a *App) FindFolder() string            { return a.core.FindFolder() }
func (a *App) SetMode(mode string) string    { return a.core.SetMode(mode) }
func (a *App) SetHotkey(combo string) string { return a.core.SetHotkey(combo) }
func (a *App) SetSound(on bool) string       { return a.core.SetSound(on) }
func (a *App) SetToasts(on bool) string      { return a.core.SetToasts(on) }
func (a *App) SetAutostart(on bool) string   { return a.core.SetAutostart(on) }
func (a *App) SetSendStats(on bool) string   { return a.core.SetSendStats(on) }
func (a *App) SetAutoRotate(on bool) string  { return a.core.SetAutoRotate(on) }
func (a *App) SetServer(url string) string   { return a.core.SetServer(url) }
func (a *App) Pause() string                 { return a.core.Pause() }
func (a *App) Resume() string                { return a.core.Resume() }
func (a *App) Focused()                      { a.core.Focused() }

// ---------- runs of this session ----------

func (a *App) SendNow(id string) string { return a.core.SendNow(id) }
func (a *App) SendAll() string          { return a.core.SendAll() }
func (a *App) Retry(id string) string   { return a.core.Retry(id) }
func (a *App) Dismiss(id string) string { return a.core.Dismiss(id) }
func (a *App) Undo(id string) string    { return a.core.Undo(id) }

// ---------- the plan ----------

func (a *App) SetDay(choice string) string { return a.core.SetDay(choice) }
func (a *App) ArmTask(key, scenario, label string) string {
	return a.core.ArmTask(key, scenario, label)
}
func (a *App) DisarmTask() string                    { return a.core.DisarmTask() }
func (a *App) StartNewDay() string                   { return a.core.StartNewDay() }
func (a *App) SetTime(date string, m int) string     { return a.core.SetTime(date, m) }
func (a *App) Plan(date string) core.Doc             { return a.core.Plan(date) }
func (a *App) Summary(days int) core.Doc             { return a.core.Summary(days) }
func (a *App) Benchmarks() core.Catalog              { return a.core.Benchmarks() }
func (a *App) BenchPlans(key string) json.RawMessage { return a.core.BenchPlans(key) }
func (a *App) SetBench(key string) string            { return a.core.SetBench(key) }
func (a *App) SwapPlan(date, to string) core.Swapped { return a.core.SwapPlan(date, to) }
func (a *App) SwitchAndSend(id string) string        { return a.core.SwitchAndSend(id) }
func (a *App) Note(date string) string               { return a.core.Note(date) }
func (a *App) SaveNote(date, text string) string     { return a.core.SaveNote(date, text) }

// ---------- changing a day ----------

func (a *App) Day(date string) core.DayInfo     { return a.core.Day(date) }
func (a *App) PlanInputs() core.PlanInputs      { return a.core.PlanInputs() }
func (a *App) SetKind(date, kind string) string { return a.core.SetKind(date, kind) }
func (a *App) SetCustom(date string, list []core.CustomItem) string {
	return a.core.SetCustom(date, list)
}
func (a *App) SetFocus(date string, subs []string) string   { return a.core.SetFocus(date, subs) }
func (a *App) SetPractice(date string, ids []string) string { return a.core.SetPractice(date, ids) }
func (a *App) MoveRun(id int64, date string) string         { return a.core.MoveRun(id, date) }

// SetSens notes the sensitivity to use on a scenario. It stays on this PC.
func (a *App) SetSens(scenarioID, value string) string { return a.core.SetSens(scenarioID, value) }

// ---------- playing ----------

func (a *App) Play(scenarioID string) string { return a.core.Play(scenarioID) }
func (a *App) StartAuto() string             { return a.core.StartAuto() }
func (a *App) StopAuto() string              { return a.core.StopAuto() }

// ---------- history and profile ----------

func (a *App) Runs(f core.Filter) core.Page             { return a.core.Runs(f) }
func (a *App) AddRun(n core.NewRun) string              { return a.core.AddRun(n) }
func (a *App) EditRun(id int64, score float64) string   { return a.core.EditRun(id, score) }
func (a *App) RemoveRun(id int64) string                { return a.core.RemoveRun(id) }
func (a *App) Profile() map[string]json.RawMessage      { return a.core.Profile() }
func (a *App) SaveProfile(fields map[string]any) string { return a.core.SaveProfile(fields) }

// ---------- old runs ----------

func (a *App) ScanOld() core.Scan                  { return a.core.ScanOld() }
func (a *App) StartImport(benches []string) string { return a.core.StartImport(benches) }
func (a *App) StopImport() string                  { return a.core.StopImport() }
func (a *App) RemoveImported() string              { return a.core.RemoveImported() }

// ---------- outside the window ----------

// OpenSite opens a page of the configured server in the user's browser, and nowhere else.
func (a *App) OpenSite(path string) string {
	if path != "/settings" && path != "/tracker" {
		return "That page can't be opened."
	}
	runtime.BrowserOpenURL(a.ctx, a.core.Server()+path)
	return ""
}

// Download opens the page with the newer version.
func (a *App) Download() string {
	runtime.BrowserOpenURL(a.ctx, update.Page)
	return ""
}

// Copy puts text on the clipboard.
func (a *App) Copy(text string) string {
	if err := runtime.ClipboardSetText(a.ctx, text); err != nil {
		return "Windows didn't let the app copy that."
	}
	return ""
}

// ---------- the ladder's share image ----------

// Avatar returns your profile picture as a data: link, or "" to draw your initials instead.
func (a *App) Avatar() string { return a.core.Avatar() }

// Saved says what became of SaveImage. Both empty means you closed the dialog.
type Saved struct {
	Path    string `json:"path"`
	Problem string `json:"problem"`
}

// SaveImage asks where to put the picture, then writes it there and nowhere else.
func (a *App) SaveImage(name, image string) Saved {
	raw, err := picture.PNG(image)
	if err != nil {
		a.log.Error("share image: %v", err)
		return Saved{Problem: "The image could not be saved."}
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Save your ladder",
		DefaultFilename: picture.FileName(name),
		Filters:         []runtime.FileFilter{{DisplayName: "PNG image (*.png)", Pattern: "*.png"}},
	})
	if err != nil {
		a.log.Error("save dialog: %v", err)
		return Saved{Problem: "The save dialog didn't open."}
	}
	if path == "" {
		return Saved{}
	}
	if !strings.EqualFold(filepath.Ext(path), ".png") {
		path += ".png"
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		a.log.Error("save image: %v", err)
		return Saved{Problem: "Windows didn't let the app save there. Try another folder."}
	}
	return Saved{Path: path}
}

// OpenLogFolder shows the folder with cherry.log.
func (a *App) OpenLogFolder() string {
	// explorer exits with status 1 even when it works, so only the start is checked
	if err := exec.Command("explorer.exe", a.dataDir).Start(); err != nil {
		a.log.Error("open log folder: %v", err)
		return "The folder didn't open."
	}
	return ""
}
