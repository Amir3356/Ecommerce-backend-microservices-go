package services

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/httpclient"

	"product-service/models"
)

// SearchClient keeps search-service's copy of the catalogue in step. With
// SEARCH_SERVICE_URL empty, it does nothing.
type SearchClient struct {
	http *httpclient.Client
}

func newSearchClient(url, internalKey string, timeout time.Duration) *SearchClient {
	if url == "" {
		return &SearchClient{}
	}

	return &SearchClient{http: httpclient.
		BaseURL(url).
		Header("X-Internal-Key", internalKey).
		AcceptJSON().
		Timeout(timeout).
		// A short outage of search-service shouldn't lose the change.
		Retry(3, 200*time.Millisecond, time.Second)}
}

// Sync sends the product's current version.
func (c *SearchClient) Sync(ctx context.Context, p models.Product) error {
	if c.http == nil {
		return nil
	}
	_, err := c.http.JSON(p).Put(ctx, fmt.Sprintf("/api/v1/internal/search/products/%d", p.ID))

	return err
}

// Remove tells search-service the product was deleted.
func (c *SearchClient) Remove(ctx context.Context, id int64) error {
	if c.http == nil {
		return nil
	}
	_, err := c.http.Delete(ctx, fmt.Sprintf("/api/v1/internal/search/products/%d", id))

	return err
}
