package controller

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"auth-service/models"
	"auth-service/services"
	"auth-service/utils"
)

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *RegisterRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), rule.Unique("users", "email")),
		rule.Field(&f.Password, rule.Required, rule.Password),
	)
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *LoginRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// RefreshRequest carries the refresh token for clients that don't use
// cookies. Browsers send it in the refresh_token cookie instead.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (f *RefreshRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RefreshToken, rule.Max(255)),
	)
}

// Register creates an account: POST /api/v1/auth/register.
func Register(r *web.Request) *web.Response {
	form, err := r.Validate[RegisterRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user, tokens, err := services.From(r).Auth.Register(r, form.Name, form.Email, form.Password)
	if db.IsUniqueViolation(err) {
		return utils.Message(http.StatusConflict, "That email is already registered.")
	}
	if err != nil {
		return web.Fail(err)
	}

	sendWelcome(r, user)

	return withTokenCookies(r, web.Created(newTokenResponse(r, user, tokens)), tokens)
}

// Login exchanges an email and password for tokens: POST /api/v1/auth/login.
func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user, tokens, err := services.From(r).Auth.Login(r, form.Email, form.Password)
	if errors.Is(err, services.ErrInvalidCredentials) {
		return utils.Message(http.StatusUnauthorized, err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return withTokenCookies(r, web.JSON(newTokenResponse(r, user, tokens)), tokens)
}

// Refresh swaps a refresh token for a new access token and refresh token:
// POST /api/v1/auth/refresh. Clients call it when a request answers 401
// because the access token expired.
func Refresh(r *web.Request) *web.Response {
	user, tokens, err := services.From(r).Auth.Refresh(r, refreshTokenFrom(r))
	if errors.Is(err, services.ErrInvalidRefreshToken) {
		return withoutTokenCookies(r, utils.Message(http.StatusUnauthorized, "Your session has expired. Please log in again."))
	}
	if err != nil {
		return web.Fail(err)
	}

	return withTokenCookies(r, web.JSON(newTokenResponse(r, user, tokens)), tokens)
}

// Me returns the access token's owner: GET /api/v1/auth/me.
func Me(r *web.Request) *web.Response {
	return web.JSON(r.User[models.User]())
}

// Logout revokes the refresh token and deletes the login cookies:
// POST /api/v1/auth/logout. The access token stops working when it
// expires, after JWT_ACCESS_TOKEN_EXPIRE_MINUTES at most.
func Logout(r *web.Request) *web.Response {
	if err := services.From(r).Auth.Logout(r, refreshTokenFrom(r)); err != nil {
		return web.Fail(err)
	}

	return withoutTokenCookies(r, web.NoContent())
}

// refreshTokenFrom reads the refresh token from the JSON body
// {"refresh_token": "..."}, or else from the refresh_token cookie. A token
// the client sends on purpose wins over the one the browser attaches. It
// returns "" when there is neither, which refreshes and revokes nothing.
func refreshTokenFrom(r *web.Request) string {
	if form, err := r.Validate[RefreshRequest](); err == nil && form.RefreshToken != "" {
		return form.RefreshToken
	}

	return r.CookieValue(utils.RefreshTokenCookie)
}

// sendWelcome emails a new user after the response is sent, so a
// notification problem never fails the signup.
func sendWelcome(r *web.Request, user models.User) {
	r.Background(func(ctx context.Context) error {
		return services.From(ctx).Notifications.Send(ctx, services.Notification{
			UserID:  user.ID,
			Email:   user.Email,
			Name:    user.Name,
			Type:    "welcome",
			Subject: "Welcome to the shop",
			Message: "Hi " + user.Name + ", your account is ready. Happy shopping!",
		})
	})
}
