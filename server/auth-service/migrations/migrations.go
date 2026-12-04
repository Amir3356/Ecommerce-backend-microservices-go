package migrations

import "go.laravel.com/db"

// All are the service's migrations, which migrate runs in name order.
var All = []db.Migration{
	{Name: "2026_12_04_000001_create_users_table", Run: createUsersTable},
	{Name: "2026_12_04_000002_add_social_login_to_users_table", Run: addSocialLoginToUsersTable},
	{Name: "2026_12_04_000003_create_refresh_tokens_table", Run: createRefreshTokensTable},
	{Name: "2026_12_04_000004_drop_api_token_from_users_table", Run: dropAPITokenFromUsersTable},
	{Name: "2026_12_04_000005_add_query_indexes_to_refresh_tokens", Run: addQueryIndexesToRefreshTokens},
}
