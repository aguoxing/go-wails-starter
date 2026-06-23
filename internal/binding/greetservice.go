package binding

import "go-wails-starter/internal/service"

// GreetServiceBinding wraps service.GreetService and exposes only the
// methods intended for the frontend. Any additional exported methods on
// the underlying service will NOT be visible to the frontend.
type GreetServiceBinding struct {
	inner *service.GreetService
}

func NewGreetServiceBinding() *GreetServiceBinding {
	return &GreetServiceBinding{inner: &service.GreetService{}}
}

// Greet is the only method from GreetService exposed to the frontend.
func (g *GreetServiceBinding) Greet(name string) string {
	return g.inner.Greet(name)
}
