package utils_test

import (
	"testing"
	"time"

	"marketplace-backend/internal/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPasswordHashAndCheck(t *testing.T) {
	hash, err := utils.HashPassword("mypassword")
	require.NoError(t, err)
	assert.NotEqual(t, "mypassword", hash)
	assert.True(t, utils.CheckPassword(hash, "mypassword"))
	assert.False(t, utils.CheckPassword(hash, "wrong"))
}

func TestJWTGenerateAndValidate(t *testing.T) {
	mgr := utils.NewJWTManager("secret", time.Hour)

	token, err := mgr.Generate(42, "user@test.com", "admin")
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	claims, err := mgr.Validate(token)
	require.NoError(t, err)
	assert.Equal(t, uint(42), claims.UserID)
	assert.Equal(t, "admin", claims.Role)
}

func TestJWTValidateInvalid(t *testing.T) {
	mgr := utils.NewJWTManager("secret", time.Hour)
	_, err := mgr.Validate("not-a-token")
	assert.Error(t, err)
}

func TestJWTValidateExpired(t *testing.T) {
	mgr := utils.NewJWTManager("secret", -time.Hour)
	token, err := mgr.Generate(1, "a@b.com", "customer")
	require.NoError(t, err)
	_, err = mgr.Validate(token)
	assert.Error(t, err)
}

type sample struct {
	Email string `validate:"required,email"`
}

func TestValidateStruct(t *testing.T) {
	assert.NoError(t, utils.ValidateStruct(sample{Email: "a@b.com"}))
	assert.Error(t, utils.ValidateStruct(sample{Email: "bad"}))
}
