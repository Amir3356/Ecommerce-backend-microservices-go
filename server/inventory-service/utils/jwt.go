package utils

import (
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

// AccessTokenCookie is the HttpOnly cookie that carries the access token
// in browsers. API clients send the same token as "Authorization: Bearer".
const AccessTokenCookie = "access_token"

// ErrJWTNotConfigured means JWT_PUBLIC_KEY is missing or invalid, so no
// token can be checked.
var ErrJWTNotConfigured = errors.New("JWT_PUBLIC_KEY is missing or invalid; set it in server/.env")

// Claims are what an access token says about its user. The user's id is
// the standard "sub" claim.
type Claims struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	jwt.RegisteredClaims
}

// UserID returns the user's id from the token's subject, or 0.
func (c *Claims) UserID() int64 {
	id, _ := strconv.ParseInt(c.Subject, 10, 64)

	return id
}

// JWTVerifier checks access tokens that auth-service signed. It holds only
// the public key, which can check signatures but not make them.
type JWTVerifier struct {
	key    ed25519.PublicKey
	parser *jwt.Parser
}

// NewJWTVerifier reads JWT_PUBLIC_KEY and JWT_ISSUER from server/.env.
func NewJWTVerifier(env *config.Env) *JWTVerifier {
	var key ed25519.PublicKey
	if text := RequiredEnv(env, "JWT_PUBLIC_KEY"); text != "" {
		var err error
		if key, err = ParsePublicKey(text); err != nil {
			slog.Warn("JWT_PUBLIC_KEY is invalid: " + err.Error())
		}
	}

	return NewJWTVerifierFor(key, RequiredEnv(env, "JWT_ISSUER"))
}

// NewJWTVerifierFor checks tokens signed with key's private half by issuer.
func NewJWTVerifierFor(key ed25519.PublicKey, issuer string) *JWTVerifier {
	return &JWTVerifier{key: key, parser: jwt.NewParser(
		// Only EdDSA: a token claiming "none" or another algorithm is refused.
		jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		// Allows for small clock differences between containers.
		jwt.WithLeeway(30*time.Second),
	)}
}

// Verify returns the token's claims, or an error when the token is forged,
// expired, malformed or from another issuer.
func (v *JWTVerifier) Verify(token string) (*Claims, error) {
	if v.key == nil {
		return nil, ErrJWTNotConfigured
	}

	claims := &Claims{}
	_, err := v.parser.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) {
		return v.key, nil
	})
	if err != nil {
		return nil, err
	}
	if claims.UserID() <= 0 {
		return nil, errors.New("access token names no user")
	}

	return claims, nil
}

// AccessTokenFrom returns the request's access token: from the
// "Authorization: Bearer" header, or else from the access_token cookie.
func AccessTokenFrom(r *web.Request) string {
	if token := r.BearerToken(); token != "" {
		return token
	}

	return r.CookieValue(AccessTokenCookie)
}

// ParsePublicKey reads a hex-encoded Ed25519 public key (64 characters).
func ParsePublicKey(text string) (ed25519.PublicKey, error) {
	raw, err := hex.DecodeString(strings.TrimSpace(text))
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("want %d hex characters", 2*ed25519.PublicKeySize)
	}

	return ed25519.PublicKey(raw), nil
}
