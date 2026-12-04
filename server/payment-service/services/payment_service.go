package services

import (
	"context"
	"errors"
	"log/slog"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"payment-service/models"
	"payment-service/repository"
)

// ErrNotPayable means the order isn't waiting for payment.
var ErrNotPayable = errors.New("this order is not awaiting payment")

// ErrChargeFailed means the payment provider declined or errored.
var ErrChargeFailed = errors.New("the payment was declined")

// ErrIdempotencyConflict means the same Idempotency-Key was reused with
// different payment parameters (order_id or method).
var ErrIdempotencyConflict = errors.New("idempotency key was already used for a different payment")

// ErrPaymentInProgress means a concurrent request with the same
// Idempotency-Key is still charging the provider.
var ErrPaymentInProgress = errors.New("a payment with this idempotency key is already in progress")

// PaymentService charges orders. Every lookup is scoped to the paying user.
type PaymentService struct {
	repo     *repository.PaymentRepository
	orders   *OrdersClient
	gateway  Gateway
	currency string
}

func NewPaymentService(repo *repository.PaymentRepository, orders *OrdersClient, gateway Gateway, currency string) *PaymentService {
	return &PaymentService{repo: repo, orders: orders, gateway: gateway, currency: currency}
}

func (s *PaymentService) List(ctx context.Context, page pagination.Page, ownerID int64) (*pagination.Paginator[models.Payment], error) {
	return s.repo.Paginate(ctx, page, ownerID)
}

func (s *PaymentService) Find(ctx context.Context, id int64, ownerID int64) (models.Payment, error) {
	return s.repo.Find(ctx, id, ownerID)
}

// Pay charges the order's total and, on success, marks the order paid.
// When idempotencyKey is provided, repeated requests with the same key return
// the original payment without charging again. The second return value reports
// whether the result was replayed from an existing idempotent payment.
func (s *PaymentService) Pay(ctx context.Context, userID int64, token string, orderID int64, method, idempotencyKey string) (models.Payment, bool, error) {
	if idempotencyKey != "" {
		existing, err := s.repo.FindByIdempotencyKey(ctx, userID, idempotencyKey)
		if err == nil {
			return replayPayment(existing, orderID, method)
		}
		var notFound *db.NotFoundError
		if !errors.As(err, &notFound) {
			return models.Payment{}, false, err
		}
	}

	order, err := s.orders.Get(ctx, token, orderID)
	if err != nil {
		return models.Payment{}, false, err
	}
	if order.Status != "pending" {
		return models.Payment{}, false, ErrNotPayable
	}
	paid, err := s.repo.HasPaid(ctx, order.ID)
	if err != nil {
		return models.Payment{}, false, err
	}
	if paid {
		return models.Payment{}, false, ErrNotPayable
	}

	var keyPtr *string
	if idempotencyKey != "" {
		keyPtr = &idempotencyKey
	}

	payment := models.Payment{
		UserID:         userID,
		OrderID:        order.ID,
		Amount:         order.Total,
		Currency:       s.currency,
		Method:         method,
		Status:         models.StatusPending,
		IdempotencyKey: keyPtr,
	}
	if err := s.repo.Create(ctx, &payment); err != nil {
		if idempotencyKey != "" && db.IsUniqueViolation(err) {
			existing, ferr := s.repo.FindByIdempotencyKey(ctx, userID, idempotencyKey)
			if ferr == nil {
				return replayPayment(existing, orderID, method)
			}
		}
		return models.Payment{}, false, err
	}

	reference, chargeErr := s.gateway.Charge(ctx, payment)
	if chargeErr != nil {
		slog.WarnContext(ctx, "charge failed", "payment_id", payment.ID, "error", chargeErr)
		if err := s.repo.Update(ctx, &payment, db.Values{"status": models.StatusFailed}); err != nil {
			return payment, false, err
		}
		return payment, false, ErrChargeFailed
	}

	if err := s.repo.Update(ctx, &payment, db.Values{
		"status":    models.StatusPaid,
		"reference": &reference,
	}); err != nil {
		return payment, false, err
	}

	// The money is taken; keep trying to tell order-service even if the
	// customer's request has ended.
	if err := s.orders.MarkPaid(context.WithoutCancel(ctx), order.ID); err != nil {
		slog.ErrorContext(ctx, "payment succeeded but order was not marked paid",
			"payment_id", payment.ID, "order_id", order.ID, "error", err)
		return payment, false, err
	}

	return payment, false, nil
}

func replayPayment(existing models.Payment, orderID int64, method string) (models.Payment, bool, error) {
	if existing.OrderID != orderID || existing.Method != method {
		return models.Payment{}, false, ErrIdempotencyConflict
	}
	switch existing.Status {
	case models.StatusPaid:
		return existing, true, nil
	case models.StatusFailed:
		return existing, true, ErrChargeFailed
	default:
		return existing, true, ErrPaymentInProgress
	}
}
