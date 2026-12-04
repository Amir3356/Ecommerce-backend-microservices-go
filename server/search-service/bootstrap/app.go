package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"

	"search-service/commands"
	"search-service/migrations"
	"search-service/models"
	"search-service/routes"
	"search-service/services"
	"search-service/utils"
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
		Commands:   []laravel.Command{commands.Reindex{}},
		// Laravel's search package searches these models' tables.
		Searchable: []any{models.Product{}},

		Services: laravel.BuildServices(services.New),
	}
}
