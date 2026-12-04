package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"product-service/controller"
	"product-service/middleware"
)

// API routes answer under /api/v1 (see bootstrap/app.go).
func API(route *routing.Router, cfg *config.Config) {
	// Anyone may browse products.
	route.Resource("products", routing.Resource{
		Index:     controller.Index,
		Show:      controller.Show,
		Parameter: "id",
	})

	// Changing products needs a valid token from the auth-service.
	route.Middleware(middleware.Authenticate{}).Resource("products", routing.Resource{
		Store:     controller.Store,
		Update:    controller.Update,
		Destroy:   controller.Destroy,
		Parameter: "id",
	})
}
