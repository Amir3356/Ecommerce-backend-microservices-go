package main

import (
	laravel "go.laravel.com"

	"cart-service/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
