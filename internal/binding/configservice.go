package binding

import (
	"go-wails-starter/internal/config"
	"go-wails-starter/internal/service"
)

// ConfigServiceBinding exposes each sub-config with Get/Update pairs.
// Program-managed sections (App) are read-only.
type ConfigServiceBinding struct {
	inner *service.ConfigService
}

func NewConfigServiceBinding(cfg *config.Config) *ConfigServiceBinding {
	return &ConfigServiceBinding{inner: service.NewConfigService(cfg)}
}

func (c *ConfigServiceBinding) GetAllConfig() config.Config { return c.inner.GetAllConfig() }

func (c *ConfigServiceBinding) GetApp() config.AppConfig { return c.inner.GetApp() }

func (c *ConfigServiceBinding) GetWindow() config.WindowConfig { return c.inner.GetWindow() }
func (c *ConfigServiceBinding) UpdateWindow(v config.WindowConfig) string {
	return c.inner.UpdateWindow(v)
}

func (c *ConfigServiceBinding) GetTray() config.TrayConfig            { return c.inner.GetTray() }
func (c *ConfigServiceBinding) UpdateTray(v config.TrayConfig) string { return c.inner.UpdateTray(v) }

func (c *ConfigServiceBinding) GetStartup() config.StartupConfig { return c.inner.GetStartup() }
func (c *ConfigServiceBinding) UpdateStartup(v config.StartupConfig) string {
	return c.inner.UpdateStartup(v)
}

func (c *ConfigServiceBinding) GetLog() config.LogConfig            { return c.inner.GetLog() }
func (c *ConfigServiceBinding) UpdateLog(v config.LogConfig) string { return c.inner.UpdateLog(v) }

func (c *ConfigServiceBinding) GetUpdate() config.UpdateConfig { return c.inner.GetUpdate() }
func (c *ConfigServiceBinding) UpdateUpdate(v config.UpdateConfig) string {
	return c.inner.UpdateUpdate(v)
}
