package repository_test

import (
	"testing"

	"marketplace-backend/internal/domain"
	"marketplace-backend/internal/repository"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// newTestDB spins up an in-memory SQLite database with the full schema.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&domain.User{}, &domain.Product{}, &domain.Order{}, &domain.OrderItem{}))
	// Clean tables for isolation since the in-memory DB is shared.
	db.Exec("DELETE FROM order_items")
	db.Exec("DELETE FROM orders")
	db.Exec("DELETE FROM products")
	db.Exec("DELETE FROM users")
	return db
}

func TestUserRepository_CreateAndFind(t *testing.T) {
	db := newTestDB(t)
	repo := repository.NewUserRepository(db)

	user := &domain.User{Name: "Jane", Email: "jane@test.com", Password: "hash", Role: domain.RoleCustomer}
	require.NoError(t, repo.Create(user))
	assert.NotZero(t, user.ID)

	byEmail, err := repo.FindByEmail("jane@test.com")
	require.NoError(t, err)
	assert.Equal(t, "Jane", byEmail.Name)

	byID, err := repo.FindByID(user.ID)
	require.NoError(t, err)
	assert.Equal(t, "jane@test.com", byID.Email)
}

func TestUserRepository_NotFound(t *testing.T) {
	db := newTestDB(t)
	repo := repository.NewUserRepository(db)

	_, err := repo.FindByEmail("missing@test.com")
	assert.ErrorIs(t, err, domain.ErrNotFound)

	_, err = repo.FindByID(999)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestProductRepository_CRUD(t *testing.T) {
	db := newTestDB(t)
	repo := repository.NewProductRepository(db)

	p := &domain.Product{Name: "Phone", Price: 100, Stock: 5, Category: "Electronics"}
	require.NoError(t, repo.Create(p))

	got, err := repo.FindByID(p.ID)
	require.NoError(t, err)
	assert.Equal(t, "Phone", got.Name)

	got.Price = 200
	require.NoError(t, repo.Update(got))
	updated, _ := repo.FindByID(p.ID)
	assert.Equal(t, float64(200), updated.Price)

	require.NoError(t, repo.Delete(p.ID))
	_, err = repo.FindByID(p.ID)
	assert.ErrorIs(t, err, domain.ErrNotFound)

	assert.ErrorIs(t, repo.Delete(p.ID), domain.ErrNotFound)
}

func TestProductRepository_FindAllWithFilter(t *testing.T) {
	db := newTestDB(t)
	repo := repository.NewProductRepository(db)

	require.NoError(t, repo.Create(&domain.Product{Name: "Red Shoes", Price: 50, Stock: 10, Category: "Fashion"}))
	require.NoError(t, repo.Create(&domain.Product{Name: "Blue Laptop", Price: 999, Stock: 3, Category: "Electronics"}))
	require.NoError(t, repo.Create(&domain.Product{Name: "Red Hat", Price: 20, Stock: 7, Category: "Fashion"}))

	all, total, err := repo.FindAll(domain.ProductFilter{Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Len(t, all, 3)

	search, _, err := repo.FindAll(domain.ProductFilter{Search: "Red"})
	require.NoError(t, err)
	assert.Len(t, search, 2)

	cat, catTotal, err := repo.FindAll(domain.ProductFilter{Category: "Electronics"})
	require.NoError(t, err)
	assert.Equal(t, int64(1), catTotal)
	assert.Len(t, cat, 1)
}

func TestOrderRepository_CreateAndStock(t *testing.T) {
	db := newTestDB(t)
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	p := &domain.Product{Name: "Watch", Price: 300, Stock: 10}
	require.NoError(t, productRepo.Create(p))

	order := &domain.Order{
		UserID: 1,
		Total:  600,
		Status: domain.OrderStatusPending,
		Items: []domain.OrderItem{
			{ProductID: p.ID, Name: p.Name, Price: 300, Quantity: 2, Subtotal: 600},
		},
	}
	require.NoError(t, orderRepo.Create(order))
	assert.NotZero(t, order.ID)

	// Stock decremented.
	got, _ := productRepo.FindByID(p.ID)
	assert.Equal(t, 8, got.Stock)

	fetched, err := orderRepo.FindByID(order.ID)
	require.NoError(t, err)
	assert.Len(t, fetched.Items, 1)
}

func TestOrderRepository_InsufficientStock(t *testing.T) {
	db := newTestDB(t)
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	p := &domain.Product{Name: "Rare", Price: 10, Stock: 1}
	require.NoError(t, productRepo.Create(p))

	order := &domain.Order{
		UserID: 1, Total: 50, Status: domain.OrderStatusPending,
		Items: []domain.OrderItem{{ProductID: p.ID, Name: p.Name, Price: 10, Quantity: 5, Subtotal: 50}},
	}
	assert.ErrorIs(t, orderRepo.Create(order), domain.ErrInsufficientStock)
}

func TestOrderRepository_ListAndUpdateStatus(t *testing.T) {
	db := newTestDB(t)
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	p := &domain.Product{Name: "Item", Price: 10, Stock: 100}
	require.NoError(t, productRepo.Create(p))

	o1 := &domain.Order{UserID: 1, Total: 10, Status: domain.OrderStatusPending,
		Items: []domain.OrderItem{{ProductID: p.ID, Name: p.Name, Price: 10, Quantity: 1, Subtotal: 10}}}
	o2 := &domain.Order{UserID: 2, Total: 20, Status: domain.OrderStatusPending,
		Items: []domain.OrderItem{{ProductID: p.ID, Name: p.Name, Price: 10, Quantity: 2, Subtotal: 20}}}
	require.NoError(t, orderRepo.Create(o1))
	require.NoError(t, orderRepo.Create(o2))

	adminList, err := orderRepo.FindAll(0, true)
	require.NoError(t, err)
	assert.Len(t, adminList, 2)

	userList, err := orderRepo.FindAll(1, false)
	require.NoError(t, err)
	assert.Len(t, userList, 1)

	require.NoError(t, orderRepo.UpdateStatus(o1.ID, domain.OrderStatusPaid))
	updated, _ := orderRepo.FindByID(o1.ID)
	assert.Equal(t, domain.OrderStatusPaid, updated.Status)

	assert.ErrorIs(t, orderRepo.UpdateStatus(99999, domain.OrderStatusPaid), domain.ErrNotFound)
}
