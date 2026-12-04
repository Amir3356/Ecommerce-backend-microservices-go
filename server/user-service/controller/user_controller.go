package controller

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"user-service/middleware"
	"user-service/models"
	"user-service/services"
	"user-service/utils"
)

// StoreProfile is the validated body of POST /profiles.
type StoreProfile struct {
	Name    string  `json:"name"`
	Phone   *string `json:"phone"`
	Address *string `json:"address"`
}

func (f *StoreProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.Address, rule.Max(1000)),
	)
}

// UpdateProfile is the validated body of PUT/PATCH /profiles/{id}; fields
// the client leaves out are not changed.
type UpdateProfile struct {
	Name    validation.Sometimes[string]  `json:"name"`
	Phone   validation.Sometimes[*string] `json:"phone"`
	Address validation.Sometimes[*string] `json:"address"`
}

func (f *UpdateProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.Address, rule.Max(1000)),
	)
}

// Index lists profiles, 15 per page (?page=2).
func Index(r *web.Request) *web.Response {
	user, _ := middleware.CurrentUser(r)

	items, err := services.From(r).Profiles.List(r, r.Page(15), user.ID)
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
	form, err := r.Validate[StoreProfile]()
	if err != nil {
		return web.Fail(err)
	}

	user, _ := middleware.CurrentUser(r)

	item := models.Profile{
		Name:    form.Name,
		Phone:   form.Phone,
		Address: form.Address,
		UserID:  user.ID,
	}
	if err := services.From(r).Profiles.Create(r, &item); err != nil {
		return fail(err)
	}

	return web.Created(item)
}

func Update(r *web.Request) *web.Response {
	item, res := find(r)
	if res != nil {
		return res
	}

	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Profiles.Update(r, &item, db.Values{
		"name":    form.Name,
		"phone":   form.Phone,
		"address": form.Address,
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

	if err := services.From(r).Profiles.Delete(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// find loads the row named by {id}, answering 404 when there is none.
func find(r *web.Request) (models.Profile, *web.Response) {
	id, ok := utils.RouteID(r)
	if !ok {
		return models.Profile{}, web.Abort(http.StatusNotFound)
	}

	user, _ := middleware.CurrentUser(r)

	item, err := services.From(r).Profiles.Find(r, id, user.ID)
	if err != nil {
		return models.Profile{}, web.Fail(err)
	}

	return item, nil
}

// fail answers 409 for unique-constraint conflicts and defers to
// Laravel's error handling for everything else.
func fail(err error) *web.Response {
	if db.IsUniqueViolation(err) {
		return utils.Message(http.StatusConflict, "You already have a profile.")
	}

	return web.Fail(err)
}
