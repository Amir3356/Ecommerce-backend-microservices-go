package repository

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"payment-service/models"
)

// PaymentRepository is the only code that talks to the payments table.
type PaymentRepository struct{}

func NewPaymentRepository() *PaymentRepository {
	return &PaymentRepository{}
}

func (*PaymentRepository) Paginate(ctx context.Context, page pagination.Page, ownerID int64) (*pagination.Paginator[models.Payment], error) {
	return model.Query[models.Payment]().
		WhereEq("user_id", ownerID).
		Latest("id").
		Paginate(ctx, page)
}

func (*PaymentRepository) Find(ctx context.Context, id int64, ownerID int64) (models.Payment, error) {
	return model.Query[models.Payment]().
		WhereEq("id", id).
		WhereEq("user_id", ownerID).
		First(ctx)
}

func (*PaymentRepository) FindByIdempotencyKey(ctx context.Context, ownerID int64, key string) (models.Payment, error) {
	return model.Query[models.Payment]().
		WhereEq("user_id", ownerID).
		WhereEq("idempotency_key", key).
		First(ctx)
}

// HasPaid reports whether the order already has a successful payment.
func (*PaymentRepository) HasPaid(ctx context.Context, orderID int64) (bool, error) {
	return model.Query[models.Payment]().
		WhereEq("order_id", orderID).
		WhereEq("status", models.StatusPaid).
		Exists(ctx)
}

func (*PaymentRepository) Create(ctx context.Context, m *models.Payment) error {
	return model.Create(ctx, m)
}

func (*PaymentRepository) Update(ctx context.Context, m *models.Payment, values db.Values) error {
	return model.Update(ctx, m, values)
}
