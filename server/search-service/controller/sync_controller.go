package controller

import (
	"net/http"
	"time"

	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"search-service/models"
	"search-service/services"
	"search-service/utils"
)

// ProductBody is the product as product-service shows it.
type ProductBody struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	SKU         string          `json:"sku"`
	Description *string         `json:"description"`
	Price       numeric.Decimal `json:"price"`
	CategoryID  *int64          `json:"category_id"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

func (f *ProductBody) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required, rule.Min(1)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.SKU, rule.Required, rule.Max(64)),
		rule.Field(&f.Price, rule.Required, rule.Min(0)),
		rule.Field(&f.CreatedAt, rule.Required),
		rule.Field(&f.UpdatedAt, rule.Required),
	)
}

// SyncProduct stores product-service's latest version of a product:
// PUT /internal/search/products/{id}. The body is the product as
// product-service shows it.
func SyncProduct(r *web.Request) *web.Response {
	id, ok := utils.RouteID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	body, err := r.Validate[ProductBody]()
	if err != nil {
		return web.Fail(err)
	}
	if body.ID != id {
		return utils.Message(http.StatusUnprocessableEntity, "The body's id must match the URL's.")
	}

	product := models.Product{
		ID: body.ID, Name: body.Name, SKU: body.SKU, Description: body.Description,
		Price: body.Price, CategoryID: body.CategoryID, CreatedAt: body.CreatedAt, UpdatedAt: body.UpdatedAt,
	}
	if err := services.From(r).Search.Sync(r, product); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// RemoveProduct drops a deleted product: DELETE /internal/search/products/{id}.
func RemoveProduct(r *web.Request) *web.Response {
	id, ok := utils.RouteID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Search.Remove(r, id); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
