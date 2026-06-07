package seeders

import (
	"log"

	"marketplace-backend/internal/domain"
	"marketplace-backend/internal/utils"

	"gorm.io/gorm"
)

// DefaultAccount describes a seeded credential set (plaintext password is only
// used at seed time to produce a bcrypt hash).
type DefaultAccount struct {
	Name     string
	Email    string
	Password string
	Role     string
}

// DefaultAccounts are the accounts created by the user seeder.
var DefaultAccounts = []DefaultAccount{
	{Name: "Administrator", Email: "admin@marketplace.local", Password: "Admin123!", Role: domain.RoleAdmin},
	{Name: "Customer One", Email: "customer1@marketplace.local", Password: "Customer123!", Role: domain.RoleCustomer},
	{Name: "Customer Two", Email: "customer2@marketplace.local", Password: "Customer123!", Role: domain.RoleCustomer},
}

// AdminAccount returns the default admin account (used for the startup banner).
func AdminAccount() DefaultAccount { return DefaultAccounts[0] }

// SeedUsers inserts the default accounts. It is idempotent: existing emails are
// left untouched so it is safe to run repeatedly.
func SeedUsers(db *gorm.DB) error {
	created := 0
	for _, acc := range DefaultAccounts {
		var count int64
		if err := db.Model(&domain.User{}).Where("email = ?", acc.Email).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}

		hashed, err := utils.HashPassword(acc.Password)
		if err != nil {
			return err
		}
		user := domain.User{
			Name:     acc.Name,
			Email:    acc.Email,
			Password: hashed,
			Role:     acc.Role,
		}
		if err := db.Create(&user).Error; err != nil {
			return err
		}
		created++
	}
	log.Printf("[seeder] users: %d created, %d already existed", created, len(DefaultAccounts)-created)
	return nil
}
