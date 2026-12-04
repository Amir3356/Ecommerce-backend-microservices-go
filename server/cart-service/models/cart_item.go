package models

import "time"

// CartItem is one product in a user's cart. Prices aren't stored: the cart
// is priced from product-service each time it's shown, so it always shows
// today's price.
type CartItem struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"-"`
	ProductID int64     `json:"product_id"`
	Quantity  int64     `json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
