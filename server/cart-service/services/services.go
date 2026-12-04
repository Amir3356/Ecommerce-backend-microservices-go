package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"

	"cart-service/repository"
	"cart-service/utils"
)

// Services is built once at startup and shared by every request.
type Services struct {
	Cart *CartService
	// JWT checks access tokens with JWT_PUBLIC_KEY.
	JWT *utils.JWTVerifier
}

func New(env *config.Env, app *laravel.App) Services {
	timeout := time.Duration(env.Int("SERVICE_TIMEOUT", 5)) * time.Second

	catalog := &CatalogClient{http: httpclient.
		BaseURL(utils.RequiredEnv(env, "PRODUCT_SERVICE_URL")).
		AcceptJSON().
		Timeout(timeout)}
	orders := &OrdersClient{http: httpclient.
		BaseURL(utils.RequiredEnv(env, "ORDER_SERVICE_URL")).
		AcceptJSON().
		Timeout(timeout)}

	return Services{
		Cart: NewCartService(repository.NewCartRepository(), catalog, orders),
		JWT:  utils.NewJWTVerifier(env),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
