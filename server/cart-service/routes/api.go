package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"cart-service/controller"
	"cart-service/middleware"
)

// API routes answer under /api/v1 (see bootstrap/app.go). Every cart
// route needs a logged-in user, and each user sees only their own cart.
func API(route *routing.Router, cfg *config.Config) {
	route.Middleware(middleware.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/cart", controller.Show)
		route.Delete("/cart", controller.Clear)
		route.Post("/cart/items", controller.AddToCart)
		route.Put("/cart/items/{product_id}", controller.UpdateItem)
		route.Delete("/cart/items/{product_id}", controller.RemoveItem)
		route.Post("/cart/checkout", controller.CheckoutCart)
	})
}
