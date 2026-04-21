package repository

import (
	"context"

	"saas-boilerplate/internal/model"
)

// SignupPaymentRepository stores pending and paid registration charges.
type SignupPaymentRepository interface {
	Create(ctx context.Context, p *model.SignupPayment) error
	FindByExternalID(ctx context.Context, externalID string) (*model.SignupPayment, error)
	FindByGatewayChargeID(ctx context.Context, chargeID string) (*model.SignupPayment, error)
	UpdateGatewayStatus(ctx context.Context, externalID, gatewayStatus string, metadataJSON string) error
	MarkPaid(ctx context.Context, externalID string, paidAtUnix int64) error
	AttachUser(ctx context.Context, externalID string, userID int64) error
}
