package models

import (
	"time"

	"go.laravel.com/numeric"
)

// Product is search-service's copy of a product-service product, kept in
// step by product-service (see routes/api.go) and by search:reindex. Its
// id is product-service's id.
//
// The search tags tell Laravel's search package how to search it: name
// and description match by words through Postgres full-text search (with
// stemming, so "running" finds "run"), and the others can filter or sort.
type Product struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name" search:"fulltext"`
	SKU         string          `json:"sku" search:"filterable"`
	Description *string         `json:"description" search:"fulltext"`
	Price       numeric.Decimal `json:"price" search:"filterable,sortable"`
	CategoryID  *int64          `json:"category_id" search:"filterable"`
	CreatedAt   time.Time       `json:"created_at" search:"sortable"`
	UpdatedAt   time.Time       `json:"updated_at"`
	// SyncedAt is when search-service last wrote the row. search:reindex
	// deletes the rows it didn't write, which product-service no longer has.
	SyncedAt time.Time `json:"-"`
}
