package model

import "time"

// SignupPayment tracks paid registration attempts before account activation.
type SignupPayment struct {
	ID              int64
	ExternalID      string
	Email           string
	Name            string
	PasswordHash    string
	Gateway         string
	GatewayChargeID string
	GatewayStatus   string
	AmountCents     int64
	PaymentMethod   string
	PixBRCode       string
	PixBRCodeBase64 string
	CheckoutURL     string
	ExpiresAt       *time.Time
	PaidAt          *time.Time
	UserID          *int64
	MetadataJSON    string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
