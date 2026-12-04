package models

import (
	"time"

	"go.laravel.com/numeric"
)

// Product is a row in the products table.
type Product struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	SKU         string          `json:"sku"`
	Description *string         `json:"description"`
	Price       numeric.Decimal `json:"price"`
	CategoryID  *int64          `json:"category_id"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}
