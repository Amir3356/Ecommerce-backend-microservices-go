package repository

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"cart-service/models"
)

// CartRepository is the only code that talks to the cart_items table.
// Every query is by user_id, which the unique (user_id, product_id) index
// serves.
type CartRepository struct{}

func NewCartRepository() *CartRepository {
	return &CartRepository{}
}

// Items returns the user's cart, oldest item first.
func (*CartRepository) Items(ctx context.Context, userID int64) ([]models.CartItem, error) {
	return model.Query[models.CartItem]().
		WhereEq("user_id", userID).
		OrderBy("id").
		Get(ctx)
}

// ItemsForUpdate returns the user's cart and locks its rows until the
// transaction in ctx ends, so the same cart can't be checked out twice.
func (*CartRepository) ItemsForUpdate(ctx context.Context, userID int64) ([]models.CartItem, error) {
	return model.Query[models.CartItem]().
		WhereEq("user_id", userID).
		OrderBy("id").
		LockForUpdate().
		Get(ctx)
}

// Has reports whether the product is already in the user's cart.
func (*CartRepository) Has(ctx context.Context, userID, productID int64) (bool, error) {
	return model.Query[models.CartItem]().
		WhereEq("user_id", userID).
		WhereEq("product_id", productID).
		Exists(ctx)
}

// Count returns how many different products are in the user's cart.
func (*CartRepository) Count(ctx context.Context, userID int64) (int, error) {
	return model.Query[models.CartItem]().WhereEq("user_id", userID).Count(ctx)
}

// Add puts quantity units of the product in the cart with one statement:
// a new row, or more units on the row already there, capped at max.
func (*CartRepository) Add(ctx context.Context, userID, productID, quantity, max int64, now time.Time) error {
	_, err := db.Exec(ctx, `insert into cart_items (user_id, product_id, quantity, created_at, updated_at)
		values (?, ?, ?, ?, ?)
		on conflict (user_id, product_id) do update
		set quantity = least(cart_items.quantity + excluded.quantity, ?), updated_at = excluded.updated_at`,
		userID, productID, min(quantity, max), now, now, max)

	return err
}

// SetQuantity changes how many units of the product are in the cart. It
// reports false when the product isn't in the cart.
func (*CartRepository) SetQuantity(ctx context.Context, userID, productID, quantity int64, now time.Time) (bool, error) {
	res, err := db.Exec(ctx, `update cart_items set quantity = ?, updated_at = ?
		where user_id = ? and product_id = ?`, quantity, now, userID, productID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()

	return n > 0, err
}

// Remove takes the product out of the cart. It reports false when the
// product wasn't in the cart.
func (*CartRepository) Remove(ctx context.Context, userID, productID int64) (bool, error) {
	n, err := model.Query[models.CartItem]().
		WhereEq("user_id", userID).
		WhereEq("product_id", productID).
		Delete(ctx)

	return n > 0, err
}

// Clear empties the user's cart.
func (*CartRepository) Clear(ctx context.Context, userID int64) error {
	_, err := model.Query[models.CartItem]().WhereEq("user_id", userID).Delete(ctx)

	return err
}
