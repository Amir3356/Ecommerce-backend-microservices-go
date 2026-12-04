package services

import (
	"context"
	"encoding/json"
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

// Product is the part of product-service's answer the cart needs.
type Product struct {
	ID    int64           `json:"id"`
	Name  string          `json:"name"`
	Price numeric.Decimal `json:"price"`
}

// CatalogClient reads products from product-service.
type CatalogClient struct {
	http *httpclient.Client
}

// Products fetches every product in ids with one request,
// GET /api/v1/products?ids=1,2,3, never one request per cart line.
// Products that no longer exist are missing from the map.
func (c *CatalogClient) Products(ctx context.Context, ids []int64) (map[int64]Product, error) {
	products := make(map[int64]Product, len(ids))
	if len(ids) == 0 {
		return products, nil
	}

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

	for _, p := range body.Data {
		products[p.ID] = p
	}

	return products, nil
}

// OrderLine is one line of the order that checkout places.
type OrderLine struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

// OrderRejected means order-service refused the order, such as when an
// item is out of stock (409) or no longer exists (422). Status and
// Message are order-service's, for the client.
type OrderRejected struct {
	Status  int
	Message string
}

func (e *OrderRejected) Error() string { return "order refused: " + e.Message }

// OrdersClient places orders in order-service as the user, with their token.
type OrdersClient struct {
	http *httpclient.Client
}

// Place creates the order and returns order-service's answer as it is.
func (c *OrdersClient) Place(ctx context.Context, token string, lines []OrderLine, address string) (json.RawMessage, error) {
	res, err := c.http.Token(token).
		JSON(map[string]any{"items": lines, "shipping_address": address}).
		Post(ctx, "/api/v1/orders")
	if err != nil {
		return nil, fmt.Errorf("%w: order-service: %v", ErrUpstream, err)
	}

	switch {
	case res.Status == http.StatusCreated:
		return json.RawMessage(res.Body), nil
	case res.Status == http.StatusConflict, res.Status == http.StatusUnprocessableEntity:
		body, _ := res.JSON[struct {
			Message string `json:"message"`
		}]()
		return nil, &OrderRejected{Status: res.Status, Message: body.Message}
	default:
		return nil, fmt.Errorf("%w: order-service answered %d", ErrUpstream, res.Status)
	}
}
