package app

import (
	"embed"
	"log/slog"
	"strconv"
	"time"

	"go-wails-starter/internal/binding"
	"go-wails-starter/internal/config"
	"go-wails-starter/internal/logger"
	"go-wails-starter/internal/updater"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// New creates and configures a new Wails application. If cfg is nil, sensible
// defaults are used.
func New(assets embed.FS, cfg *config.Config) *application.App {
	if cfg == nil {
		cfg = config.Default()
	}

	// Register typed events for the binding generator
	application.RegisterEvent[string]("time")
	application.RegisterEvent[*updater.UpdateInfo]("update:available")

	wailsApp := application.New(application.Options{
		Name:        cfg.App.Name,
		Description: cfg.App.Description,
		Services:    binding.AllServices(cfg),
		Logger:  slog.New(logger.NewSlogHandler()),
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// Create the main window
	bgColour := parseHexColour(cfg.Window.BackgroundColor)
	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: cfg.Window.Title,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: bgColour,
		URL:              cfg.Window.URL,
	})

	// Emit the current time as an event every second
	go func() {
		for {
			now := time.Now().Format(time.RFC1123)
			wailsApp.Event.Emit("time", now)
			time.Sleep(time.Second)
		}
	}()

	// Auto-check for updates on startup when enabled
	if cfg.Update.AutoCheck && cfg.Update.APIURL != "" {
		go func() {
			// Small delay so the frontend has time to register listeners
			time.Sleep(2 * time.Second)
			info, err := updater.Check(cfg.Update.APIURL, cfg.App.VersionCode)
			if err != nil {
				logger.Warn().Err(err).Msg("auto-update check failed")
				return
			}
			if info != nil && info.HasUpdate {
				logger.Info().
					Str("version", info.Version).
					Int("version_code", info.VersionCode).
					Bool("force", info.Force).
					Msg("update available")
				wailsApp.Event.Emit("update:available", info)
			}
		}()
	}

	return wailsApp
}

// parseHexColour converts a hex colour string (e.g. "#1B2636") to application.RGBA.
// Returns black (fully opaque) on parse failure.
func parseHexColour(hex string) application.RGBA {
	if len(hex) == 0 || hex[0] != '#' {
		return application.NewRGB(0, 0, 0)
	}
	hex = hex[1:]
	if len(hex) != 6 {
		return application.NewRGB(0, 0, 0)
	}
	r, err := strconv.ParseUint(hex[0:2], 16, 8)
	if err != nil {
		return application.NewRGB(0, 0, 0)
	}
	g, err := strconv.ParseUint(hex[2:4], 16, 8)
	if err != nil {
		return application.NewRGB(0, 0, 0)
	}
	b, err := strconv.ParseUint(hex[4:6], 16, 8)
	if err != nil {
		return application.NewRGB(0, 0, 0)
	}
	return application.NewRGB(uint8(r), uint8(g), uint8(b))
}
