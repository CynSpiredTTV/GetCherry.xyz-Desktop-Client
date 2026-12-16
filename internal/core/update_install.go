package core

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"cherry-desktop/internal/update"
)

// updater is the part that installs a newer version. It is an interface so tests can watch what the core asks for
// without starting a second program.
type updater interface {
	// download fetches the release zip into dir and proves it is ours.
	download(ctx context.Context, version, dir string) (string, error)
	// install writes the helper out of the zip and starts it; the helper waits for this process to exit.
	install(pid int, version, zipPath, dir string) error
	// executable is the running app's own path, so the helper knows which folder to change.
	executable() (string, error)
}

// systemUpdater is the real one.
type systemUpdater struct{}

// SystemUpdater is the updater the app uses. It is exported so main can pass it in.
func SystemUpdater() updater { return systemUpdater{} }

// LastUpdateError is what the helper wrote if it could not finish an update, read once at start.
func LastUpdateError() string {
	path := filepath.Join(os.TempDir(), "CherryUpdater-error.txt")
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	_ = os.Remove(path)
	return string(raw)
}

func (systemUpdater) download(ctx context.Context, version, dir string) (string, error) {
	return update.Download(ctx, version, dir)
}

// install writes the helper from the update zip into a temporary folder and starts it from there. It runs
// outside the app folder so the app folder can change while the helper is still running, and it stays in the
// temporary folder rather than deleting itself, which Windows will not allow for a running program.
func (systemUpdater) install(pid int, version, zipPath, dir string) error {
	helper, err := extractHelper(zipPath)
	if err != nil {
		return err
	}
	cmd := exec.Command(helper, "-pid", fmt.Sprint(pid), "-zip", zipPath, "-dir", dir, "-version", version)
	return cmd.Start()
}

func (systemUpdater) executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// extractHelper writes the updater program from the update zip into the temporary folder and returns its path.
// Only the one named file is taken, so a zip cannot run anything else.
//
// The copy gets a unique name. A previous update's helper can still be exiting (Windows keeps its file locked
// until it is gone), so writing over a fixed name would make the next update fail for no good reason.
func extractHelper(zipPath string) (string, error) {
	tmp := filepath.Join(os.TempDir(), "CherryDesktop-update")
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return "", err
	}
	// Clear out copies left by earlier updates. Ones still in use simply stay until a later update.
	if old, _ := filepath.Glob(filepath.Join(tmp, "CherryUpdater*.exe")); len(old) > 0 {
		for _, f := range old {
			_ = os.Remove(f)
		}
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name != update.Helper {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return "", err
		}
		defer r.Close()
		stem := strings.TrimSuffix(update.Helper, ".exe")
		to := filepath.Join(tmp, fmt.Sprintf("%s-%d-%d.exe", stem, os.Getpid(), time.Now().UnixNano()))
		out, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
		if err != nil {
			return "", err
		}
		if _, err := io.Copy(out, r); err != nil {
			out.Close()
			return "", err
		}
		if err := out.Close(); err != nil {
			return "", err
		}
		return to, nil
	}
	return "", fmt.Errorf("the update has no updater program in it")
}

// waitingLines is true while a run is queued or still waiting to be sent, so an update cannot cut one off.
func (c *Core) waitingLines() bool {
	for _, l := range c.lines {
		if l.status == stPending || l.status == stHeld || l.status == stUndoing {
			return true
		}
	}
	return false
}

// UpdateNow downloads the newer version and puts it in place, then restarts on it.
// It runs in the background; the window follows it through ui.update.
func (c *Core) UpdateNow() string {
	c.mu.Lock()
	version := c.newVersion
	if version == "" {
		c.mu.Unlock()
		return "There is no newer version to install."
	}
	if c.updating != "" {
		c.mu.Unlock()
		return "An update is already being installed."
	}
	if c.o.UpdateDir == "" || c.o.Updater == nil {
		c.mu.Unlock()
		return "This build cannot install updates. Get the new version from the releases page."
	}
	if c.q.Len() > 0 || c.waitingLines() {
		c.mu.Unlock()
		return "You have runs still being sent. Install the update in a moment, when they are in."
	}
	c.updating, c.updateErr, c.updatePercent = version, "", 0
	c.mu.Unlock()
	c.emit()

	go c.installUpdate(version)
	return ""
}

func (c *Core) installUpdate(version string) {
	zipPath, err := c.o.Updater.download(c.ctx, version, c.o.UpdateDir)
	if err != nil {
		c.updateFailed(version, err)
		return
	}
	exe, err := c.o.Updater.executable()
	if err != nil {
		c.updateFailed(version, err)
		return
	}
	c.mu.Lock()
	c.updatePercent = 100
	c.mu.Unlock()
	c.emit()

	if err := c.o.Updater.install(os.Getpid(), version, zipPath, filepath.Dir(exe)); err != nil {
		c.updateFailed(version, err)
		return
	}
	c.o.Log.Info("update to %s is being installed; restarting", version)
	// The window closes so the helper can swap the files.
	if c.o.Quit != nil {
		c.o.Quit()
	}
}

// updateFailed clears the progress and keeps the reason for the window.
func (c *Core) updateFailed(version string, err error) {
	c.o.Log.Error("update to %s failed: %v", version, err)
	c.mu.Lock()
	c.updating, c.updateErr = "", err.Error()
	c.mu.Unlock()
	c.emit()
}

// announceUpdate says the app is on a new version, when the helper started it.
func (c *Core) announceUpdate() {
	if !c.o.Updated {
		return
	}
	c.toast("Cherry Desktop was updated to " + c.o.Version + ".")
}

// keep time imported for the helper's wait, which lives in cmd/updater.
var _ = time.Second
