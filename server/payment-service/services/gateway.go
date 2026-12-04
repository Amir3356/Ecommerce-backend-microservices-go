package services

import (
	"context"

	"payment-service/models"
	"payment-service/utils"
)

// Gateway charges money through a payment provider. Swap FakeGateway for
// a real provider (Stripe, PayPal, …) that implements this interface.
type Gateway interface {
	// Charge takes the payment's amount and returns the provider's reference.
	Charge(ctx context.Context, payment models.Payment) (reference string, err error)
}

// FakeGateway approves every charge. For development only.
type FakeGateway struct{}

func (FakeGateway) Charge(ctx context.Context, payment models.Payment) (string, error) {
	ref, err := utils.RandomHex(8)
	if err != nil {
		return "", err
	}

	return "fake_" + ref, nil
}
