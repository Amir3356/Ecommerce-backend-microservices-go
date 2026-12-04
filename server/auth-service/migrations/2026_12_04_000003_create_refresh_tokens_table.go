package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createRefreshTokensTable stores the long-lived refresh tokens that go
// with the short-lived JWT access tokens.
func createRefreshTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "refresh_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// SHA-256 of the token; the token itself is never stored.
		table.String("token_hash").Unique()
		table.Timestamp("expires_at").Index()
		table.Timestamps()
	})
}
