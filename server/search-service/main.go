package main

import (
	laravel "go.laravel.com"

	"search-service/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
