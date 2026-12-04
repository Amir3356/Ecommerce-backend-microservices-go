package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"order-service/controller"
	"order-service/middleware"
)

// API routes answer under /api/v1 (see bootstrap/app.go).
func API(route *routing.Router, cfg *config.Config) {
	// Customers: every route needs a valid token from the auth-service.
	// Orders are never deleted; a pending order is cancelled instead.
	customer := route.Middleware(middleware.Authenticate{})
	customer.Resource("orders", routing.Resource{
		Index:     controller.Index,
		Store:     controller.Store,
		Show:      controller.Show,
		Update:    controller.Update,
		Parameter: "id",
	})
	customer.Post("/orders/{id}/cancel", controller.Cancel)

	// Called by payment-service only, with the shared X-Internal-Key.
	internal := route.Prefix("/internal").Middleware(middleware.InternalOnly{})
	internal.Post("/orders/{id}/paid", controller.MarkPaid)
}
