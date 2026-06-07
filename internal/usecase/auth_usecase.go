package usecase

import (
	"errors"

	"marketplace-backend/internal/domain"
	"marketplace-backend/internal/utils"
)

type authUsecase struct {
	repo domain.UserRepository
	jwt  *utils.JWTManager
}

// NewAuthUsecase builds the authentication usecase.
func NewAuthUsecase(repo domain.UserRepository, jwt *utils.JWTManager) domain.AuthUsecase {
	return &authUsecase{repo: repo, jwt: jwt}
}

func (u *authUsecase) Register(req domain.RegisterRequest) (*domain.AuthResponse, error) {
	if existing, _ := u.repo.FindByEmail(req.Email); existing != nil {
		return nil, domain.ErrEmailTaken
	}

	hashed, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	role := req.Role
	if role == "" {
		role = domain.RoleCustomer
	}

	user := &domain.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashed,
		Role:     role,
	}
	if err := u.repo.Create(user); err != nil {
		return nil, err
	}

	return u.buildAuthResponse(user)
}

func (u *authUsecase) Login(req domain.LoginRequest) (*domain.AuthResponse, error) {
	user, err := u.repo.FindByEmail(req.Email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, err
	}

	if !utils.CheckPassword(user.Password, req.Password) {
		return nil, domain.ErrInvalidCredentials
	}

	return u.buildAuthResponse(user)
}

func (u *authUsecase) buildAuthResponse(user *domain.User) (*domain.AuthResponse, error) {
	token, err := u.jwt.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}
	return &domain.AuthResponse{Token: token, User: *user}, nil
}
