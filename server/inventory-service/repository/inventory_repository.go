package repository

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"inventory-service/models"
)

// InventoryItemRepository is the only code that talks to the inventory_items table.
type InventoryItemRepository struct{}

func NewInventoryItemRepository() *InventoryItemRepository {
	return &InventoryItemRepository{}
}

func (*InventoryItemRepository) Paginate(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.InventoryItem], error) {
	return model.Query[models.InventoryItem]().
		Latest("id").
		Paginate(ctx, page)
}

func (*InventoryItemRepository) Find(ctx context.Context, id int64) (models.InventoryItem, error) {
	return model.Query[models.InventoryItem]().
		WhereEq("id", id).
		First(ctx)
}

func (*InventoryItemRepository) Create(ctx context.Context, m *models.InventoryItem) error {
	return model.Create(ctx, m)
}

func (*InventoryItemRepository) Update(ctx context.Context, m *models.InventoryItem, values db.Values) error {
	return model.Update(ctx, m, values)
}

func (*InventoryItemRepository) Delete(ctx context.Context, m *models.InventoryItem) error {
	return model.Delete(ctx, m)
}

// FindByProductsForUpdate loads the stock rows of several products with
// one query and locks them until the transaction in ctx ends. It locks
// them in product_id order, so two orders that share products always
// wait for each other instead of deadlocking.
func (*InventoryItemRepository) FindByProductsForUpdate(ctx context.Context, productIDs []int64) ([]models.InventoryItem, error) {
	return model.Query[models.InventoryItem]().
		WhereIn("product_id", productIDs).
		OrderBy("product_id").
		LockForUpdate().
		Get(ctx)
}

// SaveStock writes the quantity and reserved columns of every item with
// one UPDATE ... FROM (VALUES ...) statement, however many items there are.
func (*InventoryItemRepository) SaveStock(ctx context.Context, items []models.InventoryItem, now time.Time) error {
	if len(items) == 0 {
		return nil
	}

	rows := make([]string, len(items))
	args := []any{now}
	for i, item := range items {
		rows[i] = "(cast(? as bigint), cast(? as integer), cast(? as integer))"
		args = append(args, item.ID, item.Quantity, item.Reserved)
	}

	_, err := db.Exec(ctx, `update inventory_items as i
		set quantity = v.quantity, reserved = v.reserved, updated_at = ?
		from (values `+strings.Join(rows, ", ")+`) as v (id, quantity, reserved)
		where i.id = v.id`, args...)

	return err
}
