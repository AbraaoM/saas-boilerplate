package controller

import (
	"encoding/json"
	"net/http"
	"strings"

	"saas-boilerplate/internal/service"
	v "saas-boilerplate/internal/view"
)

// SignupController handles public paid registration flow.
type SignupController struct {
	Signup       *service.SignupService
	WebhookToken string
}

// ShowForm renders the registration form.
func (c *SignupController) ShowForm(w http.ResponseWriter, r *http.Request) {
	v.Render(w, r, "signup/form", v.Data{Flash: v.PopFlash(w, r)})
}

// Create starts signup and creates a pending payment charge in AbacatePay.
func (c *SignupController) Create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	payment, err := c.Signup.Start(r.Context(), service.StartInput{
		Email:    r.FormValue("email"),
		Name:     r.FormValue("name"),
		Password: r.FormValue("password"),
	})
	if err != nil {
		msg := err.Error()
		if strings.Contains(strings.ToLower(msg), "api key is empty") {
			msg = "Configuração pendente: defina ABACATEPAY_API_KEY no ambiente para habilitar o cadastro pago."
		}
		v.Render(w, r, "signup/form", v.Data{FormError: msg})
		return
	}

	v.Render(w, r, "signup/payment", v.Data{Page: payment})
}

// ShowStatus renders payment status and onboarding result.
func (c *SignupController) ShowStatus(w http.ResponseWriter, r *http.Request) {
	externalID := r.PathValue("externalId")
	if externalID == "" {
		http.NotFound(w, r)
		return
	}
	payment, err := c.Signup.Get(r.Context(), externalID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	v.Render(w, r, "signup/status", v.Data{Page: payment})
}

// Webhook processes gateway updates and activates user when payment is confirmed.
func (c *SignupController) Webhook(w http.ResponseWriter, r *http.Request) {
	if c.WebhookToken != "" {
		token := strings.TrimSpace(r.Header.Get("X-Webhook-Token"))
		if token == "" {
			token = strings.TrimSpace(r.Header.Get("X-Abacatepay-Token"))
		}
		if token == "" {
			token = strings.TrimPrefix(strings.TrimSpace(r.Header.Get("Authorization")), "Bearer ")
		}
		if token != c.WebhookToken {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
	}

	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	if err := c.Signup.HandleGatewayWebhook(r.Context(), payload); err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"ok":false}`))
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"ok":true}`))
}
