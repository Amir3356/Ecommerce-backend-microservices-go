package middleware

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/web"

	"payment-service/services"
	"payment-service/utils"
)

// Identity is the logged-in user, as their access token describes them.
type Identity struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	// Token is the caller's access token, for calls made on their behalf.
	Token string `json:"-"`
}

type identityKey struct{}

// Authenticate checks the request's access token (a JWT that auth-service
// signed) with JWT_PUBLIC_KEY, without calling auth-service. The token comes
// from "Authorization: Bearer <token>" or the access_token cookie. When it
// is valid, the caller's Identity goes on the request; otherwise the
// request gets 401, and the client should call POST /api/v1/auth/refresh.
type Authenticate struct{}

func (Authenticate) Handle(r *web.Request, next web.Next) *web.Response {
	token := utils.AccessTokenFrom(r)
	if token == "" {
		return web.Abort(http.StatusUnauthorized)
	}

	claims, err := services.From(r).JWT.Verify(token)
	if errors.Is(err, utils.ErrJWTNotConfigured) {
		return web.Fail(err)
	}
	if err != nil {
		return web.Abort(http.StatusUnauthorized)
	}

	identity := Identity{ID: claims.UserID(), Name: claims.Name, Email: claims.Email, Token: token}
	ctx := context.WithValue(r.Context(), identityKey{}, identity)

	return next(r.WithContext(ctx))
}

// CurrentUser returns the Identity that Authenticate stored on the request.
func CurrentUser(ctx context.Context) (Identity, bool) {
	identity, ok := ctx.Value(identityKey{}).(Identity)

	return identity, ok
}
