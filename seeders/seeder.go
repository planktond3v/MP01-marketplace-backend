package seeders

import (
	"log"

	"marketplace-backend/internal/domain"

	"gorm.io/gorm"
)

// RunAll executes every seeder in dependency order (users → products → orders).
// Intended for the standalone `cmd/seeder` command.
func RunAll(db *gorm.DB) error {
	if err := SeedUsers(db); err != nil {
		return err
	}
	if err := SeedProducts(db); err != nil {
		return err
	}
	if err := SeedOrders(db); err != nil {
		return err
	}
	return nil
}

// AutoSeed runs on application startup. Following the rules:
//   - if the users table is empty, seed users
//   - if the products table is empty, seed products
//
// Orders are intentionally not auto-seeded (use the seeder command for those).
func AutoSeed(db *gorm.DB) error {
	var userCount int64
	if err := db.Model(&domain.User{}).Count(&userCount).Error; err != nil {
		return err
	}
	if userCount == 0 {
		log.Println("[seeder] users table empty → seeding default users")
		if err := SeedUsers(db); err != nil {
			return err
		}
	}

	var productCount int64
	if err := db.Model(&domain.Product{}).Count(&productCount).Error; err != nil {
		return err
	}
	if productCount == 0 {
		log.Println("[seeder] products table empty → seeding products")
		if err := SeedProducts(db); err != nil {
			return err
		}
	}
	return nil
}

// PrintLoginInfo writes the default admin account banner to stdout on startup.
func PrintLoginInfo() {
	admin := AdminAccount()
	banner := `
=========================================
DEFAULT ADMIN ACCOUNT
=========================================

Email:
` + admin.Email + `

Password:
` + admin.Password + `

=========================================
`
	log.Print(banner)
}
