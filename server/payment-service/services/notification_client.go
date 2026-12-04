package services

import (
	"context"
	"fmt"

	"go.laravel.com/httpclient"
)

// Notification is what notification-service needs to tell a user something.
type Notification struct {
	UserID  int64  `json:"user_id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

// NotificationClient sends notifications through notification-service.
// With no NOTIFICATION_SERVICE_URL configured, it sends nothing.
type NotificationClient struct {
	http *httpclient.Client
}

func newNotificationClient(baseURL, internalKey string) *NotificationClient {
	if baseURL == "" {
		return &NotificationClient{}
	}

	return &NotificationClient{http: httpclient.
		BaseURL(baseURL).
		Header("X-Internal-Key", internalKey).
		AcceptJSON()}
}

// Send asks notification-service to record and email n. Call it from
// r.Background so a slow or failed notification never holds up a request.
func (c *NotificationClient) Send(ctx context.Context, n Notification) error {
	if c.http == nil {
		return nil
	}

	res, err := c.http.JSON(n).Post(ctx, "/api/v1/internal/notifications")
	if err != nil {
		return fmt.Errorf("notification-service: %w", err)
	}
	if !res.Successful() {
		return fmt.Errorf("notification-service answered %d: %s", res.Status, res.Text())
	}

	return nil
}
