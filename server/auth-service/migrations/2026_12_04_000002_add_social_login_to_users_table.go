package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addSocialLoginToUsersTable lets users sign in with Google: accounts
// created that way have no password, and remember which Google account
// they belong to.
func addSocialLoginToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("password").Nullable().Change()
		table.Timestamp("email_verified_at").Nullable()
		table.String("provider").Nullable()
		table.String("provider_id").Nullable()

		table.Unique("provider", "provider_id")
	})
}
