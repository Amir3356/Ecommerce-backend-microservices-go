package controller

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"cart-service/middleware"
	"cart-service/services"
	"cart-service/utils"
)

// AddItem is the body of POST /cart/items.
type AddItem struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

func (f *AddItem) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, rule.Min(1)),
		rule.Field(&f.Quantity, rule.Required, rule.Min(1), rule.Max(services.MaxQuantity)),
	)
}

// SetQuantity is the body of PUT /cart/items/{product_id}.
type SetQuantity struct {
	Quantity int64 `json:"quantity"`
}

func (f *SetQuantity) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Quantity, rule.Required, rule.Min(1), rule.Max(services.MaxQuantity)),
	)
}

// Checkout is the body of POST /cart/checkout.
type Checkout struct {
	ShippingAddress string `json:"shipping_address"`
}

func (f *Checkout) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ShippingAddress, rule.Required, rule.Max(1000)),
	)
}

// Show returns the caller's cart at today's prices: GET /cart.
func Show(r *web.Request) *web.Response {
	user, _ := middleware.CurrentUser(r)

	return cartResponse(r, user.ID, http.StatusOK)
}

// AddToCart adds units of a product: POST /cart/items.
func AddToCart(r *web.Request) *web.Response {
	form, err := r.Validate[AddItem]()
	if err != nil {
		return web.Fail(err)
	}

	user, _ := middleware.CurrentUser(r)
	if err := services.From(r).Cart.Add(r, user.ID, form.ProductID, form.Quantity); err != nil {
		return failed(err)
	}

	return cartResponse(r, user.ID, http.StatusOK)
}

// UpdateItem sets a product's quantity: PUT /cart/items/{product_id}.
func UpdateItem(r *web.Request) *web.Response {
	productID, ok := productIDFrom(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[SetQuantity]()
	if err != nil {
		return web.Fail(err)
	}

	user, _ := middleware.CurrentUser(r)
	if err := services.From(r).Cart.SetQuantity(r, user.ID, productID, form.Quantity); err != nil {
		return failed(err)
	}

	return cartResponse(r, user.ID, http.StatusOK)
}

// RemoveItem takes a product out: DELETE /cart/items/{product_id}.
func RemoveItem(r *web.Request) *web.Response {
	productID, ok := productIDFrom(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	user, _ := middleware.CurrentUser(r)
	if err := services.From(r).Cart.Remove(r, user.ID, productID); err != nil {
		return failed(err)
	}

	return cartResponse(r, user.ID, http.StatusOK)
}

// Clear empties the cart: DELETE /cart.
func Clear(r *web.Request) *web.Response {
	user, _ := middleware.CurrentUser(r)
	if err := services.From(r).Cart.Clear(r, user.ID); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// CheckoutCart places an order for the whole cart and empties it:
// POST /cart/checkout. It answers 201 with the order from order-service.
func CheckoutCart(r *web.Request) *web.Response {
	form, err := r.Validate[Checkout]()
	if err != nil {
		return web.Fail(err)
	}

	user, _ := middleware.CurrentUser(r)
	order, err := services.From(r).Cart.Checkout(r, user.ID, user.Token, form.ShippingAddress)
	if err != nil {
		return failed(err)
	}

	return web.Created(order)
}

func cartResponse(r *web.Request, userID int64, status int) *web.Response {
	cart, err := services.From(r).Cart.View(r, userID)
	if err != nil {
		return failed(err)
	}

	return web.JSON(cart).WithStatus(status)
}

// failed turns a cart error into the right HTTP answer.
func failed(err error) *web.Response {
	var rejected *services.OrderRejected
	switch {
	case errors.Is(err, services.ErrUnknownProduct):
		return utils.Message(http.StatusUnprocessableEntity, "That product does not exist.")
	case errors.Is(err, services.ErrCartFull):
		return utils.Message(http.StatusUnprocessableEntity, "Your cart is full: it holds at most 50 different products.")
	case errors.Is(err, services.ErrNotInCart):
		return utils.Message(http.StatusNotFound, "That product is not in your cart.")
	case errors.Is(err, services.ErrEmptyCart):
		return utils.Message(http.StatusUnprocessableEntity, "Your cart is empty.")
	case errors.As(err, &rejected):
		return utils.Message(rejected.Status, rejected.Message)
	case errors.Is(err, services.ErrUpstream):
		return utils.Message(http.StatusBadGateway, "A service the cart depends on is unavailable. Please try again.")
	default:
		return web.Fail(err)
	}
}

func productIDFrom(r *web.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("product_id"), 10, 64)

	return id, err == nil && id > 0
}
