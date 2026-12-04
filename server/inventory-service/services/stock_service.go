package services

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"inventory-service/models"
)

// StockLine is a quantity of one product.
type StockLine struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

// ErrInsufficientStock is returned when a product has fewer free units than asked for.
var ErrInsufficientStock = errors.New("insufficient stock")

// StockError says which product could not be reserved.
type StockError struct {
	ProductID int64
	Requested int64
	Available int64
}

func (e *StockError) Error() string {
	return fmt.Sprintf("product %d: requested %d, only %d available", e.ProductID, e.Requested, e.Available)
}

func (e *StockError) Unwrap() error { return ErrInsufficientStock }

// Reserve holds units for an order that hasn't been paid yet. Either every
// line is reserved or none is.
func (s *InventoryItemService) Reserve(ctx context.Context, lines []StockLine) error {
	return s.apply(ctx, lines, func(item *models.InventoryItem, qty int64) error {
		available := item.Quantity - item.Reserved
		if available < qty {
			return &StockError{ProductID: item.ProductID, Requested: qty, Available: available}
		}
		item.Reserved += qty

		return nil
	})
}

// Release gives back units that an order reserved, for example when it is cancelled.
func (s *InventoryItemService) Release(ctx context.Context, lines []StockLine) error {
	return s.apply(ctx, lines, func(item *models.InventoryItem, qty int64) error {
		item.Reserved = max(item.Reserved-qty, 0)

		return nil
	})
}

// Commit turns a paid order's reservation into a sale: the units leave stock.
func (s *InventoryItemService) Commit(ctx context.Context, lines []StockLine) error {
	return s.apply(ctx, lines, func(item *models.InventoryItem, qty int64) error {
		item.Quantity = max(item.Quantity-qty, 0)
		item.Reserved = max(item.Reserved-qty, 0)

		return nil
	})
}

// apply changes the stock of every line inside one transaction, with two
// queries however many lines there are: one SELECT ... FOR UPDATE that
// locks every row, and one UPDATE that saves them all.
func (s *InventoryItemService) apply(ctx context.Context, lines []StockLine,
	change func(item *models.InventoryItem, qty int64) error) error {
	lines = merge(lines)
	if len(lines) == 0 {
		return nil
	}
	ids := make([]int64, len(lines))
	for i, line := range lines {
		ids[i] = line.ProductID
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		items, err := s.repo.FindByProductsForUpdate(ctx, ids)
		if err != nil {
			return err
		}
		byProduct := make(map[int64]*models.InventoryItem, len(items))
		for i := range items {
			byProduct[items[i].ProductID] = &items[i]
		}

		for _, line := range lines {
			item, ok := byProduct[line.ProductID]
			if !ok {
				return &StockError{ProductID: line.ProductID, Requested: line.Quantity}
			}
			if err := change(item, line.Quantity); err != nil {
				return err
			}
		}

		return s.repo.SaveStock(ctx, items, date.Now(ctx))
	})
}

// merge adds up lines for the same product, keeping the first-seen order.
func merge(lines []StockLine) []StockLine {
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
