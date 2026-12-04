package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"

	"order-service/models"
	"order-service/repository"
)

// ProductError means an order named a product that doesn't exist.
type ProductError struct{ ProductID int64 }

func (e *ProductError) Error() string { return fmt.Sprintf("product %d does not exist", e.ProductID) }

// OutOfStockError means inventory-service couldn't reserve the order's items.
type OutOfStockError struct{ Message string }

func (e *OutOfStockError) Error() string { return "out of stock: " + e.Message }

// ErrWrongStatus means the order's status doesn't allow the action.
var ErrWrongStatus = errors.New("the order's status does not allow this")

// OrderService places, cancels and settles orders. Every user-facing
// lookup is scoped to the user who owns the order.
type OrderService struct {
	repo      *repository.OrderRepository
	catalog   *CatalogClient
	inventory *InventoryClient
}

func NewOrderService(repo *repository.OrderRepository, catalog *CatalogClient, inventory *InventoryClient) *OrderService {
	return &OrderService{repo: repo, catalog: catalog, inventory: inventory}
}

func (s *OrderService) List(ctx context.Context, page pagination.Page, ownerID int64) (*pagination.Paginator[models.Order], error) {
	return s.repo.Paginate(ctx, page, ownerID)
}

func (s *OrderService) Find(ctx context.Context, id int64, ownerID int64) (models.Order, error) {
	return s.repo.Find(ctx, id, ownerID)
}

// Place prices the lines from product-service (one request for all of
// them), reserves their stock in inventory-service, then saves the order. If saving fails, the
// reservation is released again.
func (s *OrderService) Place(ctx context.Context, userID int64, lines []StockLine, address string) (models.Order, error) {
	lines = mergeLines(lines)

	ids := make([]int64, len(lines))
	for i, line := range lines {
		ids[i] = line.ProductID
	}
	products, err := s.catalog.Products(ctx, ids)
	if err != nil {
		return models.Order{}, err
	}

	items := make([]models.OrderItem, 0, len(lines))
	total := numeric.FromInt(0)
	for _, line := range lines {
		product := products[line.ProductID]
		items = append(items, models.OrderItem{
			ProductID: line.ProductID,
			Quantity:  line.Quantity,
			UnitPrice: product.Price,
		})
		total = total.Add(product.Price.Mul(numeric.FromInt(line.Quantity)))
	}

	if err := s.inventory.Reserve(ctx, lines); err != nil {
		return models.Order{}, err
	}

	order := models.Order{
		UserID:          userID,
		Total:           total.Round(2),
		ShippingAddress: address,
		Status:          models.StatusPending,
	}
	if err := s.repo.Create(ctx, &order, items); err != nil {
		if relErr := s.inventory.Release(context.WithoutCancel(ctx), lines); relErr != nil {
			slog.ErrorContext(ctx, "could not release stock after a failed order", "error", relErr)
		}
		return models.Order{}, err
	}

	return order, nil
}

// ChangeAddress updates where a pending order ships to.
func (s *OrderService) ChangeAddress(ctx context.Context, order *models.Order, address string) error {
	if order.Status != models.StatusPending {
		return ErrWrongStatus
	}

	return s.repo.Update(ctx, order, db.Values{"shipping_address": address})
}

// Cancel cancels a pending order and gives its stock back.
func (s *OrderService) Cancel(ctx context.Context, order *models.Order) error {
	if order.Status != models.StatusPending {
		return ErrWrongStatus
	}
	if err := s.inventory.Release(ctx, linesOf(*order)); err != nil {
		return err
	}

	return s.repo.Update(ctx, order, db.Values{"status": models.StatusCancelled})
}

// MarkPaid settles a pending order once payment-service has charged it:
// the reserved stock is committed and the order becomes paid. Calling it
// again for a paid order does nothing, so payment-service may retry.
func (s *OrderService) MarkPaid(ctx context.Context, id int64) (models.Order, error) {
	var order models.Order
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		order, err = s.repo.FindForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if order.Status == models.StatusPaid {
			return nil
		}
		if order.Status != models.StatusPending {
			return ErrWrongStatus
		}
		// Update first and commit stock last: if inventory-service fails,
		// the transaction rolls the status back and the call can be retried.
		if err := s.repo.Update(ctx, &order, db.Values{"status": models.StatusPaid}); err != nil {
			return err
		}

		return s.inventory.Commit(ctx, linesOf(order))
	})

	return order, err
}

func linesOf(order models.Order) []StockLine {
	lines := make([]StockLine, len(order.Items))
	for i, item := range order.Items {
		lines[i] = StockLine{ProductID: item.ProductID, Quantity: item.Quantity}
	}

	return lines
}

// mergeLines adds up lines for the same product, keeping the first-seen order.
func mergeLines(lines []StockLine) []StockLine {
	index := map[int64]int{}
	var out []StockLine
	for _, l := range lines {
		if i, ok := index[l.ProductID]; ok {
			out[i].Quantity += l.Quantity
			continue
		}
		index[l.ProductID] = len(out)
		out = append(out, l)
	}

	return out
}
