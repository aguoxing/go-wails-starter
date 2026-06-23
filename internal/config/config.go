// Package config provides YAML-based application configuration with sensible
// defaults. It uses the XDG Base Directory specification for cross-platform
// config file resolution (via github.com/adrg/xdg, already a project dependency).
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/adrg/xdg"
	"gopkg.in/yaml.v3"
)

// configFileName is the name of the YAML config file relative to a configs dir.
const configFileName = "config.yaml"

// Config is the top-level application configuration.
type Config struct {
	App    AppConfig    `yaml:"app"`
	Window WindowConfig `yaml:"window"`
	Log    LogConfig    `yaml:"log"`
	Update UpdateConfig `yaml:"update"`
}

// AppConfig contains general application metadata.
type AppConfig struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	VersionCode int    `yaml:"version_code"` // build number for update checking
}

// WindowConfig defines the main window appearance and behaviour.
type WindowConfig struct {
	Title           string `yaml:"title"`
	URL             string `yaml:"url"`
	Width           int    `yaml:"width"`
	Height          int    `yaml:"height"`
	BackgroundColor string `yaml:"background_colour"` // hex, e.g. "#1B2636"
}

// UpdateConfig configures the auto-update feature.
type UpdateConfig struct {
	// APIURL is the endpoint for checking updates. Empty = update disabled.
	APIURL string `yaml:"api_url"`
	// AutoCheck enables automatic update check on startup.
	AutoCheck bool `yaml:"auto_check"`
}

// LogConfig controls the zerolog output and rotation. Wails internal logs can
// be directed to a separate file via WailsFile.
type LogConfig struct {
	Level      string `yaml:"level"`       // debug, info, warn, error, fatal, panic
	File       string `yaml:"file"`        // business log file; empty = disable file logging
	WailsFile  string `yaml:"wails_file"`  // Wails internal log file; empty = share File
	MaxSize    int    `yaml:"max_size"`    // MB before rotation (default 10)
	MaxBackups int    `yaml:"max_backups"` // old files to keep (default 5)
	MaxAge     int    `yaml:"max_age"`     // days to keep (default 30)
	Compress   bool   `yaml:"compress"`    // gzip rotated files
	Console    bool   `yaml:"console"`     // also write to stderr
}

// Default returns a fully populated Config with sensible defaults.
func Default() *Config {
	return &Config{
		App: AppConfig{
			Name:        "go-wails-starter",
			Description: "A demo of using raw HTML & CSS",
			VersionCode: 0,
		},
		Window: WindowConfig{
			Title:           "Window 1",
			URL:             "/",
			Width:           1024,
			Height:          768,
			BackgroundColor: "#1B2636",
		},
		Log: LogConfig{
			Level:      "debug",
			File:       defaultLogPath(),
			WailsFile:  "",
			MaxSize:    10,
			MaxBackups: 5,
			MaxAge:     30,
			Compress:   true,
			Console:    true,
		},
		Update: UpdateConfig{
			APIURL:    "",
			AutoCheck: false,
		},
	}
}

// exeDir returns the directory containing the current executable.
func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

// defaultLogPath returns the log file path relative to the executable.
// Logs are written to {exe_dir}/logs/app.log by default.
func defaultLogPath() string {
	return filepath.Join(exeDir(), "logs", "app.log")
}

// Load reads a YAML config file from path. Fields not present in the file
// retain their default values (merge, not replace). If the file does not
// exist it returns Default() without error.
func Load(path string) (*Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("read config: %w", err)
	}

	// Unmarshal into the defaults so missing keys keep default values.
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	return cfg, nil
}

// LocalConfigPath returns the config file path relative to the executable.
// This is the first location checked so packaged apps work out of the box
// when configs/config.yaml is placed alongside the binary.
func LocalConfigPath() string {
	return filepath.Join(exeDir(), "configs", configFileName)
}

// XDGConfigPath returns the platform-appropriate config file location using
// the XDG specification.
//
//	Linux:   ~/.config/go-wails-starter/config.yaml
//	macOS:   ~/Library/Application Support/go-wails-starter/config.yaml
//	Windows: %LOCALAPPDATA%/go-wails-starter/config.yaml
func XDGConfigPath() (string, error) {
	return xdg.ConfigFile(filepath.Join("go-wails-starter", configFileName))
}

// ResolveConfigPath resolves the config file path with the following
// priority:
//  1. {exe_dir}/configs/config.yaml          — alongside the binary
//  2. {XDG_CONFIG_HOME}/go-wails-starter/config.yaml  — user-level
//
// The resolved path is returned (the file may still not exist — Load handles
// that gracefully by returning defaults).
func ResolveConfigPath() string {
	// 1. Check alongside the executable
	local := LocalConfigPath()
	if _, err := os.Stat(local); err == nil {
		return local
	}

	// 2. Fall back to XDG path
	xdgPath, err := XDGConfigPath()
	if err == nil {
		return xdgPath
	}

	// 3. Return local anyway (Load will return defaults)
	return local
}

// Save writes the config to the specified path as YAML.
func Save(path string, cfg *Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	return os.WriteFile(path, data, 0o644)
}
