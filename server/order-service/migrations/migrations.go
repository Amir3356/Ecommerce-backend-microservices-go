package migrations

import "go.laravel.com/db"

// All are the service's migrations, which migrate runs in name order.
var All = []db.Migration{
	{Name: "2026_12_04_000001_create_orders_table", Run: createOrdersTable},
	{Name: "2026_12_04_000002_create_order_items_table", Run: createOrderItemsTable},
	{Name: "2026_12_04_000003_add_query_indexes_to_orders", Run: addQueryIndexesToOrders},
}
