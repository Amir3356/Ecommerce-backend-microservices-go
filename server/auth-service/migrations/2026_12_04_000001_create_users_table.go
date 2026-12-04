package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.String("password")
		// SHA-256 of the current API token; the token itself is never stored.
		table.String("api_token").Nullable().Unique()
		table.Timestamps()
	})
}
