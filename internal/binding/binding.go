// Package binding centralizes the registration of all application services
// that are exposed to the frontend via Wails binding mechanism.
//
// Each service gets a dedicated wrapper (e.g. GreetServiceBinding) that
// selectively exposes only the methods meant for the frontend. This ensures
// internal-only methods on the underlying service never generate bindings.
//
// To add a new bindable service:
//  1. Create its wrapper in a new file under this package (e.g. fooservice.go)
//  2. Register it in AllServices() below
package binding

import (
	"go-wails-starter/internal/config"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// upSvc holds the UpdateServiceBinding created during AllServices so callers
// (app.go) can inject runtime callbacks without importing the service package.
var upSvc *UpdateServiceBinding

// SetChecker injects the updater callback into the UpdateServiceBinding.
// Call once from app.go after the Wails updater has been initialised.
func SetChecker(fn func() error) {
	if upSvc != nil {
		upSvc.SetChecker(fn)
	}
}

// AllServices returns the complete list of services to be bound to the frontend.
func AllServices(cfg *config.Config) []application.Service {
	us := NewUpdateServiceBinding(cfg)
	upSvc = us

	return []application.Service{
		application.NewService(us),
		application.NewService(NewConfigServiceBinding(cfg)),
	}
}
