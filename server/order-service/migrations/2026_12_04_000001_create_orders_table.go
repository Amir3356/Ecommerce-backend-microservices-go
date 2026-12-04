package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Index()
		table.Decimal("total", 12, 2)
		table.Text("shipping_address")
		table.String("status").Default("pending")
		table.Timestamps()
	})
}
