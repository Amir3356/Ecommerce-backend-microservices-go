package main

import (
	laravel "go.laravel.com"

	"category-service/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
