package services

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"category-service/models"
	"category-service/repository"
)

// CategoryService holds the business rules for categories.
type CategoryService struct {
	repo *repository.CategoryRepository
}

func NewCategoryService(repo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) List(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.Category], error) {
	return s.repo.Paginate(ctx, page)
}

func (s *CategoryService) Find(ctx context.Context, id int64) (models.Category, error) {
	return s.repo.Find(ctx, id)
}

func (s *CategoryService) Create(ctx context.Context, m *models.Category) error {
	return s.repo.Create(ctx, m)
}

func (s *CategoryService) Update(ctx context.Context, m *models.Category, values db.Values) error {
	return s.repo.Update(ctx, m, values)
}

func (s *CategoryService) Delete(ctx context.Context, m *models.Category) error {
	return s.repo.Delete(ctx, m)
}
