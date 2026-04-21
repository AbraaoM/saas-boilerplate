// cmd/seed/main.go — creates the initial admin user.
// Run once after applying migrations:
//
//	go run ./cmd/seed
package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	email := envOrDefault("SEED_EMAIL", "admin@example.com")
	name := envOrDefault("SEED_NAME", "Administrador")
	password := envOrDefault("SEED_PASSWORD", "changeme123")

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("bcrypt: %v", err)
	}

	var userID int64
	err = pool.QueryRow(context.Background(),
		`INSERT INTO users (email, name, password_hash)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (email) DO UPDATE SET name = EXCLUDED.name
		 RETURNING id`,
		email, name, string(hash),
	).Scan(&userID)
	if err != nil {
		log.Fatalf("insert user: %v", err)
	}

	// Assign the admin role.
	_, err = pool.Exec(context.Background(),
		`INSERT INTO user_roles (user_id, role_id)
		 SELECT $1, id FROM roles WHERE name = 'admin'
		 ON CONFLICT DO NOTHING`,
		userID)
	if err != nil {
		log.Fatalf("assign role: %v", err)
	}

	log.Printf("admin user ready: %s (password: %s)", email, password)
	log.Println("IMPORTANT: change the default password after first login!")
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
