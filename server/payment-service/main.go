package main

import (
	laravel "go.laravel.com"

	"payment-service/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
