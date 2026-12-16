package core

import (
	"archive/zip"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cherry-desktop/internal/steam"
	"cherry-desktop/internal/update"
)

// fakeUpdater records what the core asks for instead of fetching or starting anything.
type fakeUpdater struct {
	downloadErr error
	installErr  error
	installed   bool
	dir         string
}

func (f *fakeUpdater) download(_ context.Context, _ string, dir string) (string, error) {
	if f.downloadErr != nil {
		return "", f.downloadErr
	}
	f.dir = dir
	return filepath.Join(dir, update.Zip), nil
}

func (f *fakeUpdater) install(_ int, _, _, _ string) error {
	if f.installErr != nil {
		return f.installErr
	}
	f.installed = true
	return nil
}

func (f *fakeUpdater) executable() (string, error) {
	return filepath.Join("C:", "CherryDesktop", "CherryDesktop.exe"), nil
}

func newUpdatingCore(t *testing.T, up *fakeUpdater) *Core {
	t.Helper()
	c := New(Options{DataDir: t.TempDir(), Version: "0.2.0", NoSync: true, UpdateDir: t.TempDir(), Updater: up,
		Notify: quiet{}, Hotkey: noKeys{}, SteamEnv: func() steam.Env { return steam.Env{} }})
	c.newVersion = "1.0.0"
	return c
}

func TestUpdateNowInstallsAndQuits(t *testing.T) {
	up := &fakeUpdater{}
	c := newUpdatingCore(t, up)
	quit := make(chan struct{}, 1)
	c.o.Quit = func() { quit <- struct{}{} }

	if msg := c.UpdateNow(); msg != "" {
		t.Fatal(msg)
	}
	select {
	case <-quit:
	case <-time.After(3 * time.Second):
		t.Fatal("the app did not close for the helper")
	}
	if !up.installed {
		t.Fatal("the update was not installed")
	}
	if u := c.Snapshot().Update; u.Version != "1.0.0" || u.Percent != 100 {
		t.Fatalf("%+v", u)
	}
}

func TestUpdateNowReportsFailures(t *testing.T) {
	up := &fakeUpdater{downloadErr: errors.New("the download is not signed by Cherry")}
	c := newUpdatingCore(t, up)
	if msg := c.UpdateNow(); msg != "" {
		t.Fatal(msg)
	}
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if u := c.Snapshot().Update; u.Version == "" && u.Error != "" {
			if u.Error != "the download is not signed by Cherry" {
				t.Fatal(u.Error)
			}
			if c.Snapshot().NewVersion != "1.0.0" {
				t.Fatal("the offer should stay so the player can try again")
			}
			return
		}
	}
	t.Fatal("the failure was not shown")
}

func TestUpdateWithoutUpdaterIsRefused(t *testing.T) {
	c := New(Options{DataDir: t.TempDir(), Version: "0.2.0", NoSync: true, Notify: quiet{}, Hotkey: noKeys{}, SteamEnv: func() steam.Env { return steam.Env{} }})
	c.newVersion = "1.0.0"
	if msg := c.UpdateNow(); msg == "" {
		t.Fatal("should say this build cannot install updates")
	}
}

// extractHelper takes only the named helper out of the zip.
func TestExtractHelper(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, update.Zip)
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range map[string]string{update.App: "app", update.Helper: "helper", "other.exe": "other"} {
		w, _ := zw.Create(name)
		w.Write([]byte(body))
	}
	zw.Close()
	f.Close()

	got, err := extractHelper(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(got) == update.Helper || !strings.HasPrefix(filepath.Base(got), "CherryUpdater-") {
		t.Fatal("the helper copy should have a unique name:", got)
	}
	if raw, _ := os.ReadFile(got); string(raw) != "helper" {
		t.Fatal(string(raw))
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(got), "other.exe")); err == nil {
		t.Fatal("other files must not be written")
	}
}
