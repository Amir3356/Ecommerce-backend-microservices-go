package main

import (
	laravel "go.laravel.com"

	"order-service/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
