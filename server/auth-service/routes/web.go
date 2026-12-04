package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"auth-service/controller"
)

// Web routes run with a session cookie, which "Continue with Google" needs
// to check that Google's callback belongs to a login this browser started.
// They use the full /api/v1 path so the gateway sends them here too.
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/api/v1/auth/google/redirect", controller.GoogleRedirect)
	route.Get("/api/v1/auth/google/callback", controller.GoogleCallback)
}
