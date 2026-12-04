package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// dropAPITokenFromUsersTable removes the old random API token: logins now
// get a JWT access token and a refresh token (see refresh_tokens).
func dropAPITokenFromUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.DropColumn("api_token")
	})
}
