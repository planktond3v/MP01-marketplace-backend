package main

import (
	"log"

	"marketplace-backend/internal/config"
	httpdelivery "marketplace-backend/internal/delivery/http"
	"marketplace-backend/seeders"
)

func main() {
	cfg := config.Load()

	db, err := config.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// Auto-seed default users/products when their tables are empty.
	if err := seeders.AutoSeed(db); err != nil {
		log.Printf("warning: auto-seed failed: %v", err)
	}
	seeders.PrintLoginInfo()

	router := httpdelivery.NewRouter(db, cfg)

	addr := ":" + cfg.AppPort
	log.Printf("marketplace-backend listening on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
