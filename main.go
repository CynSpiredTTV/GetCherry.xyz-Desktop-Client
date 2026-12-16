package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"

	"cherry-desktop/internal/autostart"
	"cherry-desktop/internal/config"
	"cherry-desktop/internal/core"
	"cherry-desktop/internal/logx"
	"cherry-desktop/internal/notify"
	"cherry-desktop/internal/secret"
	"cherry-desktop/internal/update"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// autoUpdate is the test copy's stand-in for pressing Update now. It waits for the version check to find the
// fake release, then presses it. Only CHERRY_DESKTOP_UPDATE_NOW starts it, and only a test copy sets that.
func autoUpdate(app *App, logger *logx.Logger) {
	for i := 0; i < 300; i++ {
		time.Sleep(200 * time.Millisecond)
		if app.core.Snapshot().NewVersion == "" {
			continue
		}
		logger.Info("test auto-update: pressing Update now")
		if msg := app.core.UpdateNow(); msg != "" {
			logger.Info("test auto-update: %s", msg)
			continue
		}
		return
	}
	logger.Info("test auto-update: gave up waiting for the version check")
}

//go:embed all:frontend/dist
var assets embed.FS

// version must stay a var: the release build sets it with -ldflags "-X main.version=0.2.0".
var version = "1.0.0"

func main() {
	flag := func(name string) bool {
		return slices.Contains(os.Args[1:], "--"+name) || slices.Contains(os.Args[1:], "-"+name)
	}

	dataDir, err := config.Dir()
	if err != nil {
		log.Fatal(err)
	}
	logger, err := logx.Open(dataDir)
	if err != nil {
		log.Print("no log file: ", err)
		logger = nil
	}
	if msg := core.LastUpdateError(); msg != "" && logger != nil {
		logger.Error("last update failed: %s", msg)
	}

	// A test copy (CHERRY_DESKTOP_DATA_DIR) has its own credential and may run beside the real app.
	suffix := ""
	updateFile := update.File
	if os.Getenv("CHERRY_DESKTOP_DATA_DIR") != "" {
		suffix = " [test]"
		// Only a test copy may point the update check somewhere else, so a local fake release can be tried
		// without publishing anything. The real app always uses GitHub.
		if u := os.Getenv("CHERRY_DESKTOP_UPDATE_URL"); u != "" {
			updateFile = u
		}
		if b := os.Getenv("CHERRY_DESKTOP_UPDATE_BASE"); b != "" {
			update.SetBase(b)
		}
	}

	app := &App{log: logger, dataDir: dataDir, minimized: flag("minimized")}
	// Lets the update test press Update now for me, so the whole flow can run without a person clicking.
	if os.Getenv("CHERRY_DESKTOP_UPDATE_NOW") != "" {
		go autoUpdate(app, logger)
	}
	var launch func(string) error // nil opens the link
	// set by test runs, which must not start the game; CHERRY_DESKTOP_LAUNCH=1 lets a test copy start it for hand testing
	if os.Getenv("CHERRY_DESKTOP_NO_BROWSER") != "" && os.Getenv("CHERRY_DESKTOP_LAUNCH") == "" {
		launch = func(link string) error { logger.Info("would open %s", link); return nil }
	}
	app.core = core.New(core.Options{
		UpdateURL: updateFile,
		UpdateDir: filepath.Join(dataDir, "update"),
		Updater:   core.SystemUpdater(),
		Updated:   flag("updated"),
		Quit:      func() { runtime.Quit(app.ctx) },

		Launch:  launch,
		DataDir: dataDir,
		Version: version,
		Dev:     flag("dev"),
		Log:     logger,
		OnUI:    app.emit,
		Notify:  notify.New(logger.Error),
		Secret: func(server string) secret.Store {
			target := "Cherry Desktop/key"
			if server != config.DefaultServer {
				target += " (" + server + ")"
			}
			return secret.New(target + suffix)
		},
		Autostart: func(on bool) error {
			exe, err := os.Executable()
			if err != nil {
				return err
			}
			return autostart.Set(on, exe)
		},
	})

	width, height := 1280, 860
	if w := app.core.Window(); w != nil && w.W >= 960 && w.H >= 640 {
		width, height = w.W, w.H
	}
	state := options.Normal
	if app.minimized {
		state = options.Minimised
	}

	err = wails.Run(&options.App{
		Title:            "Cherry Desktop",
		Width:            width,
		Height:           height,
		MinWidth:         960,
		MinHeight:        640,
		WindowStartState: state,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 0x15, G: 0x11, B: 0x15, A: 255},
		OnStartup:        app.startup,
		OnBeforeClose:    app.beforeClose,
		OnShutdown:       app.shutdown,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               "xyz.getcherry.desktop" + suffix,
			OnSecondInstanceLaunch: app.secondInstance,
		},
		Windows: &windows.Options{
			Theme:               windows.Dark,
			WebviewUserDataPath: filepath.Join(dataDir, "webview"),
		},
		Bind: []interface{}{app},
	})
	if err != nil {
		logger.Error("window: %v", err)
		log.Fatal(err)
	}
}
