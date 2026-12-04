package main

import (
	laravel "go.laravel.com"

	"product-service/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
