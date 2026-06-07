package usecase

import (
	"fmt"
	"time"

	"marketplace-backend/internal/domain"
)

type orderUsecase struct {
	orderRepo   domain.OrderRepository
	productRepo domain.ProductRepository
}

// NewOrderUsecase builds the order usecase.
func NewOrderUsecase(orderRepo domain.OrderRepository, productRepo domain.ProductRepository) domain.OrderUsecase {
	return &orderUsecase{orderRepo: orderRepo, productRepo: productRepo}
}

func (u *orderUsecase) Create(userID uint, req domain.OrderRequest) (*domain.Order, error) {
	if len(req.Items) == 0 {
		return nil, domain.ErrEmptyOrder
	}

	var items []domain.OrderItem
	var total float64

	for _, it := range req.Items {
		product, err := u.productRepo.FindByID(it.ProductID)
		if err != nil {
			return nil, err
		}
		if product.Stock < it.Quantity {
			return nil, domain.ErrInsufficientStock
		}
		subtotal := product.Price * float64(it.Quantity)
		total += subtotal
		items = append(items, domain.OrderItem{
			ProductID: product.ID,
			Name:      product.Name,
			Price:     product.Price,
			Quantity:  it.Quantity,
			Subtotal:  subtotal,
		})
	}

	order := &domain.Order{
		UserID:     userID,
		Total:      total,
		Status:     domain.OrderStatusPending,
		PaymentRef: fmt.Sprintf("QRIS-%d-%d", userID, time.Now().UnixNano()),
		Items:      items,
	}

	if err := u.orderRepo.Create(order); err != nil {
		return nil, err
	}
	return order, nil
}

func (u *orderUsecase) List(userID uint, isAdmin bool) ([]domain.Order, error) {
	return u.orderRepo.FindAll(userID, isAdmin)
}

func (u *orderUsecase) Get(id uint, userID uint, isAdmin bool) (*domain.Order, error) {
	order, err := u.orderRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if !isAdmin && order.UserID != userID {
		return nil, domain.ErrForbidden
	}
	return order, nil
}

func (u *orderUsecase) UpdateStatus(id uint, status string) (*domain.Order, error) {
	if !domain.ValidOrderStatuses[status] {
		return nil, domain.ErrInvalidStatus
	}
	if err := u.orderRepo.UpdateStatus(id, status); err != nil {
		return nil, err
	}
	return u.orderRepo.FindByID(id)
}
