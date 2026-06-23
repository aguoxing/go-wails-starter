package main

import (
	"embed"
	"go-wails-starter/internal/app"
	"go-wails-starter/internal/config"
	"go-wails-starter/internal/logger"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	cfgPath := config.ResolveConfigPath()

	cfg, err := config.Load(cfgPath)
	if err != nil {
		panic("load config: " + err.Error())
	}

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

	if err := app.New(assets, cfg).Run(); err != nil {
		logger.Fatal().Err(err).Msg("application exited with error")
	}
}
