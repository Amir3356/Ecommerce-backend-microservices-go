package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"auth-service/models"
	"auth-service/services"
	"auth-service/utils"
)

// Authenticate lets a request through only with a valid access token (a
// JWT), sent as "Authorization: Bearer <token>" or in the access_token
// cookie, and answers 401 otherwise. Handlers behind it read the user with
// r.User[models.User]().
var Authenticate = auth.Via(userFromToken)

func userFromToken(r *web.Request) (*models.User, error) {
	token := utils.AccessTokenFrom(r)
	if token == "" {
		return nil, nil
	}

	return services.From(r).Auth.UserForAccessToken(r, token)
}
