package repository

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"notification-service/models"
)

// NotificationRepository is the only code that talks to the notifications table.
type NotificationRepository struct{}

func NewNotificationRepository() *NotificationRepository {
	return &NotificationRepository{}
}

// Paginate lists one user's notifications, newest first. With unreadOnly,
// it skips the ones they have read.
func (*NotificationRepository) Paginate(ctx context.Context, page pagination.Page, ownerID int64, unreadOnly bool) (*pagination.Paginator[models.Notification], error) {
	return model.Query[models.Notification]().
		WhereEq("user_id", ownerID).
		When(unreadOnly, func(q *model.Builder[models.Notification]) *model.Builder[models.Notification] {
			return q.WhereNull("read_at")
		}).
		Latest("id").
		Paginate(ctx, page)
}

func (*NotificationRepository) Find(ctx context.Context, id int64, ownerID int64) (models.Notification, error) {
	return model.Query[models.Notification]().
		WhereEq("id", id).
		WhereEq("user_id", ownerID).
		First(ctx)
}

func (*NotificationRepository) Create(ctx context.Context, n *models.Notification) error {
	return model.Create(ctx, n)
}

func (*NotificationRepository) Update(ctx context.Context, n *models.Notification, values db.Values) error {
	return model.Update(ctx, n, values)
}
