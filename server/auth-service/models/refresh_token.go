package models

import "time"

// RefreshToken lets a client get a new access token without logging in
// again. Only the SHA-256 of the token is stored, so a leaked database
// doesn't leak working tokens. Each one is used once: refreshing deletes
// it and issues a new one.
type RefreshToken struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	TokenHash string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
