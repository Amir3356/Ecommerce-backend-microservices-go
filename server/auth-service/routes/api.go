package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"auth-service/controller"
	"auth-service/middleware"
)

// API routes answer under /api/v1 (see bootstrap/app.go).
func API(route *routing.Router, cfg *config.Config) {
	route.Post("/auth/register", controller.Register)
	route.Post("/auth/login", controller.Login)
	// Both work with an expired access token, so they need only the
	// refresh token.
	route.Post("/auth/refresh", controller.Refresh)
	route.Post("/auth/logout", controller.Logout)

	route.Middleware(middleware.Authenticate).Group(func(route *routing.Router) {
		route.Get("/auth/me", controller.Me)
	})
}
