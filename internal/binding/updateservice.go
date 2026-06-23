package binding

import (
	"go-wails-starter/internal/config"
	"go-wails-starter/internal/service"
)

type UpdateServiceBinding struct {
	inner *service.UpdateService
}

func NewUpdateServiceBinding(cfg *config.Config) *UpdateServiceBinding {
	return &UpdateServiceBinding{inner: service.NewUpdateService(cfg)}
}

func (s *UpdateServiceBinding) SetChecker(fn func() error) { s.inner.SetChecker(fn) }

func (s *UpdateServiceBinding) GetVersion() string      { return s.inner.GetVersion() }
func (s *UpdateServiceBinding) CheckAndInstall() string { return s.inner.CheckAndInstall() }
