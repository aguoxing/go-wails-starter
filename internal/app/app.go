package app

import (
	"context"
	"embed"
	"log/slog"
	"strconv"
	"time"

	"go-wails-starter/internal/binding"
	"go-wails-starter/internal/config"
	"go-wails-starter/internal/logger"
	"go-wails-starter/internal/service"
	customupdater "go-wails-starter/internal/updater"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

// App holds the Wails application and shared resources.
type App struct {
	*application.App

	cfg *config.Config

	MainWindow *application.WebviewWindow
	Tray       *application.SystemTray
}

//go:embed appicon.png
var defaultTrayIcon []byte

var instance *App

func New(assets embed.FS, cfg *config.Config) *App {
	if instance != nil {
		return instance
	}
	if cfg == nil {
		cfg = config.Default()
	}

	trayActive := cfg.Tray.CloseBehaviour == config.CloseBehaviourMinimize

	macPolicy := application.ActivationPolicyRegular
	if trayActive {
		macPolicy = application.ActivationPolicyAccessory
	}

	wailsApp := application.New(application.Options{
		Name:        cfg.App.Name,
		Description: cfg.App.Description,
		Services:    binding.AllServices(cfg),
		Logger:      slog.New(logger.NewSlogHandler()),
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: !trayActive,
			ActivationPolicy: macPolicy,
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: trayActive,
		},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: trayActive,
		},
	})

	bgColour := parseHexColour(cfg.Window.BackgroundColor)
	mainWindow := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: cfg.Window.Title,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: bgColour,
		URL:              cfg.Window.URL,
	})

	app := &App{
		App:        wailsApp,
		cfg:        cfg,
		MainWindow: mainWindow,
	}
	instance = app

	// Apply autostart registration on startup.
	if cfg.Startup.Enabled != 0 {
		_ = app.Autostart.Enable()
	}
	service.ApplyAutostart = func(enabled bool) error {
		if enabled {
			return app.Autostart.Enable()
		}
		return app.Autostart.Disable()
	}

	if trayActive && len(defaultTrayIcon) > 0 {
		app.setupTray()
	}
	app.applyCloseBehaviour()

	if cfg.Update.Provider != "" {
		app.setupUpdater()
		binding.SetChecker(func() error {
			return app.Updater.CheckAndInstall(context.Background())
		})
	}

	app.setupMenu(cfg)

	return app
}

func Get() *App             { return instance }
func (a *App) Config() *config.Config { return a.cfg }

func (a *App) setupTray() {
	a.Tray = a.SystemTray.New()
	a.Tray.SetIcon(defaultTrayIcon)
	a.Tray.SetTooltip(a.cfg.Tray.Tooltip)

	// Left-click toggles the window without repositioning.
	a.Tray.OnClick(func() {
		if a.MainWindow.IsVisible() {
			a.MainWindow.Hide()
		} else {
			a.MainWindow.Show().Focus()
		}
	})

	trayMenu := a.NewMenu()
	trayMenu.Add("Show/Hide").OnClick(func(ctx *application.Context) {
		if a.MainWindow.IsVisible() {
			a.MainWindow.Hide()
		} else {
			a.MainWindow.Show().Focus()
		}
	})
	trayMenu.AddSeparator()
	trayMenu.Add("Quit").OnClick(func(ctx *application.Context) { a.Quit() })
	a.Tray.SetMenu(trayMenu)

	a.Tray.Run()
}

// applyCloseBehaviour hooks the window close event so "minimize" hides the
// window instead of exiting; "quit" does nothing (default behaviour).
func (a *App) applyCloseBehaviour() {
	if a.cfg.Tray.CloseBehaviour == config.CloseBehaviourQuit {
		return
	}
	a.MainWindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		a.MainWindow.Hide()
		e.Cancel()
	})
}

func (a *App) setupMenu(cfg *config.Config) {
	appMenu := a.Menu.New()
	a.Menu.SetApplicationMenu(appMenu)

	fileMenu := appMenu.AddSubmenu("File")
	if cfg.Update.Provider != "" {
		fileMenu.Add("Check for Updates…").OnClick(func(*application.Context) {
			go func() {
				if err := a.Updater.CheckAndInstall(context.Background()); err != nil {
					logger.Error().Err(err).Msg("updater: check failed")
				}
			}()
		})
		fileMenu.AddSeparator()
	}
	fileMenu.Add("Quit").OnClick(func(*application.Context) { a.Quit() })
}

func (a *App) setupUpdater() {
	var provider updater.Provider
	uc := a.cfg.Update

	switch uc.Provider {
	case config.UpdateProviderGitHub:
		gh, err := github.New(github.Config{
			Repository:    uc.Repository,
			ChecksumAsset: "SHA256SUMS",
		})
		if err != nil {
			logger.Error().Err(err).Msg("updater: github provider failed")
			return
		}
		provider = gh

	case config.UpdateProviderCustom:
		if uc.APIURL == "" {
			logger.Error().Msg("updater: custom provider api_url is empty")
			return
		}
		provider = customupdater.NewCustomProvider(uc.APIURL)

	default:
		logger.Error().Str("provider", uc.Provider).Msg("updater: unknown provider")
		return
	}

	cfg := updater.Config{
		CurrentVersion: a.cfg.App.Version,
		Providers:      []updater.Provider{provider},
	}
	if uc.AutoCheck != 0 {
		cfg.CheckInterval = 6 * time.Hour
	}

	if err := a.Updater.Init(cfg); err != nil {
		logger.Error().Err(err).Msg("updater: init failed")
	}

	for _, name := range []string{
		updater.EventUpdateAvailable,
		updater.EventDownloadProgress,
		updater.EventUpdateReady,
		updater.EventError,
	} {
		evt := name
		a.Event.On(evt, func(e *application.CustomEvent) {
			if evt == updater.EventDownloadProgress {
				return
			}
			logger.Info().Str("updater_event", evt).Msg("updater")
		})
	}
}

func parseHexColour(hex string) application.RGBA {
	if len(hex) != 7 || hex[0] != '#' {
		return application.NewRGB(0, 0, 0)
	}
	val, err := strconv.ParseUint(hex[1:], 16, 24)
	if err != nil {
		return application.NewRGB(0, 0, 0)
	}
	return application.NewRGB(uint8(val>>16), uint8(val>>8), uint8(val))
}
