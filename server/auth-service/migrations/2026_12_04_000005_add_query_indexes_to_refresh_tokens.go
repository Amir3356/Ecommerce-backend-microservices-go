package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addQueryIndexesToRefreshTokens indexes refresh_tokens by user.
// Postgres doesn't index the user_id foreign key by itself, so "log out
// everywhere" (WHERE user_id = ?), the clean-up of a user's expired tokens
// at each login (WHERE user_id = ? AND expires_at <= ?) and deleting a user
// all read the whole table. (user_id, expires_at) serves all three. The
// index on expires_at alone goes: no query filters on it without user_id.
func addQueryIndexesToRefreshTokens(ctx context.Context) error {
	return schema.Alter(ctx, "refresh_tokens", func(table *schema.Blueprint) {
		table.DropIndex("refresh_tokens_expires_at_index")
		table.Index("user_id", "expires_at")
	})
}
