package services

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/httpclient"

	"search-service/models"
)

// ErrUpstream means product-service failed or answered unexpectedly.
var ErrUpstream = errors.New("product-service is unavailable")

// CatalogClient reads the whole catalogue from product-service, for
// search:reindex.
type CatalogClient struct {
	http *httpclient.Client
}

// After returns up to limit products with ids above afterID, in id order,
// and the id to continue after, or 0 when there are no more. Paging by id
// (keyset) never skips or repeats a product when others are added or
// deleted meanwhile, and never makes product-service count or skip rows.
func (c *CatalogClient) After(ctx context.Context, afterID int64, limit int) ([]models.Product, int64, error) {
	res, err := c.http.Get(ctx, fmt.Sprintf("/api/v1/products?after_id=%d&per_page=%d", afterID, limit))
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	if !res.Successful() {
		return nil, 0, fmt.Errorf("%w: it answered %d", ErrUpstream, res.Status)
	}
	body, err := res.JSON[struct {
		Data        []models.Product `json:"data"`
		NextAfterID *int64           `json:"next_after_id"`
	}]()
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrUpstream, err)
	}

	next := int64(0)
	if body.NextAfterID != nil {
		next = *body.NextAfterID
	}

	return body.Data, next, nil
}
