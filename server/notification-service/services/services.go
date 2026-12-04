package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"notification-service/repository"
	"notification-service/utils"
)

// Services is built once at startup and shared by every request.
type Services struct {
	Notifications *NotificationService
	// JWT checks access tokens with JWT_PUBLIC_KEY.
	JWT *utils.JWTVerifier
	// InternalKey is the shared secret other services send in the
	// X-Internal-Key header to reach the /internal routes.
	InternalKey string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Notifications: NewNotificationService(repository.NewNotificationRepository()),
		JWT:           utils.NewJWTVerifier(env),
		InternalKey:   utils.RequiredEnv(env, "INTERNAL_API_KEY"),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
