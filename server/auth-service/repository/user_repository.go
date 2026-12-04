package repository

import (
	"context"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"auth-service/models"
)

// UserRepository is the only code that talks to the users table.
type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (*UserRepository) FindByEmail(ctx context.Context, email string) (models.User, error) {
	return model.Query[models.User]().WhereEq("email", email).First(ctx)
}

func (*UserRepository) FindByID(ctx context.Context, id int64) (models.User, error) {
	return model.Query[models.User]().WhereEq("id", id).First(ctx)
}

func (*UserRepository) Create(ctx context.Context, u *models.User) error {
	return model.Create(ctx, u)
}

// FindByProvider finds the user linked to an account at a login provider.
func (*UserRepository) FindByProvider(ctx context.Context, provider social.Provider, providerID string) (models.User, error) {
	return model.Query[models.User]().
		WhereEq("provider", provider).
		WhereEq("provider_id", providerID).
		First(ctx)
}

func (*UserRepository) Update(ctx context.Context, u *models.User, values db.Values) error {
	return model.Update(ctx, u, values)
}
