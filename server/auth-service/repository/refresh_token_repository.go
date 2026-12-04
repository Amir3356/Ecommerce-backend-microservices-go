package repository

import (
	"context"
	"time"

	"go.laravel.com/model"

	"auth-service/models"
)

// RefreshTokenRepository is the only code that talks to the
// refresh_tokens table.
type RefreshTokenRepository struct{}

func NewRefreshTokenRepository() *RefreshTokenRepository {
	return &RefreshTokenRepository{}
}

func (*RefreshTokenRepository) Create(ctx context.Context, t *models.RefreshToken) error {
	return model.Create(ctx, t)
}

// FindUnexpiredForUpdate finds a token that hasn't expired and locks its
// row until the transaction ends, so two refreshes with the same token
// can't both succeed.
func (*RefreshTokenRepository) FindUnexpiredForUpdate(ctx context.Context, hash string, now time.Time) (models.RefreshToken, error) {
	return model.Query[models.RefreshToken]().
		WhereEq("token_hash", hash).
		WhereGt("expires_at", now).
		LockForUpdate().
		First(ctx)
}

func (*RefreshTokenRepository) Delete(ctx context.Context, t *models.RefreshToken) error {
	return model.Delete(ctx, t)
}

func (*RefreshTokenRepository) DeleteByHash(ctx context.Context, hash string) error {
	_, err := model.Query[models.RefreshToken]().WhereEq("token_hash", hash).Delete(ctx)

	return err
}

// DeleteForUser logs the user out everywhere.
func (*RefreshTokenRepository) DeleteForUser(ctx context.Context, userID int64) error {
	_, err := model.Query[models.RefreshToken]().WhereEq("user_id", userID).Delete(ctx)

	return err
}

// DeleteExpiredForUser clears out the user's tokens that no longer work.
func (*RefreshTokenRepository) DeleteExpiredForUser(ctx context.Context, userID int64, now time.Time) error {
	_, err := model.Query[models.RefreshToken]().
		WhereEq("user_id", userID).
		WhereLe("expires_at", now).
		Delete(ctx)

	return err
}
