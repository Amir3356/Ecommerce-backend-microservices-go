package services

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/httpclient"
	"go.laravel.com/numeric"
)

// ErrUpstream means another service failed or answered unexpectedly.
var ErrUpstream = errors.New("a dependent service is unavailable")

// Product is the part of product-service's answer that orders need.
type Product struct {
	ID    int64           `json:"id"`
	Name  string          `json:"name"`
	Price numeric.Decimal `json:"price"`
}

// CatalogClient reads products from product-service.
type CatalogClient struct {
	http *httpclient.Client
}

// Products fetches every product an order names with one request,
// GET /api/v1/products?ids=1,2,3, instead of one request per line. It
// returns a *ProductError for the first id that doesn't exist.
func (c *CatalogClient) Products(ctx context.Context, ids []int64) (map[int64]Product, error) {
	list := make([]string, len(ids))
	for i, id := range ids {
		list[i] = strconv.FormatInt(id, 10)
	}

	res, err := c.http.Get(ctx, "/api/v1/products?ids="+strings.Join(list, ","))
	if err != nil {
		return nil, fmt.Errorf("%w: product-service: %v", ErrUpstream, err)
	}
	if !res.Successful() {
		return nil, fmt.Errorf("%w: product-service answered %d", ErrUpstream, res.Status)
	}
	body, err := res.JSON[struct {
		Data []Product `json:"data"`
	}]()
	if err != nil {
		return nil, fmt.Errorf("%w: product-service: %v", ErrUpstream, err)
	}

	products := make(map[int64]Product, len(body.Data))
	for _, p := range body.Data {
		products[p.ID] = p
	}
	for _, id := range ids {
		if _, ok := products[id]; !ok {
			return nil, &ProductError{ProductID: id}
		}
	}

	return products, nil
}

// StockLine is a quantity of one product, as inventory-service expects it.
type StockLine struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

// InventoryClient calls inventory-service's internal stock routes.
type InventoryClient struct {
	http *httpclient.Client
}

func (c *InventoryClient) Reserve(ctx context.Context, lines []StockLine) error {
	return c.send(ctx, "/api/v1/internal/inventory/reserve", lines)
}

func (c *InventoryClient) Release(ctx context.Context, lines []StockLine) error {
	return c.send(ctx, "/api/v1/internal/inventory/release", lines)
}

func (c *InventoryClient) Commit(ctx context.Context, lines []StockLine) error {
	return c.send(ctx, "/api/v1/internal/inventory/commit", lines)
}

func (c *InventoryClient) send(ctx context.Context, path string, lines []StockLine) error {
	res, err := c.http.JSON(map[string]any{"items": lines}).Post(ctx, path)
	if err != nil {
		return fmt.Errorf("%w: inventory-service: %v", ErrUpstream, err)
	}
	if res.Status == http.StatusConflict {
		body, _ := res.JSON[struct {
			Message string `json:"message"`
		}]()
		return &OutOfStockError{Message: body.Message}
	}
	if !res.Successful() {
		return fmt.Errorf("%w: inventory-service answered %d", ErrUpstream, res.Status)
	}

	return nil
}
