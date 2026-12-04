package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createCartItemsTable stores carts as their items: a cart is every row
// with the user's user_id, so there is no separate carts table to join.
//
// The unique (user_id, product_id) index does three jobs: it reads a
// user's cart (WHERE user_id = ?, its first column), finds one product in
// it, and lets "add to cart" be a single INSERT ... ON CONFLICT that adds to
// the quantity when the product is already there.
func createCartItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "cart_items", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id")
		table.BigInteger("product_id")
		table.Integer("quantity")
		table.Timestamps()

		table.Unique("user_id", "product_id")
	})
}
