package services

import (
	"cmp"
	"context"
	"errors"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"auth-service/models"
	"auth-service/utils"
)

// ErrNoVerifiedEmail means Google didn't confirm the user owns their
// email address, so we can't create or link an account for it.
var ErrNoVerifiedEmail = errors.New("google did not confirm this email address")

// SocialLogin is the result of logging in with Google.
type SocialLogin struct {
	User   models.User
	Tokens TokenPair
	// Created is true when this login created the account.
	Created bool
}

// LoginWithGoogle finds or creates the user for a Google profile and
// issues them tokens, exactly as a password login does.
//
//   - A returning user is found by their Google account ID, which never
//     changes, never by email alone.
//   - A new email gets a new account with no password, its email marked
//     verified because Google verified it.
//   - An existing password account with the same email is linked to the
//     Google account. If its email was never verified, its password is
//     removed first: otherwise someone could register with another
//     person's email and keep using their own password after the real
//     owner signs in with Google.
func (s *AuthService) LoginWithGoogle(ctx context.Context, profile *social.Profile) (SocialLogin, error) {
	user, created, err := s.findOrCreateSocialUser(ctx, profile)
	if err != nil {
		return SocialLogin{}, err
	}

	tokens, err := s.Tokens.Issue(ctx, user)
	if err != nil {
		return SocialLogin{}, err
	}

	return SocialLogin{User: user, Tokens: tokens, Created: created}, nil
}

func (s *AuthService) findOrCreateSocialUser(ctx context.Context, profile *social.Profile) (models.User, bool, error) {
	linked, err := s.users.FindByProvider(ctx, profile.Provider, profile.ID)
	if err == nil {
		return linked, false, nil
	}
	if !db.IsNotFound(err) {
		return models.User{}, false, err
	}

	email := utils.NormalizeEmail(profile.VerifiedEmail())
	if email == "" {
		return models.User{}, false, ErrNoVerifiedEmail
	}

	user, err := s.users.FindByEmail(ctx, email)
	if db.IsNotFound(err) {
		now := date.Now(ctx)
		user = models.User{
			Name:            cmp.Or(profile.Name, email),
			Email:           email,
			EmailVerifiedAt: &now,
			Provider:        &profile.Provider,
			ProviderID:      &profile.ID,
		}
		if err := s.users.Create(ctx, &user); err != nil {
			return models.User{}, false, err
		}

		return user, true, nil
	}
	if err != nil {
		return models.User{}, false, err
	}

	if user.EmailVerifiedAt == nil {
		values := db.Values{"password": nil, "email_verified_at": date.Now(ctx)}
		if err := s.users.Update(ctx, &user, values); err != nil {
			return models.User{}, false, err
		}
		// Also log out every session started with the old password.
		if err := s.Tokens.RevokeAll(ctx, user.ID); err != nil {
			return models.User{}, false, err
		}
	}
	if user.Provider == nil {
		values := db.Values{"provider": profile.Provider, "provider_id": profile.ID}
		if err := s.users.Update(ctx, &user, values); err != nil {
			return models.User{}, false, err
		}
	}

	return user, false, nil
}
