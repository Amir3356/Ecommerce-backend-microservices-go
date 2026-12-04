package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// RefreshTokenCookie is the HttpOnly cookie that carries the refresh
// token in browsers. Browsers send it only to /api/v1/auth.
const RefreshTokenCookie = "refresh_token"

// NewToken returns a random 64-character token.
func NewToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	return hex.EncodeToString(raw), nil
}

// HashToken returns the SHA-256 of a token, which is what the database
// stores, so a leaked database doesn't leak working tokens.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

// NormalizeEmail lowercases and trims an email so lookups match.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
