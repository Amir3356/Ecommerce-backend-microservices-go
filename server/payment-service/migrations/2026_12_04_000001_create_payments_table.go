package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Index()
		table.BigInteger("order_id").Index()
		table.Decimal("amount", 12, 2)
		table.String("currency")
		table.String("method")
		table.String("status").Default("pending")
		// The payment provider's ID for the charge.
		table.String("reference").Nullable()
		table.Timestamps()
	})
}
