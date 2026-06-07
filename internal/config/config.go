package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from the environment.
type Config struct {
	AppPort    string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPass     string
	DBName     string
	JWTSecret  string
	JWTExpiry  time.Duration
	CORSOrigin string
}

// Load reads configuration from a .env file (if present) and the environment.
func Load() *Config {
	// Ignore the error: in production env vars are injected directly.
	_ = godotenv.Load()

	expiryHours := getEnvInt("JWT_EXPIRY_HOURS", 24)

	return &Config{
		AppPort:    getEnv("APP_PORT", "8080"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPass:     getEnv("DB_PASSWORD", "root"),
		DBName:     getEnv("DB_NAME", "marketplace"),
		JWTSecret:  getEnv("JWT_SECRET", "super-secret-change-me"),
		JWTExpiry:  time.Duration(expiryHours) * time.Hour,
		CORSOrigin: getEnv("CORS_ORIGIN", "*"),
	}
}

// DSN returns the MySQL connection string.
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName,
	)
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
			return n
		}
	}
	return fallback
}
