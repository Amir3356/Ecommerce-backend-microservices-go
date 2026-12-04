package main

import (
	laravel "go.laravel.com"

	"user-service/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
