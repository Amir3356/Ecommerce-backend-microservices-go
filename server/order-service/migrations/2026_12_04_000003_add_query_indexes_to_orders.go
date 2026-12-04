package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addQueryIndexesToOrders adds the indexes the order queries need.
//
//   - order_items.order_id: Postgres doesn't index a foreign key by itself.
//     Without this index, loading an order's items (WHERE order_id IN ...)
//     and deleting an order both read the whole order_items table.
//   - orders (user_id, id) replaces the index on user_id alone. A user's
//     order list is WHERE user_id = ? ORDER BY id DESC LIMIT 15: with both
//     columns in the index, Postgres reads the 15 newest rows straight from
//     the index instead of finding all of the user's orders and sorting them.
func addQueryIndexesToOrders(ctx context.Context) error {
	if err := schema.Alter(ctx, "order_items", func(table *schema.Blueprint) {
		table.Index("order_id")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.DropIndex("orders_user_id_index")
		table.Index("user_id", "id")
	})
}
