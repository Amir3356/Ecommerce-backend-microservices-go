package repository

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"user-service/models"
)

// ProfileRepository is the only code that talks to the profiles table.
type ProfileRepository struct{}

func NewProfileRepository() *ProfileRepository {
	return &ProfileRepository{}
}

func (*ProfileRepository) Paginate(ctx context.Context, page pagination.Page, ownerID int64) (*pagination.Paginator[models.Profile], error) {
	return model.Query[models.Profile]().
		WhereEq("user_id", ownerID).
		Latest("id").
		Paginate(ctx, page)
}

func (*ProfileRepository) Find(ctx context.Context, id int64, ownerID int64) (models.Profile, error) {
	return model.Query[models.Profile]().
		WhereEq("id", id).
		WhereEq("user_id", ownerID).
		First(ctx)
}

func (*ProfileRepository) Create(ctx context.Context, m *models.Profile) error {
	return model.Create(ctx, m)
}

func (*ProfileRepository) Update(ctx context.Context, m *models.Profile, values db.Values) error {
	return model.Update(ctx, m, values)
}

func (*ProfileRepository) Delete(ctx context.Context, m *models.Profile) error {
	return model.Delete(ctx, m)
}
