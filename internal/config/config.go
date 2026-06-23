package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/adrg/xdg"
	"gopkg.in/yaml.v3"
)

const configFileName = "config.yaml"

const (
	CloseBehaviourQuit     = "quit"
	CloseBehaviourMinimize = "minimize"
)

type Config struct {
	App     AppConfig     `yaml:"app"     json:"app"`
	Window  WindowConfig  `yaml:"window"  json:"window"`
	Tray    TrayConfig    `yaml:"tray"    json:"tray"`
	Startup StartupConfig `yaml:"startup" json:"startup"`
	Log     LogConfig     `yaml:"log"     json:"log"`
	Update  UpdateConfig  `yaml:"update"  json:"update"`
}

type AppConfig struct {
	Name        string `yaml:"name"        json:"name"`
	Description string `yaml:"description" json:"description"`
	Version     string `yaml:"version"     json:"version"`
}

type WindowConfig struct {
	Title           string `yaml:"title"             json:"title"`
	URL             string `yaml:"url"               json:"url"`
	BackgroundColor string `yaml:"background_colour" json:"backgroundColor"`
}

type TrayConfig struct {
	// "quit" = exit app, no tray icon. "minimize" = hide to tray.
	CloseBehaviour string `yaml:"close_behaviour" json:"closeBehaviour"`
	Tooltip        string `yaml:"tooltip"         json:"tooltip"`
}

type StartupConfig struct {
	Enabled int `yaml:"enabled" json:"enabled"`
}

const (
	UpdateProviderGitHub = "github"
	UpdateProviderCustom = "custom"
)

type UpdateConfig struct {
	// "github", "custom", or "" (disabled).
	Provider   string `yaml:"provider"    json:"provider"`
	Repository string `yaml:"repository" json:"repository"`
	APIURL     string `yaml:"api_url"    json:"apiUrl"`
	AutoCheck  int    `yaml:"auto_check" json:"autoCheck"`
}

type LogConfig struct {
	Level      string `yaml:"level"       json:"level"`
	File       string `yaml:"file"        json:"file"`
	WailsFile  string `yaml:"wails_file"  json:"wailsFile"`
	MaxSize    int    `yaml:"max_size"    json:"maxSize"`
	MaxBackups int    `yaml:"max_backups" json:"maxBackups"`
	MaxAge     int    `yaml:"max_age"     json:"maxAge"`
	Compress   int    `yaml:"compress"    json:"compress"`
	Console    int    `yaml:"console"     json:"console"`
}

func Default() *Config {
	return &Config{
		App: AppConfig{
			Name:        "go-wails-starter",
			Description: "A demo of using raw HTML & CSS",
			Version:     "0.0.1",
		},
		Window: WindowConfig{
			Title:           "Window 1",
			URL:             "/",
			BackgroundColor: "#1B2636",
		},
		Tray: TrayConfig{
			CloseBehaviour: CloseBehaviourMinimize,
			Tooltip:        "go-wails-starter",
		},
		Startup: StartupConfig{
			Enabled: 0,
		},
		Log: LogConfig{
			Level:      "debug",
			File:       defaultLogPath(),
			MaxSize:    10,
			MaxBackups: 5,
			MaxAge:     30,
			Compress:   1,
			Console:    1,
		},
		Update: UpdateConfig{
			Provider:  "",
			AutoCheck: 0,
		},
	}
}

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func defaultLogPath() string {
	return filepath.Join(exeDir(), "logs", "app.log")
}

// Load reads path and merges it on top of Default(). Missing file → Default().
func Load(path string) (*Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("read config: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	return cfg, nil
}

func LocalConfigPath() string {
	return filepath.Join(exeDir(), "configs", configFileName)
}

func XDGConfigPath() (string, error) {
	return xdg.ConfigFile(filepath.Join("go-wails-starter", configFileName))
}

// ResolveConfigPath returns the config path. Priority: local configs/ dir >
// XDG user directory > local (Load will return Defaults if it doesn't exist).
func ResolveConfigPath() string {
	if _, err := os.Stat(LocalConfigPath()); err == nil {
		return LocalConfigPath()
	}
	if p, err := XDGConfigPath(); err == nil {
		return p
	}
	return LocalConfigPath()
}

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
