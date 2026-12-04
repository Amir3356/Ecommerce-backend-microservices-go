package utils

import (
	"log/slog"

	"go.laravel.com/config"
)

// RequiredEnv reads a setting that server/.env must define, such as
// JWT_PUBLIC_KEY. There is no built-in fallback: when it is missing, the
// service logs a warning at startup and the calls that need it fail.
func RequiredEnv(env *config.Env, name string) string {
	value := env.String(name, "")
	if value == "" {
		slog.Warn(name + " is not set; define it in server/.env")
	}

	return value
}
