package seeders_test

import (
	"testing"

	"marketplace-backend/internal/domain"
	"marketplace-backend/internal/utils"
	"marketplace-backend/seeders"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&domain.User{}, &domain.Product{}, &domain.Order{}, &domain.OrderItem{}))
	return db
}

func count(t *testing.T, db *gorm.DB, model interface{}) int64 {
	t.Helper()
	var n int64
	require.NoError(t, db.Model(model).Count(&n).Error)
	return n
}

func TestSeedUsers_CreatesDefaultsAndHashesPasswords(t *testing.T) {
	db := newDB(t)
	require.NoError(t, seeders.SeedUsers(db))

	assert.Equal(t, int64(len(seeders.DefaultAccounts)), count(t, db, &domain.User{}))

	// Admin exists with a bcrypt hash that verifies against the plaintext.
	var admin domain.User
	require.NoError(t, db.Where("email = ?", "admin@marketplace.local").First(&admin).Error)
	assert.Equal(t, domain.RoleAdmin, admin.Role)
	assert.NotEqual(t, "Admin123!", admin.Password)
	assert.True(t, utils.CheckPassword(admin.Password, "Admin123!"))
}

func TestSeedUsers_Idempotent(t *testing.T) {
	db := newDB(t)
	require.NoError(t, seeders.SeedUsers(db))
	require.NoError(t, seeders.SeedUsers(db))
	assert.Equal(t, int64(len(seeders.DefaultAccounts)), count(t, db, &domain.User{}))
}

func TestSeedProducts_CreatesTwentyAndIdempotent(t *testing.T) {
	db := newDB(t)
	require.NoError(t, seeders.SeedProducts(db))
	assert.Equal(t, int64(20), count(t, db, &domain.Product{}))

	// Re-running creates no duplicates.
	require.NoError(t, seeders.SeedProducts(db))
	assert.Equal(t, int64(20), count(t, db, &domain.Product{}))

	// Every product has an image URL.
	var products []domain.Product
	require.NoError(t, db.Find(&products).Error)
	for _, p := range products {
		assert.NotEmpty(t, p.ImageURL)
		assert.Positive(t, p.Price)
	}
}

func TestSeedOrders_Distribution(t *testing.T) {
	db := newDB(t)
	require.NoError(t, seeders.SeedUsers(db))
	require.NoError(t, seeders.SeedProducts(db))
	require.NoError(t, seeders.SeedOrders(db))

	assert.Equal(t, int64(20), count(t, db, &domain.Order{}))

	statusCount := func(s string) int64 {
		var n int64
		require.NoError(t, db.Model(&domain.Order{}).Where("status = ?", s).Count(&n).Error)
		return n
	}
	assert.Equal(t, int64(10), statusCount(domain.OrderStatusPaid))
	assert.Equal(t, int64(5), statusCount(domain.OrderStatusPending))
	assert.Equal(t, int64(5), statusCount(domain.OrderStatusCompleted))

	// Order items were generated automatically with consistent subtotals.
	assert.Positive(t, count(t, db, &domain.OrderItem{}))
	var items []domain.OrderItem
	require.NoError(t, db.Find(&items).Error)
	for _, it := range items {
		assert.Equal(t, it.Price*float64(it.Quantity), it.Subtotal)
	}
}

func TestSeedOrders_SkippedWhenNotEmpty(t *testing.T) {
	db := newDB(t)
	require.NoError(t, seeders.SeedUsers(db))
	require.NoError(t, seeders.SeedProducts(db))
	require.NoError(t, seeders.SeedOrders(db))
	require.NoError(t, seeders.SeedOrders(db)) // second run is a no-op
	assert.Equal(t, int64(20), count(t, db, &domain.Order{}))
}

func TestSeedOrders_RequiresData(t *testing.T) {
	db := newDB(t)
	err := seeders.SeedOrders(db)
	assert.Error(t, err)
}

func TestAutoSeed_PopulatesEmptyTables(t *testing.T) {
	db := newDB(t)
	require.NoError(t, seeders.AutoSeed(db))
	assert.Equal(t, int64(len(seeders.DefaultAccounts)), count(t, db, &domain.User{}))
	assert.Equal(t, int64(20), count(t, db, &domain.Product{}))
	// Orders are intentionally NOT auto-seeded.
	assert.Equal(t, int64(0), count(t, db, &domain.Order{}))
}

func TestAutoSeed_SkipsWhenPopulated(t *testing.T) {
	db := newDB(t)
	require.NoError(t, seeders.SeedUsers(db))
	require.NoError(t, seeders.SeedProducts(db))
	before := count(t, db, &domain.User{})
	require.NoError(t, seeders.AutoSeed(db))
	assert.Equal(t, before, count(t, db, &domain.User{}))
}

func TestRunAllAndBanner(t *testing.T) {
	db := newDB(t)
	require.NoError(t, seeders.RunAll(db))
	assert.Equal(t, int64(20), count(t, db, &domain.Order{}))

	// Banner + admin accessor should not panic.
	assert.Equal(t, "admin@marketplace.local", seeders.AdminAccount().Email)
	seeders.PrintLoginInfo()
}
