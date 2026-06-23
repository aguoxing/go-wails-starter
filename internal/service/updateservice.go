package service

import (
	"go-wails-starter/internal/config"
	"go-wails-starter/internal/updater"
)

// UpdateService exposes auto-update functionality to the frontend via Wails
// binding. It uses the external updater.exe binary for the actual file
// replacement (see ../go-wails-updater).
type UpdateService struct {
	cfg *config.Config
}

func NewUpdateService(cfg *config.Config) *UpdateService {
	return &UpdateService{cfg: cfg}
}

// CheckUpdate queries the third-party update API. Returns the update info or
// an error. The frontend should check info.HasUpdate before proceeding.
func (s *UpdateService) CheckUpdate(currentVersionCode int) (*updater.UpdateInfo, error) {
	return updater.Check(s.cfg.Update.APIURL, currentVersionCode)
}

// ApplyUpdate downloads the update package, verifies it, extracts it, and
// hands off to updater.exe. On success the current process exits.
func (s *UpdateService) ApplyUpdate(info updater.UpdateInfo) error {
	return updater.Apply(&info)
}
