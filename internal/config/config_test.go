package config_test

import (
	"testing"

	"marketplace-backend/internal/config"
	"marketplace-backend/internal/domain"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestAutoMigrate(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, config.AutoMigrate(db))
	assert.True(t, db.Migrator().HasTable(&domain.User{}))
	assert.True(t, db.Migrator().HasTable(&domain.Product{}))
	assert.True(t, db.Migrator().HasTable(&domain.Order{}))
	assert.True(t, db.Migrator().HasTable(&domain.OrderItem{}))
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_PORT", "")
	cfg := config.Load()
	assert.Equal(t, "8080", cfg.AppPort)
	assert.Equal(t, "3306", cfg.DBPort)
	assert.NotZero(t, cfg.JWTExpiry)
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("APP_PORT", "9090")
	t.Setenv("DB_HOST", "db.internal")
	t.Setenv("JWT_EXPIRY_HOURS", "12")

	cfg := config.Load()
	assert.Equal(t, "9090", cfg.AppPort)
	assert.Equal(t, "db.internal", cfg.DBHost)
	assert.Equal(t, float64(12), cfg.JWTExpiry.Hours())
}

func TestDSN(t *testing.T) {
	cfg := &config.Config{
		DBUser: "root", DBPass: "pass", DBHost: "localhost", DBPort: "3306", DBName: "shop",
	}
	dsn := cfg.DSN()
	assert.Contains(t, dsn, "root:pass@tcp(localhost:3306)/shop")
	assert.Contains(t, dsn, "parseTime=True")
}
