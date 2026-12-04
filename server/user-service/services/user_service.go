package services

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"user-service/models"
	"user-service/repository"
)

// ProfileService holds the business rules for profiles.
// Every lookup is scoped to the user_id that owns the row, so callers
// only ever see their own profiles.
type ProfileService struct {
	repo *repository.ProfileRepository
}

func NewProfileService(repo *repository.ProfileRepository) *ProfileService {
	return &ProfileService{repo: repo}
}

func (s *ProfileService) List(ctx context.Context, page pagination.Page, ownerID int64) (*pagination.Paginator[models.Profile], error) {
	return s.repo.Paginate(ctx, page, ownerID)
}

func (s *ProfileService) Find(ctx context.Context, id int64, ownerID int64) (models.Profile, error) {
	return s.repo.Find(ctx, id, ownerID)
}

func (s *ProfileService) Create(ctx context.Context, m *models.Profile) error {
	return s.repo.Create(ctx, m)
}

func (s *ProfileService) Update(ctx context.Context, m *models.Profile, values db.Values) error {
	return s.repo.Update(ctx, m, values)
}

func (s *ProfileService) Delete(ctx context.Context, m *models.Profile) error {
	return s.repo.Delete(ctx, m)
}
