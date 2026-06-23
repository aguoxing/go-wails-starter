package service

import "go-wails-starter/internal/config"

// ApplyAutostart is injected by app.go. Called with true to register
// login-item launch, false to unregister.
var ApplyAutostart func(enabled bool) error

type ConfigService struct {
	cfg *config.Config
}

func NewConfigService(cfg *config.Config) *ConfigService {
	return &ConfigService{cfg: cfg}
}

func (c *ConfigService) GetAllConfig() config.Config { return *c.cfg }

func (c *ConfigService) GetApp() config.AppConfig { return c.cfg.App }

func (c *ConfigService) GetWindow() config.WindowConfig            { return c.cfg.Window }
func (c *ConfigService) UpdateWindow(v config.WindowConfig) string { c.cfg.Window = v; return c.save() }

func (c *ConfigService) GetTray() config.TrayConfig            { return c.cfg.Tray }
func (c *ConfigService) UpdateTray(v config.TrayConfig) string { c.cfg.Tray = v; return c.save() }

func (c *ConfigService) GetStartup() config.StartupConfig { return c.cfg.Startup }
func (c *ConfigService) UpdateStartup(v config.StartupConfig) string {
	c.cfg.Startup = v
	if ApplyAutostart != nil {
		_ = ApplyAutostart(v.Enabled != 0)
	}
	return c.save()
}

func (c *ConfigService) GetLog() config.LogConfig            { return c.cfg.Log }
func (c *ConfigService) UpdateLog(v config.LogConfig) string { c.cfg.Log = v; return c.save() }

func (c *ConfigService) GetUpdate() config.UpdateConfig            { return c.cfg.Update }
func (c *ConfigService) UpdateUpdate(v config.UpdateConfig) string { c.cfg.Update = v; return c.save() }

func (c *ConfigService) save() string {
	if err := config.Save(config.ResolveConfigPath(), c.cfg); err != nil {
		return err.Error()
	}
	return ""
}
