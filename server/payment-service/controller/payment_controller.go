package controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"payment-service/middleware"
	"payment-service/models"
	"payment-service/services"
	"payment-service/utils"
)

// PayOrder is the validated body of POST /payments. The amount comes from
// the order itself, so clients can't choose what they pay.
type PayOrder struct {
	OrderID int64  `json:"order_id"`
	Method  string `json:"method"`
}

func (f *PayOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OrderID, rule.Required, rule.Min(1)),
		rule.Field(&f.Method, rule.Required, rule.In("card", "paypal", "bank_transfer", "cash_on_delivery")),
	)
}

// Index lists the caller's payments, 15 per page (?page=2).
func Index(r *web.Request) *web.Response {
	user, _ := middleware.CurrentUser(r)

	payments, err := services.From(r).Payments.List(r, r.Page(15), user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(payments)
}

func Show(r *web.Request) *web.Response {
	id, ok := utils.RouteID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	user, _ := middleware.CurrentUser(r)
	payment, err := services.From(r).Payments.Find(r, id, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(payment)
}

// Store pays one of the caller's pending orders.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PayOrder]()
	if err != nil {
		return web.Fail(err)
	}

	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if len(idempotencyKey) > 128 {
		return utils.Message(http.StatusUnprocessableEntity, "Idempotency-Key must be at most 128 characters.")
	}

	user, _ := middleware.CurrentUser(r)
	payment, replayed, err := services.From(r).Payments.Pay(r, user.ID, user.Token, form.OrderID, form.Method, idempotencyKey)

	switch {
	case err == nil:
		if replayed {
			return web.JSON(payment)
		}
		r.Background(func(ctx context.Context) error {
			return services.From(ctx).Notifications.Send(ctx, services.Notification{
				UserID:  user.ID,
				Email:   user.Email,
				Name:    user.Name,
				Type:    "payment_received",
				Subject: fmt.Sprintf("Payment received for order #%d", payment.OrderID),
				Message: fmt.Sprintf("We've received %s %s for order #%d (reference %s). Thank you!",
					payment.Amount, payment.Currency, payment.OrderID, *payment.Reference),
			})
		})

		return web.Created(payment)
	case errors.Is(err, services.ErrOrderNotFound):
		return utils.Message(http.StatusUnprocessableEntity, "That order does not exist.")
	case errors.Is(err, services.ErrNotPayable),
		errors.Is(err, services.ErrIdempotencyConflict),
		errors.Is(err, services.ErrPaymentInProgress):
		return utils.Message(http.StatusConflict, err.Error())
	case errors.Is(err, services.ErrChargeFailed):
		return web.JSON(withMessage(payment, err.Error())).WithStatus(http.StatusPaymentRequired)
	case errors.Is(err, services.ErrUpstream):
		return utils.Message(http.StatusBadGateway, services.ErrUpstream.Error())
	}

	return web.Fail(err)
}

func withMessage(p models.Payment, text string) map[string]any {
	return map[string]any{"message": text, "payment": p}
}
