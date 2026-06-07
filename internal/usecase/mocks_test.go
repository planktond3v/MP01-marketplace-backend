package usecase_test

import (
	"marketplace-backend/internal/domain"

	"github.com/stretchr/testify/mock"
)

// MockUserRepository is a testify mock of domain.UserRepository.
type MockUserRepository struct{ mock.Mock }

func (m *MockUserRepository) Create(user *domain.User) error {
	args := m.Called(user)
	if user != nil && args.Error(0) == nil {
		user.ID = 1
	}
	return args.Error(0)
}

func (m *MockUserRepository) FindByEmail(email string) (*domain.User, error) {
	args := m.Called(email)
	if u, ok := args.Get(0).(*domain.User); ok {
		return u, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserRepository) FindByID(id uint) (*domain.User, error) {
	args := m.Called(id)
	if u, ok := args.Get(0).(*domain.User); ok {
		return u, args.Error(1)
	}
	return nil, args.Error(1)
}

// MockProductRepository is a testify mock of domain.ProductRepository.
type MockProductRepository struct{ mock.Mock }

func (m *MockProductRepository) Create(p *domain.Product) error {
	args := m.Called(p)
	if p != nil && args.Error(0) == nil {
		p.ID = 1
	}
	return args.Error(0)
}

func (m *MockProductRepository) FindAll(f domain.ProductFilter) ([]domain.Product, int64, error) {
	args := m.Called(f)
	return args.Get(0).([]domain.Product), args.Get(1).(int64), args.Error(2)
}

func (m *MockProductRepository) FindByID(id uint) (*domain.Product, error) {
	args := m.Called(id)
	if p, ok := args.Get(0).(*domain.Product); ok {
		return p, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockProductRepository) Update(p *domain.Product) error {
	return m.Called(p).Error(0)
}

func (m *MockProductRepository) Delete(id uint) error {
	return m.Called(id).Error(0)
}

// MockOrderRepository is a testify mock of domain.OrderRepository.
type MockOrderRepository struct{ mock.Mock }

func (m *MockOrderRepository) Create(o *domain.Order) error {
	args := m.Called(o)
	if o != nil && args.Error(0) == nil {
		o.ID = 1
	}
	return args.Error(0)
}

func (m *MockOrderRepository) FindAll(userID uint, isAdmin bool) ([]domain.Order, error) {
	args := m.Called(userID, isAdmin)
	return args.Get(0).([]domain.Order), args.Error(1)
}

func (m *MockOrderRepository) FindByID(id uint) (*domain.Order, error) {
	args := m.Called(id)
	if o, ok := args.Get(0).(*domain.Order); ok {
		return o, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockOrderRepository) UpdateStatus(id uint, status string) error {
	return m.Called(id, status).Error(0)
}
