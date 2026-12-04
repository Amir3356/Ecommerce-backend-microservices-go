package main

import (
	laravel "go.laravel.com"

	"auth-service/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
