package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createProductsTable makes the searchable copy of the catalogue. Each
// index serves part of GET /search:
//
//   - FullText(name, description): a GIN index on the same expression the
//     search runs, to_tsvector('english', coalesce(name, ”)) ||
//     to_tsvector('english', coalesce(description, ”)), so ?q= finds
//     matching words without reading every row.
//   - (category_id, price): ?category_id= alone, or with a price range,
//     or sorted by price.
//   - price, created_at: sorting or filtering the whole catalogue by price,
//     and listing the newest products first.
func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		// product-service's id, not one made here.
		table.BigInteger("id").Primary()
		table.String("name")
		table.String("sku")
		table.Text("description").Nullable()
		table.Decimal("price", 12, 2)
		table.BigInteger("category_id").Nullable()
		table.Timestamps()
		table.Timestamp("synced_at")

		table.FullText("name", "description")
		table.Index("category_id", "price")
		table.Index("price")
		table.Index("created_at")
	})
}
