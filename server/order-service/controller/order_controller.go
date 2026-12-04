package controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"order-service/middleware"
	"order-service/models"
	"order-service/services"
	"order-service/utils"
)

// PlaceOrder is the validated body of POST /orders.
type PlaceOrder struct {
	Items           []OrderLine `json:"items"`
	ShippingAddress string      `json:"shipping_address"`
}

func (f *PlaceOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Items, rule.Required, rule.Max(50)),
		rule.Field(&f.ShippingAddress, rule.Required, rule.Max(1000)),
	)
}

// OrderLine is one product and how many of it to buy.
type OrderLine struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

func (f *OrderLine) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, rule.Min(1)),
		rule.Field(&f.Quantity, rule.Required, rule.Min(1), rule.Max(1000)),
	)
}

// UpdateOrder is the validated body of PUT/PATCH /orders/{id}. Only the
// shipping address of a pending order may change; prices and status may not.
type UpdateOrder struct {
	ShippingAddress string `json:"shipping_address"`
}

func (f *UpdateOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ShippingAddress, rule.Required, rule.Max(1000)),
	)
}

// Index lists the caller's orders, 15 per page (?page=2).
func Index(r *web.Request) *web.Response {
	user, _ := middleware.CurrentUser(r)

	orders, err := services.From(r).Orders.List(r, r.Page(15), user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(orders)
}

func Show(r *web.Request) *web.Response {
	order, res := find(r)
	if res != nil {
		return res
	}

	return web.JSON(order)
}

// Store places an order: prices come from product-service and stock is
// reserved in inventory-service before the order is saved.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PlaceOrder]()
	if err != nil {
		return web.Fail(err)
	}

	user, _ := middleware.CurrentUser(r)
	lines := make([]services.StockLine, len(form.Items))
	for i, item := range form.Items {
		lines[i] = services.StockLine{ProductID: item.ProductID, Quantity: item.Quantity}
	}

	order, err := services.From(r).Orders.Place(r, user.ID, lines, form.ShippingAddress)
	if err != nil {
		return fail(err)
	}

	notify(r, user, services.Notification{
		Type:    "order_placed",
		Subject: fmt.Sprintf("Order #%d received", order.ID),
		Message: fmt.Sprintf("We've received your order #%d for %s. It ships once payment is complete.", order.ID, order.Total),
	})

	return web.Created(order)
}

func Update(r *web.Request) *web.Response {
	order, res := find(r)
	if res != nil {
		return res
	}

	form, err := r.Validate[UpdateOrder]()
	if err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Orders.ChangeAddress(r, &order, form.ShippingAddress); err != nil {
		return fail(err)
	}

	return web.JSON(order)
}

// Cancel cancels a pending order and returns its stock: POST /orders/{id}/cancel.
func Cancel(r *web.Request) *web.Response {
	order, res := find(r)
	if res != nil {
		return res
	}

	if err := services.From(r).Orders.Cancel(r, &order); err != nil {
		return fail(err)
	}

	user, _ := middleware.CurrentUser(r)
	notify(r, user, services.Notification{
		Type:    "order_cancelled",
		Subject: fmt.Sprintf("Order #%d cancelled", order.ID),
		Message: fmt.Sprintf("Your order #%d has been cancelled.", order.ID),
	})

	return web.JSON(order)
}

// MarkPaid is called by payment-service after a successful charge:
// POST /internal/orders/{id}/paid.
func MarkPaid(r *web.Request) *web.Response {
	id, ok := utils.RouteID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	order, err := services.From(r).Orders.MarkPaid(r, id)
	if err != nil {
		return fail(err)
	}

	return web.JSON(order)
}

// notify sends n to the caller after the response, so a notification
// problem never fails the order itself.
func notify(r *web.Request, user middleware.Identity, n services.Notification) {
	n.UserID, n.Email, n.Name = user.ID, user.Email, user.Name
	r.Background(func(ctx context.Context) error {
		return services.From(ctx).Notifications.Send(ctx, n)
	})
}

// find loads the caller's order named by {id}, answering 404 when there is none.
func find(r *web.Request) (models.Order, *web.Response) {
	id, ok := utils.RouteID(r)
	if !ok {
		return models.Order{}, web.Abort(http.StatusNotFound)
	}

	user, _ := middleware.CurrentUser(r)
	order, err := services.From(r).Orders.Find(r, id, user.ID)
	if err != nil {
		return models.Order{}, web.Fail(err)
	}

	return order, nil
}

// fail maps the order service's errors onto HTTP answers.
func fail(err error) *web.Response {
	var productErr *services.ProductError
	var stockErr *services.OutOfStockError

	switch {
	case errors.As(err, &productErr):
		return utils.Message(http.StatusUnprocessableEntity, productErr.Error())
	case errors.As(err, &stockErr):
		return utils.Message(http.StatusConflict, stockErr.Error())
	case errors.Is(err, services.ErrWrongStatus):
		return utils.Message(http.StatusConflict, err.Error())
	case errors.Is(err, services.ErrUpstream):
		return utils.Message(http.StatusBadGateway, services.ErrUpstream.Error())
	}

	return web.Fail(err)
}
