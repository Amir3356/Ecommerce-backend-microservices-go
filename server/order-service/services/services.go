package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"

	"order-service/repository"
	"order-service/utils"
)

// Services is built once at startup and shared by every request.
type Services struct {
	Orders        *OrderService
	Notifications *NotificationClient
	// JWT checks access tokens with JWT_PUBLIC_KEY.
	JWT *utils.JWTVerifier
	// InternalKey is the shared secret other services send in the
	// X-Internal-Key header to reach the /internal routes.
	InternalKey string
}

func New(env *config.Env, app *laravel.App) Services {
	internalKey := utils.RequiredEnv(env, "INTERNAL_API_KEY")
	timeout := time.Duration(env.Int("SERVICE_TIMEOUT", 5)) * time.Second

	catalog := &CatalogClient{http: httpclient.
		BaseURL(utils.RequiredEnv(env, "PRODUCT_SERVICE_URL")).
		AcceptJSON().
		Timeout(timeout)}

	inventory := &InventoryClient{http: httpclient.
		BaseURL(utils.RequiredEnv(env, "INVENTORY_SERVICE_URL")).
		Header("X-Internal-Key", internalKey).
		AcceptJSON().
		Timeout(timeout)}

	return Services{
		Orders:        NewOrderService(repository.NewOrderRepository(), catalog, inventory),
		Notifications: newNotificationClient(env.String("NOTIFICATION_SERVICE_URL", ""), internalKey),
		JWT:           utils.NewJWTVerifier(env),
		InternalKey:   internalKey,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
