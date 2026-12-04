package controller

import (
	"net/http"
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/web"

	"auth-service/models"
	"auth-service/services"
	"auth-service/utils"
)

// refreshCookiePath limits the refresh cookie to auth-service's routes, so
// browsers don't send it with every request to the other services.
const refreshCookiePath = "/api/v1/auth"

// tokenResponse is what register, login, refresh and the Google callback
// answer with. Browsers can ignore the tokens in it, because the same
// tokens are set as HttpOnly cookies. Mobile apps and API clients store
// them and send "Authorization: Bearer <access_token>".
type tokenResponse struct {
	User        models.User `json:"user"`
	AccessToken string      `json:"access_token"`
	TokenType   string      `json:"token_type"`
	// ExpiresIn is how many seconds the access token works.
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	// RefreshExpiresIn is how many seconds the refresh token works.
	RefreshExpiresIn int64 `json:"refresh_expires_in"`
}

func newTokenResponse(r *web.Request, user models.User, tokens services.TokenPair) tokenResponse {
	settings := services.From(r).Auth.Tokens.Settings

	return tokenResponse{
		User:             user,
		AccessToken:      tokens.AccessToken,
		TokenType:        "Bearer",
		ExpiresIn:        int64(settings.AccessTTL / time.Second),
		RefreshToken:     tokens.RefreshToken,
		RefreshExpiresIn: int64(settings.RefreshTTL / time.Second),
	}
}

// withTokenCookies sets the login cookies on res. Both are HttpOnly, so
// page scripts can't read them, and SameSite=Lax, so other sites can't
// make the browser send them with a form post.
func withTokenCookies(r *web.Request, res *web.Response, tokens services.TokenPair) *web.Response {
	settings := services.From(r).Auth.Tokens.Settings

	return res.
		WithCookie(loginCookie(utils.AccessTokenCookie, tokens.AccessToken, "/", settings.AccessTTL, settings.CookieSecure)).
		WithCookie(loginCookie(utils.RefreshTokenCookie, tokens.RefreshToken, refreshCookiePath, settings.RefreshTTL, settings.CookieSecure))
}

// withoutTokenCookies tells the browser to delete the login cookies.
func withoutTokenCookies(r *web.Request, res *web.Response) *web.Response {
	secure := services.From(r).Auth.Tokens.Settings.CookieSecure

	return res.
		WithCookie(loginCookie(utils.AccessTokenCookie, "", "/", -1, secure)).
		WithCookie(loginCookie(utils.RefreshTokenCookie, "", refreshCookiePath, -1, secure))
}

// loginCookie builds one login cookie; a negative lifetime deletes it.
func loginCookie(name, value, path string, lifetime time.Duration, secure bool) *http.Cookie {
	c := cookie.New(name, value, lifetime)
	if lifetime < 0 {
		c = cookie.Forget(name)
	}
	c.Path = path
	c.SameSite = http.SameSiteLaxMode
	c.Secure = secure

	return c
}
