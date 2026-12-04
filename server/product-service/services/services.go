package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"product-service/repository"
	"product-service/utils"
)

// Services is built once at startup and shared by every request.
type Services struct {
	Products *ProductService
	// Search keeps search-service's index in step with the catalogue.
	Search *SearchClient
	// JWT checks access tokens with JWT_PUBLIC_KEY.
	JWT *utils.JWTVerifier
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Products: NewProductService(repository.NewProductRepository()),
		Search: newSearchClient(
			env.String("SEARCH_SERVICE_URL", ""),
			utils.RequiredEnv(env, "INTERNAL_API_KEY"),
			time.Duration(env.Int("SERVICE_TIMEOUT", 5))*time.Second,
		),
		JWT: utils.NewJWTVerifier(env),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
