package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInventoryItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "inventory_items", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("product_id").Unique()
		table.Integer("quantity").Default(0)
		table.Integer("reserved").Default(0)
		table.Timestamps()
	})
}
