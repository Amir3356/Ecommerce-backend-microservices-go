package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"

	"payment-service/repository"
	"payment-service/utils"
)

// Services is built once at startup and shared by every request.
type Services struct {
	Payments      *PaymentService
	Notifications *NotificationClient
	// JWT checks access tokens with JWT_PUBLIC_KEY.
	JWT *utils.JWTVerifier
}

func New(env *config.Env, app *laravel.App) Services {
	orders := &OrdersClient{
		http: httpclient.
			BaseURL(utils.RequiredEnv(env, "ORDER_SERVICE_URL")).
			AcceptJSON().
			Timeout(time.Duration(env.Int("SERVICE_TIMEOUT", 5)) * time.Second),
		internalKey: utils.RequiredEnv(env, "INTERNAL_API_KEY"),
	}

	return Services{
		Payments: NewPaymentService(
			repository.NewPaymentRepository(),
			orders,
			FakeGateway{},
			utils.RequiredEnv(env, "PAYMENT_CURRENCY"),
		),
		Notifications: newNotificationClient(
			env.String("NOTIFICATION_SERVICE_URL", ""),
			utils.RequiredEnv(env, "INTERNAL_API_KEY"),
		),
		JWT: utils.NewJWTVerifier(env),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
