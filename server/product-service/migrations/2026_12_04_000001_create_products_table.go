package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("sku").Unique()
		table.Text("description").Nullable()
		table.Decimal("price", 12, 2)
		table.BigInteger("category_id").Nullable().Index()
		table.Timestamps()
	})
}
