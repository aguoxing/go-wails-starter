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

// AllServices returns the complete list of services to be bound to the frontend.
func AllServices(cfg *config.Config) []application.Service {
	return []application.Service{
		application.NewService(NewGreetServiceBinding()),
		application.NewService(NewUpdateServiceBinding(cfg)),
	}
}
