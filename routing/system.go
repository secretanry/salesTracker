package routing

import (
	"base/handlers"
)

func mountSystemRoutes(r *Route) {
	r.Clear()
	r.Get("/health", handlers.HealthCheck)
	r.Get("/health/ready", handlers.ReadinessCheck)
	r.Get("/health/live", handlers.LivenessCheck)
}
