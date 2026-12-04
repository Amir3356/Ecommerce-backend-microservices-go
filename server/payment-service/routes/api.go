package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"payment-service/controller"
	"payment-service/middleware"
)

// API routes answer under /api/v1 (see bootstrap/app.go).
func API(route *routing.Router, cfg *config.Config) {
	// Every payments route needs a valid token from the auth-service.
	// Payments are a record of money moving, so they can't be edited or deleted.
	route.Middleware(middleware.Authenticate{}).Resource("payments", routing.Resource{
		Index:     controller.Index,
		Store:     controller.Store,
		Show:      controller.Show,
		Parameter: "id",
	})
}
