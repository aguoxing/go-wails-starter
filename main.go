package main

import (
	"embed"
	"go-wails-starter/internal/app"
	"go-wails-starter/internal/config"
	"go-wails-starter/internal/logger"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

// main is the application entry point. It loads the YAML configuration,
// initialises the global logger, creates the Wails application, runs it,
// and logs any fatal error.
func main() {
	cfgPath := config.ResolveConfigPath()

	cfg, err := config.Load(cfgPath)
	if err != nil {
		// Can't use zerolog yet — fall back to stderr
		panic("load config: " + err.Error())
	}

	// Initialise the global zerolog logger from config
	logger.Init(logger.Config{
		Level:      cfg.Log.Level,
		File:       cfg.Log.File,
		WailsFile:  cfg.Log.WailsFile,
		MaxSize:    cfg.Log.MaxSize,
		MaxBackups: cfg.Log.MaxBackups,
		MaxAge:     cfg.Log.MaxAge,
		Compress:   cfg.Log.Compress,
		Console:    cfg.Log.Console,
	})

	defer logger.Sync()

	logger.Info().
		Str("config", cfgPath).
		Str("log_file", cfg.Log.File).
		Str("wails_log_file", cfg.Log.WailsFile).
		Msg("application starting")

	wailsApp := app.New(assets, cfg)

	if err := wailsApp.Run(); err != nil {
		// zerolog is available here since Init succeeded
		logger.Fatal().Err(err).Msg("application exited with error")
	}
}

// Note: the logger package re-exports zerolog convenience functions such as
// logger.Info(), logger.Debug(), logger.Error(), logger.Fatal() so you can
// use them anywhere without importing zerolog directly.
