package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"saas-boilerplate/internal/config"
	"saas-boilerplate/internal/repository/postgres"
	"saas-boilerplate/internal/router"
)

func main() {
	cfg := config.Load()

	// Connect to PostgreSQL using a connection pool.
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("cannot connect to database: %v", err)
	}
	defer pool.Close()

	if err := waitForDB(pool, 30, 2*time.Second); err != nil {
		log.Fatalf("database unavailable after retries: %v", err)
	}
	log.Println("database connected")

	// Wire up all repository implementations.
	deps := router.Deps{
		Users:       postgres.NewUserRepository(pool),
		Roles:       postgres.NewRoleRepository(pool),
		Modules:     postgres.NewModuleRepository(pool),
		Permissions: postgres.NewPermissionRepository(pool),
		Sessions:    postgres.NewSessionRepository(pool),
		SignupPayments: postgres.NewSignupPaymentRepository(pool),
		EnableWeb:   cfg.EnableWeb,
		EnableAPI:   cfg.EnableAPI,
		AbacatePayAPIKey:       cfg.AbacatePayAPIKey,
		AbacatePayBaseURL:      cfg.AbacatePayBaseURL,
		AbacatePayWebhookToken: cfg.AbacatePayWebhookToken,
		SignupFeeCents:         cfg.SignupFeeCents,
		SignupDefaultRole:      cfg.SignupDefaultRole,
	}

	handler := router.New(deps)

	addr := ":" + cfg.AppPort
	log.Printf("server listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}

func waitForDB(pool *pgxpool.Pool, attempts int, delay time.Duration) error {
	var lastErr error
	for i := 1; i <= attempts; i++ {
		if err := pool.Ping(context.Background()); err == nil {
			return nil
		} else {
			lastErr = err
			log.Printf("database not ready (attempt %d/%d): %v", i, attempts, err)
			time.Sleep(delay)
		}
	}
	return lastErr
}
