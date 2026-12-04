package repository

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"product-service/models"
)

// ProductRepository is the only code that talks to the products table.
type ProductRepository struct{}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{}
}

func (*ProductRepository) Paginate(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.Product], error) {
	return model.Query[models.Product]().
		Latest("id").
		Paginate(ctx, page)
}

func (*ProductRepository) Find(ctx context.Context, id int64) (models.Product, error) {
	return model.Query[models.Product]().
		WhereEq("id", id).
		First(ctx)
}

// FindMany returns the products with these ids in one query
// (WHERE id IN (...)), so callers never look products up one by one.
func (*ProductRepository) FindMany(ctx context.Context, ids []int64) ([]models.Product, error) {
	return model.Query[models.Product]().
		WhereIn("id", ids).
		Get(ctx)
}

// After returns up to limit products with ids above afterID, in id order.
// Paging by id (keyset) reads only the rows it returns, straight from the
// primary key, with no OFFSET to skip and no COUNT(*).
func (*ProductRepository) After(ctx context.Context, afterID int64, limit int) ([]models.Product, error) {
	return model.Query[models.Product]().
		WhereGt("id", afterID).
		OrderBy("id").
		Limit(limit).
		Get(ctx)
}

func (*ProductRepository) Create(ctx context.Context, m *models.Product) error {
	return model.Create(ctx, m)
}

func (*ProductRepository) Update(ctx context.Context, m *models.Product, values db.Values) error {
	return model.Update(ctx, m, values)
}

func (*ProductRepository) Delete(ctx context.Context, m *models.Product) error {
	return model.Delete(ctx, m)
}
