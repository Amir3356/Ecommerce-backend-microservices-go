package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"

	"notification-service/migrations"
	"notification-service/routes"
	"notification-service/services"
	"notification-service/utils"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			API:       routes.API,
			APIPrefix: "/api/v1",
			Health:    "/up",
		},

		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Replace(utils.CORS())
		},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,

		Services: laravel.BuildServices(services.New),
	}
}
