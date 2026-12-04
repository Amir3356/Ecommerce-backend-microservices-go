package services

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/numeric"
)

// ErrUpstream means another service failed or answered unexpectedly.
var ErrUpstream = errors.New("a dependent service is unavailable")

// ErrOrderNotFound means the order doesn't exist or isn't the caller's.
var ErrOrderNotFound = errors.New("order not found")

// Order is the part of order-service's answer that payments need.
type Order struct {
	ID     int64           `json:"id"`
	UserID int64           `json:"user_id"`
	Total  numeric.Decimal `json:"total"`
	Status string          `json:"status"`
}

// OrdersClient talks to order-service.
type OrdersClient struct {
	http        *httpclient.Client
	internalKey string
}

// Get loads the order as the customer, with their own token, so
// order-service only returns it when it is theirs.
func (c *OrdersClient) Get(ctx context.Context, token string, id int64) (Order, error) {
	res, err := c.http.Token(token).Get(ctx, fmt.Sprintf("/api/v1/orders/%d", id))
	if err != nil {
		return Order{}, fmt.Errorf("%w: order-service: %v", ErrUpstream, err)
	}
	if res.Status == http.StatusNotFound {
		return Order{}, ErrOrderNotFound
	}
	if !res.Successful() {
		return Order{}, fmt.Errorf("%w: order-service answered %d", ErrUpstream, res.Status)
	}

	return res.JSON[Order]()
}

// MarkPaid tells order-service the order has been charged. It retries,
// because the money is already taken and order-service treats a repeated
// call for a paid order as a no-op.
func (c *OrdersClient) MarkPaid(ctx context.Context, id int64) error {
	res, err := c.http.
		Header("X-Internal-Key", c.internalKey).
		Retry(3, 200*time.Millisecond, 1*time.Second).
		Post(ctx, fmt.Sprintf("/api/v1/internal/orders/%d/paid", id))
	if err != nil {
		return fmt.Errorf("%w: order-service: %v", ErrUpstream, err)
	}
	if !res.Successful() {
		return fmt.Errorf("%w: order-service answered %d to mark-paid", ErrUpstream, res.Status)
	}

	return nil
}
