package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Index()
		table.String("type")
		table.String("channel")
		table.String("recipient")
		table.String("subject")
		table.Text("message")
		table.String("status").Default("pending")
		table.Timestamp("read_at").Nullable()
		table.Timestamps()
	})
}
