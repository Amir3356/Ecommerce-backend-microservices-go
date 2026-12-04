package services

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"inventory-service/models"
	"inventory-service/repository"
)

// InventoryItemService holds the business rules for inventory_items.
type InventoryItemService struct {
	repo *repository.InventoryItemRepository
}

func NewInventoryItemService(repo *repository.InventoryItemRepository) *InventoryItemService {
	return &InventoryItemService{repo: repo}
}

func (s *InventoryItemService) List(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.InventoryItem], error) {
	return s.repo.Paginate(ctx, page)
}

func (s *InventoryItemService) Find(ctx context.Context, id int64) (models.InventoryItem, error) {
	return s.repo.Find(ctx, id)
}

func (s *InventoryItemService) Create(ctx context.Context, m *models.InventoryItem) error {
	return s.repo.Create(ctx, m)
}

func (s *InventoryItemService) Update(ctx context.Context, m *models.InventoryItem, values db.Values) error {
	return s.repo.Update(ctx, m, values)
}

func (s *InventoryItemService) Delete(ctx context.Context, m *models.InventoryItem) error {
	return s.repo.Delete(ctx, m)
}
