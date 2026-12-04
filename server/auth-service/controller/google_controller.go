package controller

import (
	"errors"
	"net/http"
	"net/url"

	"go.laravel.com/auth/social"
	"go.laravel.com/web"

	"auth-service/services"
	"auth-service/utils"
)

// GoogleRedirect starts "Continue with Google":
// GET /api/v1/auth/google/redirect sends the browser to Google's account chooser.
func GoogleRedirect(r *web.Request) *web.Response {
	return social.RedirectWith(r, social.Google, social.Options{
		Params: url.Values{"prompt": {"select_account"}},
	})
}

// GoogleCallback is where Google sends the browser back:
// GET /api/v1/auth/google/callback. It registers or logs in the user and
// sets the same login cookies as POST /auth/login.
func GoogleCallback(r *web.Request) *web.Response {
	frontend := services.From(r).Google.FrontendURL

	profile, err := social.User(r, social.Google)
	if err != nil {
		return googleFailed(frontend, err)
	}

	login, err := services.From(r).Auth.LoginWithGoogle(r, profile)
	if errors.Is(err, services.ErrNoVerifiedEmail) {
		return googleFailed(frontend, err)
	}
	if err != nil {
		return web.Fail(err)
	}

	if login.Created {
		sendWelcome(r, login.User)
	}

	if frontend == "" {
		return withTokenCookies(r, web.JSON(newTokenResponse(r, login.User, login.Tokens)), login.Tokens)
	}

	// The tokens travel only in the HttpOnly cookies, never in the URL.
	// The frontend is now logged in and can call GET /api/v1/auth/me.
	return withTokenCookies(r, web.Redirect(frontend), login.Tokens)
}

// googleFailed tells the frontend why the login didn't work, as
// "#error=<code>", or answers with JSON when there is no frontend.
func googleFailed(frontend string, err error) *web.Response {
	code, status, message := "login_failed", http.StatusBadGateway, "Google login failed. Please try again."
	var providerErr *social.ProviderError
	switch {
	case errors.Is(err, social.ErrDenied):
		code, status, message = "access_denied", http.StatusForbidden, "The Google login was cancelled."
	case errors.Is(err, social.ErrInvalidState):
		code, status, message = "expired", http.StatusForbidden, "The login has expired. Please try again."
	case errors.Is(err, services.ErrNoVerifiedEmail):
		code, status, message = "unverified_email", http.StatusForbidden, "Google couldn't confirm your email address."
	case errors.As(err, &providerErr):
		// Laravel logs the provider's reason when we pass it to web.Fail.
		if frontend == "" {
			return web.Fail(err)
		}
	default:
		return web.Fail(err)
	}

	if frontend == "" {
		return utils.Message(status, message)
	}

	return web.Redirect(frontend + "#" + url.Values{"error": {code}}.Encode())
}
