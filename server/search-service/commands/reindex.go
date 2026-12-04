// Package commands holds search-service's own console commands.
package commands

import (
	"context"

	"go.laravel.com/console"

	"search-service/services"
)

// Reindex rebuilds the search index from product-service. Run it once when
// search-service is first deployed, and whenever the index may have missed
// changes (for example after search-service was down):
//
//	docker compose run --rm search-service search:reindex
type Reindex struct{}

func (Reindex) Name() string { return "search:reindex" }

func (Reindex) Description() string {
	return "Copy every product from product-service into the search index"
}

func (Reindex) Run(ctx context.Context, c *console.Console) error {
	copied, removed, err := services.From(ctx).Search.Reindex(ctx)
	if err != nil {
		return err
	}
	c.Infof("Indexed %d products and removed %d that product-service no longer has.", copied, removed)

	return nil
}
