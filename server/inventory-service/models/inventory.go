package models

import "time"

// InventoryItem is a row in the inventory_items table.
type InventoryItem struct {
	ID        int64     `json:"id"`
	ProductID int64     `json:"product_id"`
	Quantity  int64     `json:"quantity" db:",default"`
	Reserved  int64     `json:"reserved" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
