// Package commands holds auth-service's own console commands.
package commands

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"

	"go.laravel.com/console"
)

// JWTKeys prints a new key pair for signing access tokens, ready to paste
// into server/.env:
//
//	go run . jwt:keys
//	docker compose run --rm auth-service jwt:keys
type JWTKeys struct{}

func (JWTKeys) Name() string { return "jwt:keys" }

func (JWTKeys) Description() string {
	return "Print a new JWT_PRIVATE_KEY and JWT_PUBLIC_KEY for server/.env"
}

func (JWTKeys) Run(ctx context.Context, c *console.Console) error {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}

	c.Line("JWT_PRIVATE_KEY=" + hex.EncodeToString(private.Seed()))
	c.Line("JWT_PUBLIC_KEY=" + hex.EncodeToString(public))

	return nil
}
