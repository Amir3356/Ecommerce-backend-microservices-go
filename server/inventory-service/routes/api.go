package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"inventory-service/controller"
	"inventory-service/middleware"
)

// API routes answer under /api/v1 (see bootstrap/app.go).
func API(route *routing.Router, cfg *config.Config) {
	// Every inventory route needs a valid token from the auth-service.
	route.Middleware(middleware.Authenticate{}).Resource("inventory", routing.Resource{
		Index:     controller.Index,
		Store:     controller.Store,
		Show:      controller.Show,
		Update:    controller.Update,
		Destroy:   controller.Destroy,
		Parameter: "id",
	})

	// Called by order-service only, with the shared X-Internal-Key.
	internal := route.Prefix("/internal/inventory").Middleware(middleware.InternalOnly{})
	internal.Post("/reserve", controller.Reserve)
	internal.Post("/release", controller.Release)
	internal.Post("/commit", controller.Commit)
}
