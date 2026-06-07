package main

import (
	"log"

	"marketplace-backend/internal/config"
	"marketplace-backend/seeders"
)

// Standalone seeder: `go run cmd/seeder/main.go`.
// Connects to the configured database, runs all seeders (users, products,
// orders) idempotently, then prints the default admin login.
func main() {
	cfg := config.Load()

	db, err := config.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	log.Println("[seeder] running all seeders...")
	if err := seeders.RunAll(db); err != nil {
		log.Fatalf("[seeder] failed: %v", err)
	}

	log.Println("[seeder] completed successfully")
	seeders.PrintLoginInfo()
}
