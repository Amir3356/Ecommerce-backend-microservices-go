package models

import (
	"time"

	"go.laravel.com/numeric"
)

// Order statuses.
const (
	StatusPending   = "pending"
	StatusPaid      = "paid"
	StatusShipped   = "shipped"
	StatusDelivered = "delivered"
	StatusCancelled = "cancelled"
)

// Order is a row in the orders table.
type Order struct {
	ID              int64           `json:"id"`
	UserID          int64           `json:"user_id"`
	Total           numeric.Decimal `json:"total"`
	ShippingAddress string          `json:"shipping_address"`
	Status          string          `json:"status" db:",default"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	Items []OrderItem `json:"items,omitzero" model:"has_many"`
}
