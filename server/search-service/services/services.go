package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"

	"search-service/repository"
	"search-service/utils"
)

// Services is built once at startup and shared by every request.
type Services struct {
	Search *SearchService
	// InternalKey is the shared secret product-service sends in the
	// X-Internal-Key header to keep the search index in step.
	InternalKey string
}

func New(env *config.Env, app *laravel.App) Services {
	catalog := &CatalogClient{http: httpclient.
		BaseURL(utils.RequiredEnv(env, "PRODUCT_SERVICE_URL")).
		AcceptJSON().
		Timeout(time.Duration(env.Int("SERVICE_TIMEOUT", 5)) * time.Second)}

	return Services{
		Search:      NewSearchService(repository.NewProductRepository(), catalog),
		InternalKey: utils.RequiredEnv(env, "INTERNAL_API_KEY"),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
