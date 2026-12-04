package main

import (
	laravel "go.laravel.com"

	"notification-service/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
