package controller

import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"notification-service/middleware"
	"notification-service/models"
	"notification-service/services"
	"notification-service/utils"
)

// SendNotification is the body other services POST to /internal/notifications.
type SendNotification struct {
	UserID  int64  `json:"user_id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

func (f *SendNotification) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required, rule.Min(1)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Name, rule.Max(255)),
		rule.Field(&f.Type, rule.Required, rule.In(
			models.TypeWelcome, models.TypeOrderPlaced, models.TypeOrderCancelled, models.TypePaymentReceived)),
		rule.Field(&f.Subject, rule.Required, rule.Max(255)),
		rule.Field(&f.Message, rule.Required, rule.Max(5000)),
	)
}

// ListFilters is the query string of GET /notifications (?unread=true).
type ListFilters struct {
	Unread bool `json:"unread"`
}

// Send records and emails a notification: POST /internal/notifications.
func Send(r *web.Request) *web.Response {
	form, err := r.Validate[SendNotification]()
	if err != nil {
		return web.Fail(err)
	}

	n, err := services.From(r).Notifications.Notify(r, services.Message{
		UserID:  form.UserID,
		Email:   form.Email,
		Name:    form.Name,
		Type:    form.Type,
		Subject: form.Subject,
		Text:    form.Message,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(n)
}

// Index lists the caller's notifications, 15 per page (?page=2, ?unread=true).
func Index(r *web.Request) *web.Response {
	filters, err := r.Query[ListFilters]()
	if err != nil {
		return web.Fail(err)
	}

	user, _ := middleware.CurrentUser(r)
	list, err := services.From(r).Notifications.List(r, r.Page(15), user.ID, filters.Unread)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(list)
}

func Show(r *web.Request) *web.Response {
	n, res := find(r)
	if res != nil {
		return res
	}

	return web.JSON(n)
}

// MarkRead: POST /notifications/{id}/read.
func MarkRead(r *web.Request) *web.Response {
	n, res := find(r)
	if res != nil {
		return res
	}

	if err := services.From(r).Notifications.MarkRead(r, &n); err != nil {
		return web.Fail(err)
	}

	return web.JSON(n)
}

// find loads the caller's notification named by {id}, answering 404 when there is none.
func find(r *web.Request) (models.Notification, *web.Response) {
	id, ok := utils.RouteID(r)
	if !ok {
		return models.Notification{}, web.Abort(http.StatusNotFound)
	}

	user, _ := middleware.CurrentUser(r)
	n, err := services.From(r).Notifications.Find(r, id, user.ID)
	if err != nil {
		return models.Notification{}, web.Fail(err)
	}

	return n, nil
}
