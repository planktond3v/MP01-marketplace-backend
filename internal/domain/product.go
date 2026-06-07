package domain

import "time"

// Product represents an item available in the marketplace.
type Product struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:200;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Price       float64   `gorm:"not null" json:"price"`
	Stock       int       `gorm:"not null;default:0" json:"stock"`
	ImageURL    string    `gorm:"size:500" json:"image_url"`
	Category    string    `gorm:"size:100;index" json:"category"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName overrides the default table name.
func (Product) TableName() string { return "products" }

// ProductRequest is the payload to create/update a product.
type ProductRequest struct {
	Name        string  `json:"name" validate:"required,min=2,max=200"`
	Description string  `json:"description" validate:"omitempty,max=5000"`
	Price       float64 `json:"price" validate:"required,gt=0"`
	Stock       int     `json:"stock" validate:"gte=0"`
	ImageURL    string  `json:"image_url" validate:"omitempty,url"`
	Category    string  `json:"category" validate:"omitempty,max=100"`
}

// ProductFilter holds query parameters for listing products.
type ProductFilter struct {
	Search   string
	Category string
	Page     int
	Limit    int
}

// ProductRepository defines persistence operations for products.
type ProductRepository interface {
	Create(product *Product) error
	FindAll(filter ProductFilter) ([]Product, int64, error)
	FindByID(id uint) (*Product, error)
	Update(product *Product) error
	Delete(id uint) error
}

// ProductUsecase defines product business logic.
type ProductUsecase interface {
	Create(req ProductRequest) (*Product, error)
	List(filter ProductFilter) ([]Product, int64, error)
	Get(id uint) (*Product, error)
	Update(id uint, req ProductRequest) (*Product, error)
	Delete(id uint) error
}
