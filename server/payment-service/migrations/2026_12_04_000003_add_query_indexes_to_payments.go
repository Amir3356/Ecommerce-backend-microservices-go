package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addQueryIndexesToPayments matches the indexes to the payment queries.
//
//   - (user_id, id) replaces the index on user_id alone. A user's payment
//     list is WHERE user_id = ? ORDER BY id DESC LIMIT 15, which this index
//     answers in order without sorting.
//   - (order_id, status) replaces the index on order_id alone. Before
//     charging, the service checks WHERE order_id = ? AND status = 'paid';
//     both columns are in the index, so no table rows are read for it.
func addQueryIndexesToPayments(ctx context.Context) error {
	return schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.DropIndex("payments_user_id_index")
		table.DropIndex("payments_order_id_index")
		table.Index("user_id", "id")
		table.Index("order_id", "status")
	})
}
