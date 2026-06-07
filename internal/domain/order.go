package domain

import "time"

// Order status constants.
const (
	OrderStatusPending   = "pending"
	OrderStatusPaid      = "paid"
	OrderStatusShipped   = "shipped"
	OrderStatusCompleted = "completed"
	OrderStatusCancelled = "cancelled"
)

// ValidOrderStatuses lists every accepted order status.
var ValidOrderStatuses = map[string]bool{
	OrderStatusPending:   true,
	OrderStatusPaid:      true,
	OrderStatusShipped:   true,
	OrderStatusCompleted: true,
	OrderStatusCancelled: true,
}

// Order represents a customer purchase.
type Order struct {
	ID         uint        `gorm:"primaryKey" json:"id"`
	UserID     uint        `gorm:"not null;index" json:"user_id"`
	Total      float64     `gorm:"not null" json:"total"`
	Status     string      `gorm:"size:20;not null;default:pending;index" json:"status"`
	PaymentRef string      `gorm:"size:100" json:"payment_ref"`
	Items      []OrderItem `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"items"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

// TableName overrides the default table name.
func (Order) TableName() string { return "orders" }

// OrderItem is a single line in an order.
type OrderItem struct {
	ID        uint    `gorm:"primaryKey" json:"id"`
	OrderID   uint    `gorm:"not null;index" json:"order_id"`
	ProductID uint    `gorm:"not null" json:"product_id"`
	Name      string  `gorm:"size:200;not null" json:"name"`
	Price     float64 `gorm:"not null" json:"price"`
	Quantity  int     `gorm:"not null" json:"quantity"`
	Subtotal  float64 `gorm:"not null" json:"subtotal"`
}

// TableName overrides the default table name.
func (OrderItem) TableName() string { return "order_items" }

// OrderItemRequest is a requested line item at checkout.
type OrderItemRequest struct {
	ProductID uint `json:"product_id" validate:"required"`
	Quantity  int  `json:"quantity" validate:"required,gt=0"`
}

// OrderRequest is the checkout payload.
type OrderRequest struct {
	Items []OrderItemRequest `json:"items" validate:"required,min=1,dive"`
}

// UpdateOrderStatusRequest updates an order's status.
type UpdateOrderStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=pending paid shipped completed cancelled"`
}

// OrderRepository defines persistence operations for orders.
type OrderRepository interface {
	Create(order *Order) error
	FindAll(userID uint, isAdmin bool) ([]Order, error)
	FindByID(id uint) (*Order, error)
	UpdateStatus(id uint, status string) error
}

// OrderUsecase defines order business logic.
type OrderUsecase interface {
	Create(userID uint, req OrderRequest) (*Order, error)
	List(userID uint, isAdmin bool) ([]Order, error)
	Get(id uint, userID uint, isAdmin bool) (*Order, error)
	UpdateStatus(id uint, status string) (*Order, error)
}
