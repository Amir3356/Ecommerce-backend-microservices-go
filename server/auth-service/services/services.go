package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"auth-service/repository"
	"auth-service/utils"
)

// Services is built once at startup and shared by every request.
type Services struct {
	Auth          *AuthService
	Notifications *NotificationClient
	Google        GoogleSettings
}

// GoogleSettings says where "Continue with Google" sends the user back to.
// GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET and GOOGLE_REDIRECT_URI are read
// by the framework's social login itself.
type GoogleSettings struct {
	// FrontendURL is the frontend page the browser goes back to: logged
	// in (with the login cookies set) on success, or with "#error=..." on
	// failure. When empty, the callback answers with JSON instead (handy
	// for testing).
	FrontendURL string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Auth: NewAuthService(repository.NewUserRepository(), NewTokenService(env)),
		Notifications: newNotificationClient(
			env.String("NOTIFICATION_SERVICE_URL", ""),
			utils.RequiredEnv(env, "INTERNAL_API_KEY"),
		),
		Google: GoogleSettings{
			FrontendURL: env.String("GOOGLE_LOGIN_FRONTEND_URL", ""),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
