package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"saas-boilerplate/internal/model"
	"saas-boilerplate/internal/repository"
)

type signupPaymentRepo struct{ pool *pgxpool.Pool }

// NewSignupPaymentRepository creates a Postgres-backed SignupPaymentRepository.
func NewSignupPaymentRepository(pool *pgxpool.Pool) repository.SignupPaymentRepository {
	return &signupPaymentRepo{pool: pool}
}

func (r *signupPaymentRepo) Create(ctx context.Context, p *model.SignupPayment) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO signup_payments (
			external_id, email, name, password_hash,
			gateway, gateway_charge_id, gateway_status,
			amount_cents, payment_method, pix_br_code, pix_br_code_base64,
			checkout_url, expires_at, metadata_json
		) VALUES (
			$1,$2,$3,$4,
			$5,$6,$7,
			$8,$9,$10,$11,
			$12,$13,$14::jsonb
		)
		RETURNING id, created_at, updated_at`,
		p.ExternalID, p.Email, p.Name, p.PasswordHash,
		p.Gateway, p.GatewayChargeID, p.GatewayStatus,
		p.AmountCents, p.PaymentMethod, p.PixBRCode, p.PixBRCodeBase64,
		p.CheckoutURL, p.ExpiresAt, p.MetadataJSON,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *signupPaymentRepo) FindByExternalID(ctx context.Context, externalID string) (*model.SignupPayment, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, external_id, email, name, password_hash,
		       gateway, gateway_charge_id, gateway_status,
		       amount_cents, payment_method, pix_br_code, pix_br_code_base64,
		       checkout_url, expires_at, paid_at, user_id,
		       metadata_json::text, created_at, updated_at
		  FROM signup_payments
		 WHERE external_id = $1`, externalID)
	return scanSignupPayment(row)
}

func (r *signupPaymentRepo) FindByGatewayChargeID(ctx context.Context, chargeID string) (*model.SignupPayment, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, external_id, email, name, password_hash,
		       gateway, gateway_charge_id, gateway_status,
		       amount_cents, payment_method, pix_br_code, pix_br_code_base64,
		       checkout_url, expires_at, paid_at, user_id,
		       metadata_json::text, created_at, updated_at
		  FROM signup_payments
		 WHERE gateway_charge_id = $1`, chargeID)
	return scanSignupPayment(row)
}

func (r *signupPaymentRepo) UpdateGatewayStatus(ctx context.Context, externalID, gatewayStatus string, metadataJSON string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE signup_payments
		    SET gateway_status = $2,
		        metadata_json = $3::jsonb,
		        updated_at = NOW()
		  WHERE external_id = $1`,
		externalID, gatewayStatus, metadataJSON)
	return err
}

func (r *signupPaymentRepo) MarkPaid(ctx context.Context, externalID string, paidAtUnix int64) error {
	paidAt := time.Unix(paidAtUnix, 0).UTC()
	_, err := r.pool.Exec(ctx,
		`UPDATE signup_payments
		    SET gateway_status = 'PAID',
		        paid_at = $2,
		        updated_at = NOW()
		  WHERE external_id = $1`,
		externalID, paidAt)
	return err
}

func (r *signupPaymentRepo) AttachUser(ctx context.Context, externalID string, userID int64) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE signup_payments
		    SET user_id = $2,
		        updated_at = NOW()
		  WHERE external_id = $1`,
		externalID, userID)
	return err
}

func scanSignupPayment(row pgx.Row) (*model.SignupPayment, error) {
	var p model.SignupPayment
	err := row.Scan(
		&p.ID, &p.ExternalID, &p.Email, &p.Name, &p.PasswordHash,
		&p.Gateway, &p.GatewayChargeID, &p.GatewayStatus,
		&p.AmountCents, &p.PaymentMethod, &p.PixBRCode, &p.PixBRCodeBase64,
		&p.CheckoutURL, &p.ExpiresAt, &p.PaidAt, &p.UserID,
		&p.MetadataJSON, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}
