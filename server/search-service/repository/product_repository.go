package repository

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"

	"search-service/models"
)

// ProductRepository writes the products table. Searches read it through
// Laravel's search package (see services/search_service.go).
type ProductRepository struct{}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{}
}

// Upsert inserts or updates many products with one statement. A row is
// only overwritten by a version at least as new as its own (by
// updated_at), so an older update that arrives late can't undo a newer one.
func (*ProductRepository) Upsert(ctx context.Context, products []models.Product, now time.Time) error {
	if len(products) == 0 {
		return nil
	}

	rows := make([]string, len(products))
	args := make([]any, 0, len(products)*9)
	for i, p := range products {
		rows[i] = "(?, ?, ?, ?, ?, ?, ?, ?, ?)"
		args = append(args, p.ID, p.Name, p.SKU, p.Description, p.Price, p.CategoryID, p.CreatedAt, p.UpdatedAt, now)
	}

	_, err := db.Exec(ctx, `insert into products
		(id, name, sku, description, price, category_id, created_at, updated_at, synced_at)
		values `+strings.Join(rows, ", ")+`
		on conflict (id) do update set
			name = excluded.name, sku = excluded.sku, description = excluded.description,
			price = excluded.price, category_id = excluded.category_id,
			created_at = excluded.created_at, updated_at = excluded.updated_at,
			synced_at = excluded.synced_at
		where products.updated_at <= excluded.updated_at`, args...)

	return err
}

// Delete removes a product product-service deleted.
func (*ProductRepository) Delete(ctx context.Context, id int64) error {
	_, err := db.Exec(ctx, "delete from products where id = ?", id)

	return err
}

// DeleteSyncedBefore removes rows a reindex that started at t didn't
// write, because product-service no longer has them. It returns how many.
func (*ProductRepository) DeleteSyncedBefore(ctx context.Context, t time.Time) (int64, error) {
	res, err := db.Exec(ctx, "delete from products where synced_at < ?", t)
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}
