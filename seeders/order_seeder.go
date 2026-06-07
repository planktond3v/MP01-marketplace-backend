package seeders

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"marketplace-backend/internal/domain"

	"gorm.io/gorm"
)

// orderPlan defines how many orders of each status to generate.
var orderPlan = []struct {
	Status string
	Count  int
}{
	{domain.OrderStatusPaid, 10},
	{domain.OrderStatusPending, 5},
	{domain.OrderStatusCompleted, 5},
}

// SeedOrders generates dummy orders with automatically generated order items.
// It requires customers and products to already exist (run the user and product
// seeders first). It is idempotent at the table level: if any orders already
// exist it does nothing, to avoid creating duplicate dummy data.
func SeedOrders(db *gorm.DB) error {
	var existing int64
	if err := db.Model(&domain.Order{}).Count(&existing).Error; err != nil {
		return err
	}
	if existing > 0 {
		log.Printf("[seeder] orders: skipped (%d already exist)", existing)
		return nil
	}

	var customers []domain.User
	if err := db.Where("role = ?", domain.RoleCustomer).Find(&customers).Error; err != nil {
		return err
	}
	var products []domain.Product
	if err := db.Find(&products).Error; err != nil {
		return err
	}
	if len(customers) == 0 || len(products) == 0 {
		return fmt.Errorf("cannot seed orders: need at least one customer and one product")
	}

	// Deterministic randomness so repeated fresh seeds look the same.
	rng := rand.New(rand.NewSource(42))
	created := 0

	for _, plan := range orderPlan {
		for i := 0; i < plan.Count; i++ {
			customer := customers[rng.Intn(len(customers))]

			// 1-3 distinct products per order.
			lineCount := 1 + rng.Intn(3)
			picked := map[uint]bool{}
			var items []domain.OrderItem
			var total float64

			for len(items) < lineCount {
				product := products[rng.Intn(len(products))]
				if picked[product.ID] {
					continue
				}
				picked[product.ID] = true

				qty := 1 + rng.Intn(3)
				subtotal := product.Price * float64(qty)
				total += subtotal
				items = append(items, domain.OrderItem{
					ProductID: product.ID,
					Name:      product.Name,
					Price:     product.Price,
					Quantity:  qty,
					Subtotal:  subtotal,
				})
			}

			// Spread orders across the last ~60 days.
			createdAt := time.Now().AddDate(0, 0, -rng.Intn(60)).Add(-time.Duration(rng.Intn(86400)) * time.Second)

			order := domain.Order{
				UserID:     customer.ID,
				Total:      total,
				Status:     plan.Status,
				PaymentRef: fmt.Sprintf("QRIS-SEED-%d-%d", customer.ID, createdAt.UnixNano()),
				Items:      items,
				CreatedAt:  createdAt,
				UpdatedAt:  createdAt,
			}
			if err := db.Create(&order).Error; err != nil {
				return err
			}
			created++
		}
	}

	log.Printf("[seeder] orders: %d created (10 paid, 5 pending, 5 completed)", created)
	return nil
}
