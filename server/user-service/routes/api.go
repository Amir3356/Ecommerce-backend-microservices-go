package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"user-service/controller"
	"user-service/middleware"
)

// API routes answer under /api/v1 (see bootstrap/app.go).
func API(route *routing.Router, cfg *config.Config) {
	// Every profiles route needs a valid token from the auth-service.
	route.Middleware(middleware.Authenticate{}).Resource("profiles", routing.Resource{
		Index:     controller.Index,
		Store:     controller.Store,
		Show:      controller.Show,
		Update:    controller.Update,
		Destroy:   controller.Destroy,
		Parameter: "id",
	})
}
