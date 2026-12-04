package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/middleware"

	"auth-service/commands"
	"auth-service/migrations"
	"auth-service/routes"
	"auth-service/services"
	"auth-service/utils"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			// Web holds "Continue with Google", which needs a session.
			Web:       routes.Web,
			API:       routes.API,
			APIPrefix: "/api/v1",
			Health:    "/up",
		},

		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Replace(utils.CORS())
			// The web routes encrypt their cookies, but the login cookies
			// are signed JWTs that the other services must be able to read.
			m.Replace(middleware.EncryptCookies{
				Except: []string{utils.AccessTokenCookie, utils.RefreshTokenCookie},
			})
		},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Commands:   []laravel.Command{commands.JWTKeys{}},

		Services: laravel.BuildServices(services.New),
	}
}
