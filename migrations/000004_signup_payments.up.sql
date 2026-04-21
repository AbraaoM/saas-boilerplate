-- Migration: 000004_signup_payments
-- Direction: UP

CREATE TABLE IF NOT EXISTS signup_payments (
  id                   BIGSERIAL PRIMARY KEY,
  external_id          TEXT NOT NULL UNIQUE,
  email                TEXT NOT NULL,
  name                 TEXT NOT NULL,
  password_hash        TEXT NOT NULL,
  gateway              TEXT NOT NULL DEFAULT 'abacatepay',
  gateway_charge_id    TEXT UNIQUE,
  gateway_status       TEXT NOT NULL DEFAULT 'PENDING',
  amount_cents         BIGINT NOT NULL,
  payment_method       TEXT NOT NULL DEFAULT 'PIX_QRCODE',
  pix_br_code          TEXT NOT NULL DEFAULT '',
  pix_br_code_base64   TEXT NOT NULL DEFAULT '',
  checkout_url         TEXT NOT NULL DEFAULT '',
  expires_at           TIMESTAMPTZ,
  paid_at              TIMESTAMPTZ,
  user_id              BIGINT REFERENCES users(id) ON DELETE SET NULL,
  metadata_json        JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_signup_payments_email ON signup_payments (email);
CREATE INDEX IF NOT EXISTS idx_signup_payments_gateway_charge_id ON signup_payments (gateway_charge_id);
CREATE INDEX IF NOT EXISTS idx_signup_payments_gateway_status ON signup_payments (gateway_status);
