package binding

import (
	"go-wails-starter/internal/config"
	"go-wails-starter/internal/service"
	"go-wails-starter/internal/updater"
)

// UpdateServiceBinding wraps service.UpdateService and exposes only the
// update-related methods to the frontend.
type UpdateServiceBinding struct {
	inner *service.UpdateService
}

func NewUpdateServiceBinding(cfg *config.Config) *UpdateServiceBinding {
	return &UpdateServiceBinding{inner: service.NewUpdateService(cfg)}
}

// CheckUpdate queries the third-party update API for new releases.
func (s *UpdateServiceBinding) CheckUpdate(currentVersionCode int) (*updater.UpdateInfo, error) {
	return s.inner.CheckUpdate(currentVersionCode)
}

// ApplyUpdate downloads, verifies and applies the update, then exits the app.
func (s *UpdateServiceBinding) ApplyUpdate(info updater.UpdateInfo) error {
	return s.inner.ApplyUpdate(info)
}
