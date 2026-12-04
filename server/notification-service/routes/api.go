package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"notification-service/controller"
	"notification-service/middleware"
)

// API routes answer under /api/v1 (see bootstrap/app.go).
func API(route *routing.Router, cfg *config.Config) {
	// Users read their own notifications with a token from the auth-service.
	user := route.Middleware(middleware.Authenticate{})
	user.Resource("notifications", routing.Resource{
		Index:     controller.Index,
		Show:      controller.Show,
		Parameter: "id",
	})
	user.Post("/notifications/{id}/read", controller.MarkRead)

	// Called by auth-, order- and payment-service, with the shared X-Internal-Key.
	route.Prefix("/internal").
		Middleware(middleware.InternalOnly{}).
		Post("/notifications", controller.Send)
}
