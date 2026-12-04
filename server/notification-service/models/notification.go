package models

import "time"

// Notification types.
const (
	TypeWelcome         = "welcome"
	TypeOrderPlaced     = "order_placed"
	TypeOrderCancelled  = "order_cancelled"
	TypePaymentReceived = "payment_received"
)

// Delivery statuses.
const (
	StatusPending = "pending"
	StatusSent    = "sent"
	StatusFailed  = "failed"
)

// Notification is one message sent to a user, kept so they can read it
// again in the app.
type Notification struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	Type      string     `json:"type"`
	Channel   string     `json:"channel"`
	Recipient string     `json:"recipient"`
	Subject   string     `json:"subject"`
	Message   string     `json:"message"`
	Status    string     `json:"status" db:",default"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
