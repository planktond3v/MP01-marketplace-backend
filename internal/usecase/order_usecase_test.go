package usecase_test

import (
	"testing"

	"marketplace-backend/internal/domain"
	"marketplace-backend/internal/usecase"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestOrder_CreateSuccess(t *testing.T) {
	orderRepo := new(MockOrderRepository)
	productRepo := new(MockProductRepository)
	uc := usecase.NewOrderUsecase(orderRepo, productRepo)

	productRepo.On("FindByID", uint(1)).Return(&domain.Product{ID: 1, Name: "Pen", Price: 5, Stock: 10}, nil)
	orderRepo.On("Create", mock.AnythingOfType("*domain.Order")).Return(nil)

	order, err := uc.Create(1, domain.OrderRequest{Items: []domain.OrderItemRequest{{ProductID: 1, Quantity: 3}}})
	require.NoError(t, err)
	assert.Equal(t, float64(15), order.Total)
	assert.Equal(t, domain.OrderStatusPending, order.Status)
	assert.NotEmpty(t, order.PaymentRef)
}

func TestOrder_CreateInsufficientStock(t *testing.T) {
	orderRepo := new(MockOrderRepository)
	productRepo := new(MockProductRepository)
	uc := usecase.NewOrderUsecase(orderRepo, productRepo)

	productRepo.On("FindByID", uint(1)).Return(&domain.Product{ID: 1, Name: "Pen", Price: 5, Stock: 1}, nil)

	_, err := uc.Create(1, domain.OrderRequest{Items: []domain.OrderItemRequest{{ProductID: 1, Quantity: 3}}})
	assert.ErrorIs(t, err, domain.ErrInsufficientStock)
}

func TestOrder_CreateProductNotFound(t *testing.T) {
	orderRepo := new(MockOrderRepository)
	productRepo := new(MockProductRepository)
	uc := usecase.NewOrderUsecase(orderRepo, productRepo)

	productRepo.On("FindByID", uint(9)).Return(nil, domain.ErrNotFound)

	_, err := uc.Create(1, domain.OrderRequest{Items: []domain.OrderItemRequest{{ProductID: 9, Quantity: 1}}})
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestOrder_CreateEmpty(t *testing.T) {
	uc := usecase.NewOrderUsecase(new(MockOrderRepository), new(MockProductRepository))
	_, err := uc.Create(1, domain.OrderRequest{Items: nil})
	assert.ErrorIs(t, err, domain.ErrEmptyOrder)
}

func TestOrder_GetForbidden(t *testing.T) {
	orderRepo := new(MockOrderRepository)
	uc := usecase.NewOrderUsecase(orderRepo, new(MockProductRepository))

	orderRepo.On("FindByID", uint(1)).Return(&domain.Order{ID: 1, UserID: 2}, nil)

	_, err := uc.Get(1, 99, false)
	assert.ErrorIs(t, err, domain.ErrForbidden)
}

func TestOrder_GetAdminAllowed(t *testing.T) {
	orderRepo := new(MockOrderRepository)
	uc := usecase.NewOrderUsecase(orderRepo, new(MockProductRepository))

	orderRepo.On("FindByID", uint(1)).Return(&domain.Order{ID: 1, UserID: 2}, nil)

	order, err := uc.Get(1, 99, true)
	require.NoError(t, err)
	assert.Equal(t, uint(1), order.ID)
}

func TestOrder_List(t *testing.T) {
	orderRepo := new(MockOrderRepository)
	uc := usecase.NewOrderUsecase(orderRepo, new(MockProductRepository))

	orderRepo.On("FindAll", uint(1), false).Return([]domain.Order{{ID: 1}}, nil)

	orders, err := uc.List(1, false)
	require.NoError(t, err)
	assert.Len(t, orders, 1)
}

func TestOrder_UpdateStatusSuccess(t *testing.T) {
	orderRepo := new(MockOrderRepository)
	uc := usecase.NewOrderUsecase(orderRepo, new(MockProductRepository))

	orderRepo.On("UpdateStatus", uint(1), domain.OrderStatusPaid).Return(nil)
	orderRepo.On("FindByID", uint(1)).Return(&domain.Order{ID: 1, Status: domain.OrderStatusPaid}, nil)

	order, err := uc.UpdateStatus(1, domain.OrderStatusPaid)
	require.NoError(t, err)
	assert.Equal(t, domain.OrderStatusPaid, order.Status)
}

func TestOrder_UpdateStatusInvalid(t *testing.T) {
	uc := usecase.NewOrderUsecase(new(MockOrderRepository), new(MockProductRepository))
	_, err := uc.UpdateStatus(1, "bogus")
	assert.ErrorIs(t, err, domain.ErrInvalidStatus)
}
