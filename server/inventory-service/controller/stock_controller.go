package controller

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"inventory-service/services"
)

// StockRequest is the body of the /internal/inventory routes.
type StockRequest struct {
	Items []StockLineInput `json:"items"`
}

func (f *StockRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Items, rule.Required, rule.Max(100)),
	)
}

type StockLineInput struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

func (f *StockLineInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, rule.Min(1)),
		rule.Field(&f.Quantity, rule.Required, rule.Min(1)),
	)
}

// Reserve: POST /api/v1/internal/inventory/reserve. Answers 409 when any
// line can't be reserved, and then reserves nothing.
func Reserve(r *web.Request) *web.Response {
	return stockAction(r, services.From(r).InventoryItems.Reserve)
}

// Release: POST /api/v1/internal/inventory/release.
func Release(r *web.Request) *web.Response {
	return stockAction(r, services.From(r).InventoryItems.Release)
}

// Commit: POST /api/v1/internal/inventory/commit.
func Commit(r *web.Request) *web.Response {
	return stockAction(r, services.From(r).InventoryItems.Commit)
}

func stockAction(r *web.Request, action func(ctx context.Context, lines []services.StockLine) error) *web.Response {
	form, err := r.Validate[StockRequest]()
	if err != nil {
		return web.Fail(err)
	}

	lines := make([]services.StockLine, len(form.Items))
	for i, item := range form.Items {
		lines[i] = services.StockLine{ProductID: item.ProductID, Quantity: item.Quantity}
	}

	err = action(r, lines)
	var stockErr *services.StockError
	if errors.As(err, &stockErr) {
		return web.JSON(map[string]any{
			"message":    stockErr.Error(),
			"product_id": stockErr.ProductID,
			"available":  stockErr.Available,
		}).WithStatus(http.StatusConflict)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
