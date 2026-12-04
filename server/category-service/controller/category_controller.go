package controller

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"category-service/models"
	"category-service/services"
	"category-service/utils"
)

// StoreCategory is the validated body of POST /categories.
type StoreCategory struct {
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	ParentID *int64 `json:"parent_id"`
}

func (f *StoreCategory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Required, rule.Max(255), rule.Unique("categories", "slug")),
		rule.Field(&f.ParentID, rule.Min(1)),
	)
}

// UpdateCategory is the validated body of PUT/PATCH /categories/{id}; fields
// the client leaves out are not changed.
type UpdateCategory struct {
	Name     validation.Sometimes[string] `json:"name"`
	Slug     validation.Sometimes[string] `json:"slug"`
	ParentID validation.Sometimes[*int64] `json:"parent_id"`
}

func (f *UpdateCategory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Required, rule.Max(255)),
		rule.Field(&f.ParentID, rule.Min(1)),
	)
}

// Index lists categories, 15 per page (?page=2).
func Index(r *web.Request) *web.Response {
	items, err := services.From(r).Categories.List(r, r.Page(15))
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
	form, err := r.Validate[StoreCategory]()
	if err != nil {
		return web.Fail(err)
	}

	item := models.Category{
		Name:     form.Name,
		Slug:     form.Slug,
		ParentID: form.ParentID,
	}
	if err := services.From(r).Categories.Create(r, &item); err != nil {
		return fail(err)
	}

	return web.Created(item)
}

func Update(r *web.Request) *web.Response {
	item, res := find(r)
	if res != nil {
		return res
	}

	form, err := r.Validate[UpdateCategory]()
	if err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Categories.Update(r, &item, db.Values{
		"name":      form.Name,
		"slug":      form.Slug,
		"parent_id": form.ParentID,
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

	if err := services.From(r).Categories.Delete(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// find loads the row named by {id}, answering 404 when there is none.
func find(r *web.Request) (models.Category, *web.Response) {
	id, ok := utils.RouteID(r)
	if !ok {
		return models.Category{}, web.Abort(http.StatusNotFound)
	}

	item, err := services.From(r).Categories.Find(r, id)
	if err != nil {
		return models.Category{}, web.Fail(err)
	}

	return item, nil
}

// fail answers 409 for unique-constraint conflicts and defers to
// Laravel's error handling for everything else.
func fail(err error) *web.Response {
	if db.IsUniqueViolation(err) {
		return utils.Message(http.StatusConflict, "A category with that slug already exists.")
	}

	return web.Fail(err)
}
