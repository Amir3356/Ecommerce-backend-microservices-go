package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addIdempotencyKeyToPayments(ctx context.Context) error {
	return schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.String("idempotency_key").Nullable()
		table.Unique("user_id", "idempotency_key")
	})
}
