//go:build windows

// The helper that puts a downloaded update in place. The running app cannot replace its own file on Windows,
// so it copies this helper to a temporary folder, starts it there, and quits. The helper waits for the app to
// go, swaps the files, starts the new app, and leaves.
//
// It shows a small Cherry Updater window while it works, so the player sees what is happening instead of a
// console. That window is also where a failure is explained.
//
// It travels inside the update zip as CherryUpdater.exe, beside the app, and replaces the app-folder copy each update.
package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

func main() {
	runtime.LockOSThread() // the window must stay on the thread that made it

	pid := flag.Int("pid", 0, "the app's process id, to wait for")
	zipPath := flag.String("zip", "", "the downloaded update zip")
	dir := flag.String("dir", "", "the folder the app runs from")
	version := flag.String("version", "", "the version being installed, for the window title")
	flag.Parse()

	if *pid <= 0 || *zipPath == "" || *dir == "" {
		fail("the updater was started without what it needs")
	}

	// The window is shown straight away: the first thing the player sees after pressing Update now is not a
	// black box. If it cannot be made (a headless test run), the update still happens silently.
	w := newView(*version, *dir)
	done := make(chan struct{})
	go func() {
		defer close(done)
		work(w, *pid, *zipPath, *dir)
	}()

	if w.hwnd != 0 {
		// Until the work finishes the window stays open on a failure so the reason can be read; on success the
		// last line shows for a moment and the window closes by itself.
		go func() {
			<-done
			w.workDone()
		}()
		w.run()
	} else {
		<-done
	}
}

// work does the swap. It reports to the window as it goes.
func work(w *view, pid int, zipPath, dir string) {
	// Wait for the app to close, giving up after a minute so a stuck window cannot block the update forever.
	w.set("Waiting for Cherry Desktop to close…", 25)
	waitForExit(pid, time.Minute)

	app := filepath.Join(dir, "CherryDesktop.exe")
	old := app + ".old"
	w.set("Putting the new version in place…", 50)

	// A previous update may have left the old copy behind.
	_ = os.Remove(old)
	if err := os.Rename(app, old); err != nil {
		w.fail("The update could not start.", err.Error())
		failQuiet()
		return
	}

	// back puts the working copy back and starts it, so a failed update leaves the player with a window.
	back := func(msg, detail string) {
		w.set("The update could not be installed. Putting the old version back…", 0)
		_ = os.WriteFile(filepath.Join(os.TempDir(), "CherryUpdater-error.txt"), []byte(msg+": "+detail), 0o644)
		_ = os.Remove(app)
		if err := os.Rename(old, app); err != nil {
			w.fail(msg, "The old version could not be put back: "+err.Error())
			failQuiet()
			return
		}
		restart := exec.Command(app)
		restart.Dir = dir
		_ = restart.Start()
		w.fail(msg, detail)
	}

	if err := unzip(zipPath, dir, func(done, total int64) {
		// The bar moves from 50% to 90% while the zip is unpacked.
		pct := 50
		if total > 0 {
			pct = 50 + int(40*done/total)
		}
		w.set("Putting the new version in place…", pct)
	}); err != nil {
		back("The update could not be put in place.", err.Error())
		return
	}

	w.set("Starting Cherry Desktop…", 95)
	// Start the new version from the app folder. The old one stays until that works.
	next := exec.Command(app, "--updated")
	next.Dir = dir
	if err := next.Start(); err != nil {
		back("The new version could not be started.", err.Error())
		return
	}

	// The new app is running; the old copy and the zip are no longer needed.
	w.set("Finishing up…", 100)
	time.Sleep(2 * time.Second)
	_ = os.Remove(old)
	_ = os.Remove(zipPath)
	// A running program cannot delete itself. It is already in a temporary folder, so leave it there;
	// the app clears old copies out when it next updates.
}

// waitForExit blocks until the process is gone or the limit passes.
func waitForExit(pid int, limit time.Duration) {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return // already gone
	}
	defer windows.CloseHandle(h)
	windows.WaitForSingleObject(h, uint32(limit/time.Millisecond))
}

// unzip writes the update's files into dir, refusing paths that would escape it. report gets the bytes written
// so far and the total to write.
func unzip(from, dir string, report func(done, total int64)) error {
	z, err := zip.OpenReader(from)
	if err != nil {
		return err
	}
	defer z.Close()
	var total int64
	for _, f := range z.File {
		if !f.FileInfo().IsDir() {
			total += int64(f.UncompressedSize64)
		}
	}
	var done int64
	base := filepath.Clean(dir) + string(os.PathSeparator)
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name := filepath.Join(dir, filepath.FromSlash(f.Name))
		if !strings.HasPrefix(filepath.Clean(name)+string(os.PathSeparator), base) {
			return fmt.Errorf("the update has a file outside the app folder: %s", f.Name)
		}
		if err := extract(f, name); err != nil {
			return err
		}
		done += int64(f.UncompressedSize64)
		report(done, total)
	}
	return nil
}

// extract writes one file of the zip over the one in dir.
func extract(f *zip.File, to string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	tmp := to + ".new"
	w, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, r); err != nil {
		w.Close()
		os.Remove(tmp)
		return err
	}
	if err := w.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, to); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// fail records why the update stopped and exits without starting anything.
func fail(msg string) {
	_ = os.WriteFile(filepath.Join(os.TempDir(), "CherryUpdater-error.txt"), []byte(msg), 0o644)
	os.Exit(1)
}

// failQuiet exits after the window has already explained the failure.
func failQuiet() {
	os.Exit(1)
}
