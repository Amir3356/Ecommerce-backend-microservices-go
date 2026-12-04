package repository

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"category-service/models"
)

// CategoryRepository is the only code that talks to the categories table.
type CategoryRepository struct{}

func NewCategoryRepository() *CategoryRepository {
	return &CategoryRepository{}
}

func (*CategoryRepository) Paginate(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.Category], error) {
	return model.Query[models.Category]().
		Latest("id").
		Paginate(ctx, page)
}

func (*CategoryRepository) Find(ctx context.Context, id int64) (models.Category, error) {
	return model.Query[models.Category]().
		WhereEq("id", id).
		First(ctx)
}

func (*CategoryRepository) Create(ctx context.Context, m *models.Category) error {
	return model.Create(ctx, m)
}

func (*CategoryRepository) Update(ctx context.Context, m *models.Category, values db.Values) error {
	return model.Update(ctx, m, values)
}

func (*CategoryRepository) Delete(ctx context.Context, m *models.Category) error {
	return model.Delete(ctx, m)
}
