package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProfilesTable(ctx context.Context) error {
	return schema.Create(ctx, "profiles", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Unique()
		table.String("name")
		table.String("phone").Nullable()
		table.Text("address").Nullable()
		table.Timestamps()
	})
}
