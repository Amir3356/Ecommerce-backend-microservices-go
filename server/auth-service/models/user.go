package models

import (
	"time"

	"go.laravel.com/auth/social"
)

// User is an account that can log in, with a password, with Google, or
// both. Profile data lives in user-service.
type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	// Password is nil for accounts created with Google.
	Password *string `json:"-"`
	// Provider and ProviderID name the Google account linked to this user.
	Provider   *social.Provider `json:"provider"`
	ProviderID *string          `json:"-"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
}

// HasPassword reports whether the user can log in with a password.
func (u User) HasPassword() bool {
	return u.Password != nil && *u.Password != ""
}
