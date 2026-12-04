package controller

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"inventory-service/models"
	"inventory-service/services"
	"inventory-service/utils"
)

// StoreInventoryItem is the validated body of POST /inventory.
type StoreInventoryItem struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
	Reserved  int64 `json:"reserved"`
}

func (f *StoreInventoryItem) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, rule.Min(1), rule.Unique("inventory_items", "product_id")),
		rule.Field(&f.Quantity, rule.Min(0)),
		rule.Field(&f.Reserved, rule.Min(0)),
	)
}

// UpdateInventoryItem is the validated body of PUT/PATCH /inventory/{id}; fields
// the client leaves out are not changed.
type UpdateInventoryItem struct {
	ProductID validation.Sometimes[int64] `json:"product_id"`
	Quantity  validation.Sometimes[int64] `json:"quantity"`
	Reserved  validation.Sometimes[int64] `json:"reserved"`
}

func (f *UpdateInventoryItem) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, rule.Min(1)),
		rule.Field(&f.Quantity, rule.Min(0)),
		rule.Field(&f.Reserved, rule.Min(0)),
	)
}

// Index lists inventory, 15 per page (?page=2).
func Index(r *web.Request) *web.Response {
	items, err := services.From(r).InventoryItems.List(r, r.Page(15))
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
	form, err := r.Validate[StoreInventoryItem]()
	if err != nil {
		return web.Fail(err)
	}

	item := models.InventoryItem{
		ProductID: form.ProductID,
		Quantity:  form.Quantity,
		Reserved:  form.Reserved,
	}
	if err := services.From(r).InventoryItems.Create(r, &item); err != nil {
		return fail(err)
	}

	return web.Created(item)
}

func Update(r *web.Request) *web.Response {
	item, res := find(r)
	if res != nil {
		return res
	}

	form, err := r.Validate[UpdateInventoryItem]()
	if err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).InventoryItems.Update(r, &item, db.Values{
		"product_id": form.ProductID,
		"quantity":   form.Quantity,
		"reserved":   form.Reserved,
	}); err != nil {
		return fail(err)
	}

	return web.JSON(item)
}

func Destroy(r *web.Request) *web.Response {
	item, res := find(r)
	if res != nil {
		return res
	}

	if err := services.From(r).InventoryItems.Delete(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// find loads the row named by {id}, answering 404 when there is none.
func find(r *web.Request) (models.InventoryItem, *web.Response) {
	id, ok := utils.RouteID(r)
	if !ok {
		return models.InventoryItem{}, web.Abort(http.StatusNotFound)
	}

	item, err := services.From(r).InventoryItems.Find(r, id)
	if err != nil {
		return models.InventoryItem{}, web.Fail(err)
	}

	return item, nil
}

// fail answers 409 for unique-constraint conflicts and defers to
// Laravel's error handling for everything else.
func fail(err error) *web.Response {
	if db.IsUniqueViolation(err) {
		return utils.Message(http.StatusConflict, "This product already has an inventory record.")
	}

	return web.Fail(err)
}
