package usecase_test

import (
	"testing"
	"time"

	"marketplace-backend/internal/domain"
	"marketplace-backend/internal/usecase"
	"marketplace-backend/internal/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newJWT() *utils.JWTManager {
	return utils.NewJWTManager("test-secret", time.Hour)
}

func TestAuth_RegisterSuccess(t *testing.T) {
	repo := new(MockUserRepository)
	uc := usecase.NewAuthUsecase(repo, newJWT())

	repo.On("FindByEmail", "new@test.com").Return(nil, domain.ErrNotFound)
	repo.On("Create", mock.AnythingOfType("*domain.User")).Return(nil)

	res, err := uc.Register(domain.RegisterRequest{Name: "New", Email: "new@test.com", Password: "secret123"})
	require.NoError(t, err)
	assert.NotEmpty(t, res.Token)
	assert.Equal(t, domain.RoleCustomer, res.User.Role)
	repo.AssertExpectations(t)
}

func TestAuth_RegisterEmailTaken(t *testing.T) {
	repo := new(MockUserRepository)
	uc := usecase.NewAuthUsecase(repo, newJWT())

	repo.On("FindByEmail", "taken@test.com").Return(&domain.User{ID: 1, Email: "taken@test.com"}, nil)

	_, err := uc.Register(domain.RegisterRequest{Name: "Dup", Email: "taken@test.com", Password: "secret123"})
	assert.ErrorIs(t, err, domain.ErrEmailTaken)
}

func TestAuth_LoginSuccess(t *testing.T) {
	repo := new(MockUserRepository)
	uc := usecase.NewAuthUsecase(repo, newJWT())

	hash, _ := utils.HashPassword("secret123")
	repo.On("FindByEmail", "user@test.com").Return(&domain.User{ID: 1, Email: "user@test.com", Password: hash, Role: domain.RoleCustomer}, nil)

	res, err := uc.Login(domain.LoginRequest{Email: "user@test.com", Password: "secret123"})
	require.NoError(t, err)
	assert.NotEmpty(t, res.Token)
}

func TestAuth_LoginWrongPassword(t *testing.T) {
	repo := new(MockUserRepository)
	uc := usecase.NewAuthUsecase(repo, newJWT())

	hash, _ := utils.HashPassword("correct")
	repo.On("FindByEmail", "user@test.com").Return(&domain.User{ID: 1, Email: "user@test.com", Password: hash}, nil)

	_, err := uc.Login(domain.LoginRequest{Email: "user@test.com", Password: "wrong-pass"})
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
}

func TestAuth_LoginUserNotFound(t *testing.T) {
	repo := new(MockUserRepository)
	uc := usecase.NewAuthUsecase(repo, newJWT())

	repo.On("FindByEmail", "ghost@test.com").Return(nil, domain.ErrNotFound)

	_, err := uc.Login(domain.LoginRequest{Email: "ghost@test.com", Password: "whatever1"})
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
}
