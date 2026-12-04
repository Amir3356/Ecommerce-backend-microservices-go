package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"category-service/repository"
	"category-service/utils"
)

// Services is built once at startup and shared by every request.
type Services struct {
	Categories *CategoryService
	// JWT checks access tokens with JWT_PUBLIC_KEY.
	JWT *utils.JWTVerifier
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Categories: NewCategoryService(repository.NewCategoryRepository()),
		JWT:        utils.NewJWTVerifier(env),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
