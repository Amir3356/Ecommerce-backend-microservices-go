package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addQueryIndexesToNotifications matches the indexes to the notification
// list, WHERE user_id = ? [AND read_at IS NULL] ORDER BY id DESC LIMIT 15.
//
//   - (user_id, id) replaces the index on user_id alone, so a user's
//     newest notifications come straight from the index, already sorted.
//   - A partial index on (user_id, id) WHERE read_at IS NULL holds only
//     unread notifications. ?unread=true reads it directly instead of
//     stepping over every notification the user has already read. It stays
//     small, because rows leave it once they're read.
func addQueryIndexesToNotifications(ctx context.Context) error {
	if err := schema.Alter(ctx, "notifications", func(table *schema.Blueprint) {
		table.DropIndex("notifications_user_id_index")
		table.Index("user_id", "id")
	}); err != nil {
		return err
	}

	// Blueprint can't express a WHERE clause on an index, so this one is SQL.
	_, err := db.Exec(ctx, `create index notifications_unread_user_id_id_index
		on notifications (user_id, id) where read_at is null`)

	return err
}
