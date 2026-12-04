package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"search-service/controller"
	"search-service/middleware"
)

// API routes answer under /api/v1 (see bootstrap/app.go).
func API(route *routing.Router, cfg *config.Config) {
	// Anyone may search the catalogue.
	route.Get("/search", controller.Search)

	// product-service keeps the index in step through these. They need the
	// shared X-Internal-Key, and the gateway blocks /api/v1/internal/*.
	route.Middleware(middleware.InternalOnly{}).Group(func(route *routing.Router) {
		route.Put("/internal/search/products/{id}", controller.SyncProduct)
		route.Delete("/internal/search/products/{id}", controller.RemoveProduct)
	})
}
