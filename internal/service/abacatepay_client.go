package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// AbacatePayClient performs requests to AbacatePay API.
type AbacatePayClient struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

// AbacateCharge is the normalized payment payload returned by gateway calls.
type AbacateCharge struct {
	ID           string
	Status       string
	Method       string
	BRCode       string
	BRCodeBase64 string
	CheckoutURL  string
	ExpiresAt    *time.Time
	RawJSON      string
}

func (c *AbacatePayClient) CreateTransparentPix(ctx context.Context, amountCents int64) (*AbacateCharge, error) {
	if c.APIKey == "" {
		return nil, fmt.Errorf("abacatepay api key is empty")
	}
	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		base = "https://api.abacatepay.com"
	}

	payload := map[string]any{
		"amount": amountCents,
		"method": "PIX_QRCODE",
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v2/transparents/create", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	hc := c.Client
	if hc == nil {
		hc = &http.Client{Timeout: 20 * time.Second}
	}

	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var out struct {
		Success bool            `json:"success"`
		Error   any             `json:"error"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || !out.Success {
		return nil, fmt.Errorf("abacatepay create charge failed: status=%d error=%v", resp.StatusCode, out.Error)
	}

	var data struct {
		ID           string `json:"id"`
		Status       string `json:"status"`
		Method       string `json:"method"`
		BRCode       string `json:"brCode"`
		BRCodeBase64 string `json:"brCodeBase64"`
		URL          string `json:"url"`
		ExpiresAt    string `json:"expiresAt"`
	}
	if err := json.Unmarshal(out.Data, &data); err != nil {
		return nil, err
	}

	var expiresAt *time.Time
	if data.ExpiresAt != "" {
		if t, err := time.Parse(time.RFC3339, data.ExpiresAt); err == nil {
			expiresAt = &t
		}
	}

	raw := string(out.Data)
	return &AbacateCharge{
		ID:           data.ID,
		Status:       data.Status,
		Method:       data.Method,
		BRCode:       data.BRCode,
		BRCodeBase64: data.BRCodeBase64,
		CheckoutURL:  data.URL,
		ExpiresAt:    expiresAt,
		RawJSON:      raw,
	}, nil
}
