package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrderItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "order_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.BigInteger("product_id").Index()
		table.Integer("quantity")
		table.Decimal("unit_price", 12, 2)
		table.Timestamps()
	})
}
