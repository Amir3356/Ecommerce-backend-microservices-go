package models

import (
	"time"

	"go.laravel.com/numeric"
)

// Payment statuses.
const (
	StatusPending = "pending"
	StatusPaid    = "paid"
	StatusFailed  = "failed"
)

// Payment is one attempt to charge an order. Amount and currency are
// copied from the order, never taken from the client.
type Payment struct {
	ID        int64           `json:"id"`
	UserID    int64           `json:"user_id"`
	OrderID   int64           `json:"order_id"`
	Amount    numeric.Decimal `json:"amount"`
	Currency  string          `json:"currency"`
	Method    string          `json:"method"`
	Status         string          `json:"status" db:",default"`
	Reference      *string         `json:"reference"`
	IdempotencyKey *string         `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}
