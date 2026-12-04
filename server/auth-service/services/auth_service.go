package services

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/hash"

	"auth-service/models"
	"auth-service/repository"
	"auth-service/utils"
)

// ErrInvalidCredentials is returned when the email or password is wrong.
var ErrInvalidCredentials = errors.New("invalid email or password")

// AuthService registers users, checks passwords and hands out tokens.
type AuthService struct {
	users  *repository.UserRepository
	Tokens *TokenService
}

func NewAuthService(users *repository.UserRepository, tokens *TokenService) *AuthService {
	return &AuthService{users: users, Tokens: tokens}
}

// Register creates the account and logs it in.
func (s *AuthService) Register(ctx context.Context, name, email, password string) (models.User, TokenPair, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, TokenPair{}, err
	}

	user := models.User{Name: name, Email: utils.NormalizeEmail(email), Password: &hashed}
	if err := s.users.Create(ctx, &user); err != nil {
		return models.User{}, TokenPair{}, err
	}

	tokens, err := s.Tokens.Issue(ctx, user)

	return user, tokens, err
}

// Login checks the password and issues a new pair of tokens.
func (s *AuthService) Login(ctx context.Context, email, password string) (models.User, TokenPair, error) {
	user, err := s.users.FindByEmail(ctx, utils.NormalizeEmail(email))
	if db.IsNotFound(err) {
		return models.User{}, TokenPair{}, ErrInvalidCredentials
	}
	if err != nil {
		return models.User{}, TokenPair{}, err
	}
	// Accounts created with Google have no password to check.
	if !user.HasPassword() || !hash.Check(password, *user.Password) {
		return models.User{}, TokenPair{}, ErrInvalidCredentials
	}

	tokens, err := s.Tokens.Issue(ctx, user)

	return user, tokens, err
}

// Refresh swaps a refresh token for a new pair of tokens. The old refresh
// token stops working, so each one can be used only once.
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (models.User, TokenPair, error) {
	var user models.User
	var tokens TokenPair
	err := db.Transaction(ctx, func(ctx context.Context) error {
		userID, err := s.Tokens.consume(ctx, refreshToken)
		if err != nil {
			return err
		}

		user, err = s.users.FindByID(ctx, userID)
		if db.IsNotFound(err) {
			return ErrInvalidRefreshToken
		}
		if err != nil {
			return err
		}

		tokens, err = s.Tokens.Issue(ctx, user)

		return err
	})

	return user, tokens, err
}

// Logout revokes the refresh token. The access token, a JWT, can't be
// revoked: it stops working when it expires.
func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	return s.Tokens.Revoke(ctx, refreshToken)
}

// UserForAccessToken returns the user an access token belongs to, or nil
// when the token is invalid or expired or its user no longer exists.
func (s *AuthService) UserForAccessToken(ctx context.Context, token string) (*models.User, error) {
	claims, err := s.Tokens.Verifier.Verify(token)
	if errors.Is(err, utils.ErrJWTNotConfigured) {
		return nil, err
	}
	if err != nil {
		return nil, nil
	}

	user, err := s.users.FindByID(ctx, claims.UserID())
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}
