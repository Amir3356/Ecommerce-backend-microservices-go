package services

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"auth-service/models"
	"auth-service/repository"
	"auth-service/utils"
)

// ErrInvalidRefreshToken is returned for a refresh token that is unknown,
// already used, revoked or expired.
var ErrInvalidRefreshToken = errors.New("the refresh token is invalid or has expired")

var errNoSigningKey = errors.New("JWT_PRIVATE_KEY is missing or invalid; set it in server/.env")

// TokenSettings come from server/.env.
type TokenSettings struct {
	// AccessTTL is how long an access token (the JWT) works:
	// JWT_ACCESS_TOKEN_EXPIRE_MINUTES.
	AccessTTL time.Duration
	// RefreshTTL is how long a refresh token works, which is how long a
	// user stays logged in without using the app:
	// JWT_REFRESH_TOKEN_EXPIRE_DAYS.
	RefreshTTL time.Duration
	// CookieSecure makes browsers send the login cookies over HTTPS only:
	// JWT_COOKIE_SECURE. Turn it on in production.
	CookieSecure bool
}

// TokenPair is what a login hands out.
type TokenPair struct {
	// AccessToken is a JWT signed with JWT_PRIVATE_KEY. Every service
	// checks it with JWT_PUBLIC_KEY, without calling auth-service.
	AccessToken string
	// RefreshToken is a random string that gets a new pair from
	// POST /auth/refresh. Only its hash is stored.
	RefreshToken string
}

// TokenService signs access tokens and issues, rotates and revokes
// refresh tokens.
type TokenService struct {
	key      ed25519.PrivateKey
	issuer   string
	Settings TokenSettings
	// Verifier checks access tokens, as every other service does.
	Verifier *utils.JWTVerifier
	refresh  *repository.RefreshTokenRepository
}

// NewTokenService reads the JWT settings from server/.env.
func NewTokenService(env *config.Env) *TokenService {
	issuer := utils.RequiredEnv(env, "JWT_ISSUER")

	var key ed25519.PrivateKey
	var public ed25519.PublicKey
	if text := utils.RequiredEnv(env, "JWT_PRIVATE_KEY"); text != "" {
		var err error
		if key, err = parsePrivateKey(text); err != nil {
			slog.Warn("JWT_PRIVATE_KEY is invalid: " + err.Error())
		} else {
			public = key.Public().(ed25519.PublicKey)
		}
	}
	// The other services check tokens with JWT_PUBLIC_KEY, so a public key
	// from another pair would make them refuse every login.
	if public != nil {
		configured, err := utils.ParsePublicKey(env.String("JWT_PUBLIC_KEY", ""))
		if err != nil || !configured.Equal(public) {
			slog.Warn("JWT_PUBLIC_KEY is not the public half of JWT_PRIVATE_KEY, so the other services will refuse every token; make both from one openssl key, as server/.env.example shows")
		}
	}

	return &TokenService{
		key:    key,
		issuer: issuer,
		Settings: TokenSettings{
			AccessTTL:    positive(env, "JWT_ACCESS_TOKEN_EXPIRE_MINUTES", 15, time.Minute),
			RefreshTTL:   positive(env, "JWT_REFRESH_TOKEN_EXPIRE_DAYS", 30, 24*time.Hour),
			CookieSecure: env.Bool("JWT_COOKIE_SECURE", false),
		},
		Verifier: utils.NewJWTVerifierFor(public, issuer),
		refresh:  repository.NewRefreshTokenRepository(),
	}
}

// Issue signs a new access token for the user and stores a new refresh
// token for them.
func (s *TokenService) Issue(ctx context.Context, user models.User) (TokenPair, error) {
	if s.key == nil {
		return TokenPair{}, errNoSigningKey
	}
	now := date.Now(ctx)

	id, err := utils.NewToken()
	if err != nil {
		return TokenPair{}, err
	}
	claims := utils.Claims{
		Name:  user.Name,
		Email: user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,
			Subject:   strconv.FormatInt(user.ID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.Settings.AccessTTL)),
			ID:        id[:32],
		},
	}
	access, err := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims).SignedString(s.key)
	if err != nil {
		return TokenPair{}, err
	}

	refresh, err := utils.NewToken()
	if err != nil {
		return TokenPair{}, err
	}
	if err := s.refresh.DeleteExpiredForUser(ctx, user.ID, now); err != nil {
		return TokenPair{}, err
	}
	err = s.refresh.Create(ctx, &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: utils.HashToken(refresh),
		ExpiresAt: now.Add(s.Settings.RefreshTTL),
	})
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

// consume uses up a refresh token and returns its user's id. Run it in a
// transaction with the Issue that replaces it.
func (s *TokenService) consume(ctx context.Context, refreshToken string) (int64, error) {
	if refreshToken == "" {
		return 0, ErrInvalidRefreshToken
	}

	stored, err := s.refresh.FindUnexpiredForUpdate(ctx, utils.HashToken(refreshToken), date.Now(ctx))
	if db.IsNotFound(err) {
		return 0, ErrInvalidRefreshToken
	}
	if err != nil {
		return 0, err
	}
	if err := s.refresh.Delete(ctx, &stored); err != nil {
		return 0, err
	}

	return stored.UserID, nil
}

// Revoke deletes one refresh token, so it can't be used again.
func (s *TokenService) Revoke(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}

	return s.refresh.DeleteByHash(ctx, utils.HashToken(refreshToken))
}

// RevokeAll logs the user out everywhere: none of their refresh tokens
// work any more. Access tokens already handed out work until they expire.
func (s *TokenService) RevokeAll(ctx context.Context, userID int64) error {
	return s.refresh.DeleteForUser(ctx, userID)
}

// parsePrivateKey reads a hex-encoded Ed25519 seed (64 characters), the
// format server/.env.example shows how to make.
func parsePrivateKey(text string) (ed25519.PrivateKey, error) {
	seed, err := hex.DecodeString(strings.TrimSpace(text))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("want 64 hex characters; see server/.env.example for how to make the keys")
	}

	return ed25519.NewKeyFromSeed(seed), nil
}

// positive reads a whole number of units from name, warning and using
// fallback when it isn't above zero.
func positive(env *config.Env, name string, fallback int, unit time.Duration) time.Duration {
	n := env.Int(name, fallback)
	if n <= 0 {
		slog.Warn(name + " must be above zero; using " + strconv.Itoa(fallback))
		n = fallback
	}

	return time.Duration(n) * unit
}
