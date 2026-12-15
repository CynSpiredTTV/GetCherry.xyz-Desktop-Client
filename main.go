package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"slices"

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
)

//go:embed all:frontend/dist
var assets embed.FS

// version must stay a var: the release build sets it with -ldflags "-X main.version=0.2.0".
var version = "0.2.0"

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

	// A test copy (CHERRY_DESKTOP_DATA_DIR) has its own credential and may run beside the real app.
	suffix := ""
	if os.Getenv("CHERRY_DESKTOP_DATA_DIR") != "" {
		suffix = " [test]"
	}

	app := &App{log: logger, dataDir: dataDir, minimized: flag("minimized")}
	var launch func(string) error                     // nil opens the link
	// set by test runs, which must not start the game; CHERRY_DESKTOP_LAUNCH=1 lets a test copy start it for hand testing
	if os.Getenv("CHERRY_DESKTOP_NO_BROWSER") != "" && os.Getenv("CHERRY_DESKTOP_LAUNCH") == "" {
		launch = func(link string) error { logger.Info("would open %s", link); return nil }
	}
	app.core = core.New(core.Options{
		UpdateURL: update.File,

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
