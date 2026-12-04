package utils

import (
	"os"
	"slices"
	"strings"

	"go.laravel.com/middleware"
)

// CORS decides which browser pages on other origins may call this service.
// With CORS_ALLOWED_ORIGINS set in server/.env (comma-separated, such as
// http://localhost:3000), only those origins may, and their requests may
// carry the login cookie. When it's empty, any origin may call, but without
// cookies.
func CORS() middleware.HandleCORS {
	var origins []string
	for _, origin := range strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			origins = append(origins, origin)
		}
	}
	// Sending cookies to any origin would let every website act as the
	// logged-in user, so "*" never gets credentials.
	if len(origins) == 0 || slices.Contains(origins, "*") {
		return middleware.HandleCORS{}
	}

	return middleware.HandleCORS{AllowedOrigins: origins, AllowCredentials: true}
}
