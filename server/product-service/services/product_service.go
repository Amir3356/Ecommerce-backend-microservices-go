package services

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"product-service/models"
	"product-service/repository"
)

// ProductService holds the business rules for products.
type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) List(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.Product], error) {
	return s.repo.Paginate(ctx, page)
}

// After returns up to limit products with ids above afterID, in id order.
func (s *ProductService) After(ctx context.Context, afterID int64, limit int) ([]models.Product, error) {
	return s.repo.After(ctx, afterID, limit)
}

// FindMany returns the products with these ids, in one query.
func (s *ProductService) FindMany(ctx context.Context, ids []int64) ([]models.Product, error) {
	return s.repo.FindMany(ctx, ids)
}

func (s *ProductService) Find(ctx context.Context, id int64) (models.Product, error) {
	return s.repo.Find(ctx, id)
}

func (s *ProductService) Create(ctx context.Context, m *models.Product) error {
	return s.repo.Create(ctx, m)
}

func (s *ProductService) Update(ctx context.Context, m *models.Product, values db.Values) error {
	return s.repo.Update(ctx, m, values)
}

func (s *ProductService) Delete(ctx context.Context, m *models.Product) error {
	return s.repo.Delete(ctx, m)
}
