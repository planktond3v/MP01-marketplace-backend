package http

import (
	"errors"
	"net/http"

	"marketplace-backend/internal/domain"
	"marketplace-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// AuthHandler handles authentication endpoints.
type AuthHandler struct {
	usecase domain.AuthUsecase
}

// NewAuthHandler builds an AuthHandler.
func NewAuthHandler(usecase domain.AuthUsecase) *AuthHandler {
	return &AuthHandler{usecase: usecase}
}

// Register handles POST /api/auth/register.
func (h *AuthHandler) Register(c *gin.Context) {
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := utils.ValidateStruct(req); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.usecase.Register(req)
	if err != nil {
		if errors.Is(err, domain.ErrEmailTaken) {
			utils.Fail(c, http.StatusConflict, err.Error())
			return
		}
		utils.Fail(c, http.StatusInternalServerError, "failed to register")
		return
	}
	utils.OK(c, http.StatusCreated, "registration successful", res)
}

// Login handles POST /api/auth/login.
func (h *AuthHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := utils.ValidateStruct(req); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.usecase.Login(req)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			utils.Fail(c, http.StatusUnauthorized, err.Error())
			return
		}
		utils.Fail(c, http.StatusInternalServerError, "failed to login")
		return
	}
	utils.OK(c, http.StatusOK, "login successful", res)
}
