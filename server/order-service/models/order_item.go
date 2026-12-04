package models

import (
	"time"

	"go.laravel.com/numeric"
)

// OrderItem is one product line of an order. UnitPrice is copied from
// product-service when the order is placed, so later price changes don't
// alter existing orders.
type OrderItem struct {
	ID        int64           `json:"id"`
	OrderID   int64           `json:"order_id"`
	ProductID int64           `json:"product_id"`
	Quantity  int64           `json:"quantity"`
	UnitPrice numeric.Decimal `json:"unit_price"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}
