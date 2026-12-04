package migrations

import "go.laravel.com/db"

// All are the service's migrations, which migrate runs in name order.
var All = []db.Migration{
	{Name: "2026_12_04_000001_create_payments_table", Run: createPaymentsTable},
	{Name: "2026_12_04_000002_add_idempotency_key_to_payments", Run: addIdempotencyKeyToPayments},
	{Name: "2026_12_04_000003_add_query_indexes_to_payments", Run: addQueryIndexesToPayments},
}
