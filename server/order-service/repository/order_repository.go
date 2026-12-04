package repository

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"order-service/models"
)

// OrderRepository is the only code that talks to the orders and
// order_items tables.
type OrderRepository struct{}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{}
}

// Paginate lists one user's orders, newest first, with their items.
func (*OrderRepository) Paginate(ctx context.Context, page pagination.Page, ownerID int64) (*pagination.Paginator[models.Order], error) {
	return model.Query[models.Order]().
		With("items").
		WhereEq("user_id", ownerID).
		Latest("id").
		Paginate(ctx, page)
}

// Find returns one of the user's orders with its items.
func (*OrderRepository) Find(ctx context.Context, id int64, ownerID int64) (models.Order, error) {
	return model.Query[models.Order]().
		With("items").
		WhereEq("id", id).
		WhereEq("user_id", ownerID).
		First(ctx)
}

// FindForUpdate loads any order with its items and locks the order row
// until the transaction in ctx ends. Only internal calls use it.
func (*OrderRepository) FindForUpdate(ctx context.Context, id int64) (models.Order, error) {
	return model.Query[models.Order]().
		With("items").
		WhereEq("id", id).
		LockForUpdate().
		First(ctx)
}

// Create inserts the order and its items in one transaction, with three
// queries however many items there are: the order, every item in one
// multi-row INSERT, and one SELECT to read the items back with their ids.
func (*OrderRepository) Create(ctx context.Context, order *models.Order, items []models.OrderItem) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, order); err != nil {
			return err
		}
		for i := range items {
			items[i].OrderID = order.ID
		}
		if err := model.InsertMany(ctx, items); err != nil {
			return err
		}

		saved, err := model.Query[models.OrderItem]().
			WhereEq("order_id", order.ID).
			OrderBy("id").
			Get(ctx)
		order.Items = saved

		return err
	})
}

func (*OrderRepository) Update(ctx context.Context, order *models.Order, values db.Values) error {
	return model.Update(ctx, order, values)
}
