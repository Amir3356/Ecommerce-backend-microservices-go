package migrations

import "go.laravel.com/db"

// All are the service's migrations, which migrate runs in name order.
var All = []db.Migration{
	{Name: "2026_12_04_000001_create_notifications_table", Run: createNotificationsTable},
	{Name: "2026_12_04_000002_add_query_indexes_to_notifications", Run: addQueryIndexesToNotifications},
}
