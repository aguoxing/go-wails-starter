package service

import "go-wails-starter/internal/config"

// UpdateService exposes update-related functionality to the frontend.
// The checkFn is injected by the binding layer after the updater is ready.
type UpdateService struct {
	cfg     *config.Config
	checkFn func() error
}

func NewUpdateService(cfg *config.Config) *UpdateService {
	return &UpdateService{cfg: cfg}
}

// SetChecker stores the function used by CheckAndInstall. Call once, after the
// Wails updater has been initialised.
func (s *UpdateService) SetChecker(fn func() error) {
	s.checkFn = fn
}

// GetVersion returns the currently running version string.
func (s *UpdateService) GetVersion() string {
	return s.cfg.App.Version
}

// CheckAndInstall triggers the full update flow. Returns an empty string on
// success / up-to-date, or an error message on failure.
func (s *UpdateService) CheckAndInstall() string {
	if s.cfg.Update.Provider == "" {
		return "update not configured"
	}
	if s.checkFn == nil {
		return "updater not initialised"
	}
	if err := s.checkFn(); err != nil {
		return err.Error()
	}
	return ""
}
