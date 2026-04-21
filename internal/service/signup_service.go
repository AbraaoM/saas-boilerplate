package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"saas-boilerplate/internal/model"
	"saas-boilerplate/internal/repository"
)

// SignupService orchestrates paid registration flow.
type SignupService struct {
	Users          repository.UserRepository
	Roles          repository.RoleRepository
	SignupPayments repository.SignupPaymentRepository
	Gateway        *AbacatePayClient
	SignupFeeCents int64
	DefaultRole    string
}

// StartInput holds public sign-up form values.
type StartInput struct {
	Email    string
	Name     string
	Password string
}

func (s *SignupService) Start(ctx context.Context, in StartInput) (*model.SignupPayment, error) {
	if in.Email == "" || in.Name == "" || in.Password == "" {
		return nil, errors.New("name, email and password are required")
	}
	if _, err := s.Users.FindByEmail(ctx, strings.ToLower(strings.TrimSpace(in.Email))); err == nil {
		return nil, errors.New("email already registered")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	fee := s.SignupFeeCents
	if fee <= 0 {
		fee = 1990
	}

	charge, err := s.Gateway.CreateTransparentPix(ctx, fee)
	if err != nil {
		return nil, err
	}

	externalID := fmt.Sprintf("signup_%d", time.Now().UnixNano())
	p := &model.SignupPayment{
		ExternalID:      externalID,
		Email:           strings.ToLower(strings.TrimSpace(in.Email)),
		Name:            strings.TrimSpace(in.Name),
		PasswordHash:    string(hash),
		Gateway:         "abacatepay",
		GatewayChargeID: charge.ID,
		GatewayStatus:   strings.ToUpper(charge.Status),
		AmountCents:     fee,
		PaymentMethod:   "PIX_QRCODE",
		PixBRCode:       charge.BRCode,
		PixBRCodeBase64: charge.BRCodeBase64,
		CheckoutURL:     charge.CheckoutURL,
		ExpiresAt:       charge.ExpiresAt,
		MetadataJSON:    charge.RawJSON,
	}

	if err := s.SignupPayments.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *SignupService) Get(ctx context.Context, externalID string) (*model.SignupPayment, error) {
	return s.SignupPayments.FindByExternalID(ctx, externalID)
}

func (s *SignupService) HandleGatewayWebhook(ctx context.Context, payload map[string]any) error {
	chargeID, status := extractGatewayChargeIDAndStatus(payload)
	if chargeID == "" {
		return errors.New("missing charge id in webhook payload")
	}

	p, err := s.SignupPayments.FindByGatewayChargeID(ctx, chargeID)
	if err != nil {
		return err
	}

	raw, _ := json.Marshal(payload)
	if err := s.SignupPayments.UpdateGatewayStatus(ctx, p.ExternalID, status, string(raw)); err != nil {
		return err
	}

	if !isPaidStatus(status, payload) {
		return nil
	}

	now := time.Now().Unix()
	if err := s.SignupPayments.MarkPaid(ctx, p.ExternalID, now); err != nil {
		return err
	}
	if p.UserID != nil {
		return nil
	}

	u := &model.User{Email: p.Email, Name: p.Name, PasswordHash: p.PasswordHash}
	if err := s.Users.Create(ctx, u); err != nil {
		if !strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return err
		}
		// If user already exists due to webhook retries/race, continue gracefully.
		existing, findErr := s.Users.FindByEmail(ctx, p.Email)
		if findErr != nil {
			return findErr
		}
		u = existing
	}

	roleName := s.DefaultRole
	if roleName == "" {
		roleName = "viewer"
	}
	if ro, err := s.Roles.FindByName(ctx, roleName); err == nil {
		_ = s.Users.SetRoles(ctx, u.ID, []int64{ro.ID})
	}

	return s.SignupPayments.AttachUser(ctx, p.ExternalID, u.ID)
}

func extractGatewayChargeIDAndStatus(payload map[string]any) (string, string) {
	id := extractString(payload, "id")
	status := strings.ToUpper(extractString(payload, "status"))

	if data, ok := payload["data"].(map[string]any); ok {
		if v := extractString(data, "id"); v != "" {
			id = v
		}
		if v := extractString(data, "status"); v != "" {
			status = strings.ToUpper(v)
		}
	}
	if event, ok := payload["event"].(string); ok && status == "" {
		status = strings.ToUpper(event)
	}
	return id, status
}

func isPaidStatus(status string, payload map[string]any) bool {
	s := strings.ToUpper(status)
	if strings.Contains(s, "PAID") || strings.Contains(s, "APPROVED") || strings.Contains(s, "COMPLETED") || strings.Contains(s, "CONFIRMED") {
		return true
	}
	if event, ok := payload["event"].(string); ok {
		e := strings.ToUpper(event)
		return strings.Contains(e, "PAID") || strings.Contains(e, "APPROVED") || strings.Contains(e, "COMPLETED") || strings.Contains(e, "CONFIRMED")
	}
	return false
}

func extractString(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(s)
}
