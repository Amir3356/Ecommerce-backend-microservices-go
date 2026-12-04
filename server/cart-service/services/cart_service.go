package services

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"cart-service/repository"
)

const (
	// MaxLines is the most different products a cart holds: the most lines
	// order-service accepts in one order.
	MaxLines = 50
	// MaxQuantity is the most units of one product a cart holds, as in an order.
	MaxQuantity = 1000
)

var (
	// ErrUnknownProduct means the product doesn't exist in product-service.
	ErrUnknownProduct = errors.New("that product does not exist")
	// ErrCartFull means the cart already holds MaxLines products.
	ErrCartFull = errors.New("the cart is full")
	// ErrNotInCart means the product isn't in the cart.
	ErrNotInCart = errors.New("that product is not in the cart")
	// ErrEmptyCart means there is nothing to check out.
	ErrEmptyCart = errors.New("the cart is empty")
)

// Cart is the cart as clients see it, priced from product-service.
type Cart struct {
	Items []CartLine `json:"items"`
	// ItemCount is the number of units in the cart.
	ItemCount int64 `json:"item_count"`
	// Total is the price of every available line.
	Total numeric.Decimal `json:"total"`
}

// CartLine is one product in the cart at today's price. A product that has
// been deleted from the catalogue stays in the cart with Available false
// and no price, and checkout would fail until it is removed.
type CartLine struct {
	ProductID int64            `json:"product_id"`
	Name      string           `json:"name"`
	Quantity  int64            `json:"quantity"`
	UnitPrice *numeric.Decimal `json:"unit_price"`
	LineTotal *numeric.Decimal `json:"line_total"`
	Available bool             `json:"available"`
}

// CartService keeps each user's cart and turns it into an order.
type CartService struct {
	repo    *repository.CartRepository
	catalog *CatalogClient
	orders  *OrdersClient
}

func NewCartService(repo *repository.CartRepository, catalog *CatalogClient, orders *OrdersClient) *CartService {
	return &CartService{repo: repo, catalog: catalog, orders: orders}
}

// View returns the user's cart with two queries' worth of work however many
// lines it has: one SELECT for the items and one request to product-service
// for all of their prices.
func (s *CartService) View(ctx context.Context, userID int64) (Cart, error) {
	items, err := s.repo.Items(ctx, userID)
	if err != nil {
		return Cart{}, err
	}
	ids := make([]int64, len(items))
	for i, item := range items {
		ids[i] = item.ProductID
	}
	products, err := s.catalog.Products(ctx, ids)
	if err != nil {
		return Cart{}, err
	}

	cart := Cart{Items: make([]CartLine, 0, len(items)), Total: numeric.FromInt(0)}
	for _, item := range items {
		line := CartLine{ProductID: item.ProductID, Quantity: item.Quantity}
		if product, ok := products[item.ProductID]; ok {
			lineTotal := product.Price.Mul(numeric.FromInt(item.Quantity)).Round(2)
			line.Name, line.UnitPrice, line.LineTotal, line.Available = product.Name, &product.Price, &lineTotal, true
			cart.Total = cart.Total.Add(lineTotal)
		}
		cart.ItemCount += item.Quantity
		cart.Items = append(cart.Items, line)
	}
	cart.Total = cart.Total.Round(2)

	return cart, nil
}

// Add puts quantity units of a product in the cart, adding to the units
// already there.
func (s *CartService) Add(ctx context.Context, userID, productID, quantity int64) error {
	products, err := s.catalog.Products(ctx, []int64{productID})
	if err != nil {
		return err
	}
	if _, ok := products[productID]; !ok {
		return ErrUnknownProduct
	}

	has, err := s.repo.Has(ctx, userID, productID)
	if err != nil {
		return err
	}
	if !has {
		count, err := s.repo.Count(ctx, userID)
		if err != nil {
			return err
		}
		if count >= MaxLines {
			return ErrCartFull
		}
	}

	return s.repo.Add(ctx, userID, productID, quantity, MaxQuantity, date.Now(ctx))
}

// SetQuantity changes how many units of a product are in the cart.
func (s *CartService) SetQuantity(ctx context.Context, userID, productID, quantity int64) error {
	found, err := s.repo.SetQuantity(ctx, userID, productID, quantity, date.Now(ctx))
	if err == nil && !found {
		return ErrNotInCart
	}

	return err
}

// Remove takes a product out of the cart.
func (s *CartService) Remove(ctx context.Context, userID, productID int64) error {
	found, err := s.repo.Remove(ctx, userID, productID)
	if err == nil && !found {
		return ErrNotInCart
	}

	return err
}

// Clear empties the cart.
func (s *CartService) Clear(ctx context.Context, userID int64) error {
	return s.repo.Clear(ctx, userID)
}

// Checkout places an order for everything in the cart and empties it.
// order-service prices the order and reserves the stock, so the cart never
// sends prices. The cart's rows stay locked until the order is placed, so
// two checkouts of the same cart can't place two orders: the second waits,
// then finds the cart empty. When order-service refuses the order, the
// cart is kept as it was.
func (s *CartService) Checkout(ctx context.Context, userID int64, token, address string) (json.RawMessage, error) {
	var order json.RawMessage
	err := db.Transaction(ctx, func(ctx context.Context) error {
		items, err := s.repo.ItemsForUpdate(ctx, userID)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return ErrEmptyCart
		}

		lines := make([]OrderLine, len(items))
		for i, item := range items {
			lines[i] = OrderLine{ProductID: item.ProductID, Quantity: item.Quantity}
		}
		if order, err = s.orders.Place(ctx, token, lines, address); err != nil {
			return err
		}

		return s.repo.Clear(ctx, userID)
	})
	if err != nil && order != nil {
		// The order exists but the cart couldn't be emptied. The order is
		// what matters; the user can clear the cart themselves.
		slog.ErrorContext(ctx, "order placed but the cart was not emptied", "user_id", userID, "error", err)
		return order, nil
	}

	return order, err
}
