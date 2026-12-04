package main

import (
	laravel "go.laravel.com"

	"inventory-service/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
