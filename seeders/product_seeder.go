package seeders

import (
	"fmt"
	"log"

	"marketplace-backend/internal/domain"

	"gorm.io/gorm"
)

// productSeed is the static catalog inserted by the product seeder (20 items).
var productSeed = []domain.Product{
	{Name: "Mechanical Keyboard", Description: "RGB hot-swappable mechanical keyboard with blue switches.", Price: 750000, Stock: 40, Category: "Electronics"},
	{Name: "Gaming Mouse", Description: "16000 DPI ergonomic gaming mouse with programmable buttons.", Price: 350000, Stock: 60, Category: "Electronics"},
	{Name: "Monitor 24 Inch", Description: "24-inch Full HD IPS monitor, 75Hz, thin bezel.", Price: 1750000, Stock: 25, Category: "Electronics"},
	{Name: "USB Hub", Description: "7-port USB 3.0 hub with individual power switches.", Price: 180000, Stock: 80, Category: "Accessories"},
	{Name: "Laptop Stand", Description: "Aluminium adjustable laptop stand for better ergonomics.", Price: 220000, Stock: 55, Category: "Accessories"},
	{Name: "SSD 1TB", Description: "1TB NVMe M.2 SSD, read speeds up to 3500MB/s.", Price: 1450000, Stock: 35, Category: "Storage"},
	{Name: "Webcam", Description: "1080p Full HD webcam with built-in noise-reducing microphone.", Price: 425000, Stock: 45, Category: "Electronics"},
	{Name: "Headset", Description: "Over-ear wired headset with 7.1 surround sound.", Price: 480000, Stock: 50, Category: "Audio"},
	{Name: "Power Bank", Description: "20000mAh power bank with fast charging and USB-C PD.", Price: 320000, Stock: 70, Category: "Accessories"},
	{Name: "Smart Watch", Description: "Fitness smart watch with heart-rate and SpO2 monitoring.", Price: 899000, Stock: 30, Category: "Wearables"},
	{Name: "Wireless Earbuds", Description: "True wireless earbuds with active noise cancellation.", Price: 650000, Stock: 65, Category: "Audio"},
	{Name: "Router WiFi", Description: "AC1200 dual-band WiFi router with 4 gigabit ports.", Price: 540000, Stock: 28, Category: "Networking"},
	{Name: "External HDD", Description: "2TB portable external hard drive, USB 3.0.", Price: 980000, Stock: 33, Category: "Storage"},
	{Name: "Microphone", Description: "USB condenser microphone for streaming and podcasts.", Price: 720000, Stock: 22, Category: "Audio"},
	{Name: "Ring Light", Description: "10-inch LED ring light with adjustable tripod stand.", Price: 250000, Stock: 48, Category: "Accessories"},
	{Name: "Mouse Pad", Description: "Extended XL gaming mouse pad with stitched edges.", Price: 120000, Stock: 100, Category: "Accessories"},
	{Name: "Laptop Backpack", Description: "Water-resistant laptop backpack with USB charging port.", Price: 380000, Stock: 52, Category: "Bags"},
	{Name: "Cooling Pad", Description: "Laptop cooling pad with 5 silent fans and LED lighting.", Price: 210000, Stock: 44, Category: "Accessories"},
	{Name: "Type C Cable", Description: "2m braided USB Type-C fast charging cable.", Price: 75000, Stock: 150, Category: "Cables"},
	{Name: "HDMI Cable", Description: "3m 4K@60Hz high-speed HDMI 2.0 cable.", Price: 95000, Stock: 140, Category: "Cables"},
}

// SeedProducts inserts the catalog. It is idempotent: products with an existing
// name are skipped so re-running creates no duplicates.
func SeedProducts(db *gorm.DB) error {
	created := 0
	for i := range productSeed {
		p := productSeed[i]
		if p.ImageURL == "" {
			p.ImageURL = fmt.Sprintf("https://picsum.photos/seed/product-%d/400", i+1)
		}

		var count int64
		if err := db.Model(&domain.Product{}).Where("name = ?", p.Name).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		if err := db.Create(&p).Error; err != nil {
			return err
		}
		created++
	}
	log.Printf("[seeder] products: %d created, %d already existed", created, len(productSeed)-created)
	return nil
}
