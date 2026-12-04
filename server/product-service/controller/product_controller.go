package controller

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"product-service/models"
	"product-service/services"
	"product-service/utils"
)

// StoreProduct is the validated body of POST /products.
type StoreProduct struct {
	Name        string          `json:"name"`
	SKU         string          `json:"sku"`
	Description *string         `json:"description"`
	Price       numeric.Decimal `json:"price"`
	CategoryID  *int64          `json:"category_id"`
}

func (f *StoreProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.SKU, rule.Required, rule.Max(64), rule.Unique("products", "sku")),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.Price, rule.Required, rule.Min(0)),
		rule.Field(&f.CategoryID, rule.Min(1)),
	)
}

// UpdateProduct is the validated body of PUT/PATCH /products/{id}; fields
// the client leaves out are not changed.
type UpdateProduct struct {
	Name        validation.Sometimes[string]          `json:"name"`
	SKU         validation.Sometimes[string]          `json:"sku"`
	Description validation.Sometimes[*string]         `json:"description"`
	Price       validation.Sometimes[numeric.Decimal] `json:"price"`
	CategoryID  validation.Sometimes[*int64]          `json:"category_id"`
}

func (f *UpdateProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.SKU, rule.Required, rule.Max(64)),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.Price, rule.Required, rule.Min(0)),
		rule.Field(&f.CategoryID, rule.Min(1)),
	)
}

// maxLookup is the most products one ?ids= lookup returns.
const maxLookup = 100

// Index lists products, 15 per page (?page=2). Two other forms answer
// {"data": [...]} from one query:
//
//   - ?ids=1,2,3 returns just those products, up to 100, so a caller such
//     as order-service never asks for products one at a time.
//   - ?after_id=0&per_page=100 returns products in id order after that id,
//     with "next_after_id" to continue from (null at the end). It's how
//     search-service reads the whole catalogue.
func Index(r *web.Request) *web.Response {
	if raw := r.URL.Query().Get("ids"); raw != "" {
		return lookup(r, raw)
	}
	if raw := r.URL.Query().Get("after_id"); raw != "" {
		return after(r, raw)
	}

	items, err := services.From(r).Products.List(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(items)
}

func Show(r *web.Request) *web.Response {
	item, res := find(r)
	if res != nil {
		return res
	}

	return web.JSON(item)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreProduct]()
	if err != nil {
		return web.Fail(err)
	}

	item := models.Product{
		Name:        form.Name,
		SKU:         form.SKU,
		Description: form.Description,
		Price:       form.Price,
		CategoryID:  form.CategoryID,
	}
	if err := services.From(r).Products.Create(r, &item); err != nil {
		return fail(err)
	}
	syncSearch(r, item)

	return web.Created(item)
}

func Update(r *web.Request) *web.Response {
	item, res := find(r)
	if res != nil {
		return res
	}

	form, err := r.Validate[UpdateProduct]()
	if err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Products.Update(r, &item, db.Values{
		"name":        form.Name,
		"sku":         form.SKU,
		"description": form.Description,
		"price":       form.Price,
		"category_id": form.CategoryID,
	}); err != nil {
		return fail(err)
	}
	syncSearch(r, item)

	return web.JSON(item)
}

func Destroy(r *web.Request) *web.Response {
	item, res := find(r)
	if res != nil {
		return res
	}

	if err := services.From(r).Products.Delete(r, &item); err != nil {
		return web.Fail(err)
	}
	r.Background(func(ctx context.Context) error {
		return services.From(ctx).Search.Remove(ctx, item.ID)
	})

	return web.NoContent()
}

// find loads the row named by {id}, answering 404 when there is none.
func find(r *web.Request) (models.Product, *web.Response) {
	id, ok := utils.RouteID(r)
	if !ok {
		return models.Product{}, web.Abort(http.StatusNotFound)
	}

	item, err := services.From(r).Products.Find(r, id)
	if err != nil {
		return models.Product{}, web.Fail(err)
	}

	return item, nil
}

// fail answers 409 for unique-constraint conflicts and defers to
// Laravel's error handling for everything else.
func fail(err error) *web.Response {
	if db.IsUniqueViolation(err) {
		return utils.Message(http.StatusConflict, "A product with that SKU already exists.")
	}

	return web.Fail(err)
}

// lookup answers GET /products?ids=1,2,3. Products that don't exist are
// left out of the answer.
func lookup(r *web.Request, raw string) *web.Response {
	ids, ok := parseIDs(raw)
	if !ok {
		return utils.Message(http.StatusUnprocessableEntity,
			"ids must be up to 100 comma-separated positive whole numbers.")
	}

	products, err := services.From(r).Products.FindMany(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": products})
}

// parseIDs reads "1,2,3", dropping duplicates.
func parseIDs(raw string) ([]int64, bool) {
	seen := map[int64]bool{}
	var ids []int64
	for _, part := range strings.Split(raw, ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || id <= 0 {
			return nil, false
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}

	return ids, len(ids) <= maxLookup
}

// after answers GET /products?after_id=0&per_page=100.
func after(r *web.Request, raw string) *web.Response {
	afterID, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || afterID < 0 {
		return utils.Message(http.StatusUnprocessableEntity, "after_id must be a whole number of at least 0.")
	}
	perPage := 15
	if raw := r.URL.Query().Get("per_page"); raw != "" {
		if perPage, err = strconv.Atoi(raw); err != nil || perPage < 1 || perPage > maxLookup {
			return utils.Message(http.StatusUnprocessableEntity, "per_page must be between 1 and 100.")
		}
	}

	products, err := services.From(r).Products.After(r, afterID, perPage)
	if err != nil {
		return web.Fail(err)
	}

	var next *int64
	if len(products) == perPage {
		next = &products[len(products)-1].ID
	}

	return web.JSON(map[string]any{"data": products, "next_after_id": next})
}

// syncSearch sends the product to search-service after the response, so a
// search-service problem never fails the change. search:reindex repairs
// the index if a change is lost.
func syncSearch(r *web.Request, item models.Product) {
	r.Background(func(ctx context.Context) error {
		return services.From(ctx).Search.Sync(ctx, item)
	})
}
