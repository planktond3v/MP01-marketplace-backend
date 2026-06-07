package usecase_test

import (
	"errors"
	"testing"

	"marketplace-backend/internal/domain"
	"marketplace-backend/internal/usecase"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestProduct_Create(t *testing.T) {
	repo := new(MockProductRepository)
	uc := usecase.NewProductUsecase(repo)

	repo.On("Create", mock.AnythingOfType("*domain.Product")).Return(nil)

	p, err := uc.Create(domain.ProductRequest{Name: "Bag", Price: 100, Stock: 5})
	require.NoError(t, err)
	assert.Equal(t, "Bag", p.Name)
	assert.NotZero(t, p.ID)
}

func TestProduct_List(t *testing.T) {
	repo := new(MockProductRepository)
	uc := usecase.NewProductUsecase(repo)

	repo.On("FindAll", mock.Anything).Return([]domain.Product{{ID: 1, Name: "A"}}, int64(1), nil)

	items, total, err := uc.List(domain.ProductFilter{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, items, 1)
}

func TestProduct_GetNotFound(t *testing.T) {
	repo := new(MockProductRepository)
	uc := usecase.NewProductUsecase(repo)

	repo.On("FindByID", uint(7)).Return(nil, domain.ErrNotFound)

	_, err := uc.Get(7)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestProduct_Update(t *testing.T) {
	repo := new(MockProductRepository)
	uc := usecase.NewProductUsecase(repo)

	repo.On("FindByID", uint(1)).Return(&domain.Product{ID: 1, Name: "Old", Price: 10}, nil)
	repo.On("Update", mock.AnythingOfType("*domain.Product")).Return(nil)

	p, err := uc.Update(1, domain.ProductRequest{Name: "New", Price: 99, Stock: 3})
	require.NoError(t, err)
	assert.Equal(t, "New", p.Name)
	assert.Equal(t, float64(99), p.Price)
}

func TestProduct_UpdateNotFound(t *testing.T) {
	repo := new(MockProductRepository)
	uc := usecase.NewProductUsecase(repo)

	repo.On("FindByID", uint(2)).Return(nil, domain.ErrNotFound)

	_, err := uc.Update(2, domain.ProductRequest{Name: "X", Price: 1})
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestProduct_Delete(t *testing.T) {
	repo := new(MockProductRepository)
	uc := usecase.NewProductUsecase(repo)

	repo.On("Delete", uint(1)).Return(nil)
	require.NoError(t, uc.Delete(1))

	repo.On("Delete", uint(2)).Return(errors.New("db error"))
	assert.Error(t, uc.Delete(2))
}
