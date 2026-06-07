package http

import (
	"errors"
	"net/http"

	"marketplace-backend/internal/domain"
	"marketplace-backend/internal/middleware"
	"marketplace-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// OrderHandler handles order endpoints.
type OrderHandler struct {
	usecase domain.OrderUsecase
}

// NewOrderHandler builds an OrderHandler.
func NewOrderHandler(usecase domain.OrderUsecase) *OrderHandler {
	return &OrderHandler{usecase: usecase}
}

// Create handles POST /api/orders.
func (h *OrderHandler) Create(c *gin.Context) {
	var req domain.OrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := utils.ValidateStruct(req); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	userID := currentUserID(c)
	order, err := h.usecase.Create(userID, req)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInsufficientStock):
			utils.Fail(c, http.StatusUnprocessableEntity, err.Error())
		case errors.Is(err, domain.ErrNotFound):
			utils.Fail(c, http.StatusNotFound, "a product in the order was not found")
		case errors.Is(err, domain.ErrEmptyOrder):
			utils.Fail(c, http.StatusBadRequest, err.Error())
		default:
			utils.Fail(c, http.StatusInternalServerError, "failed to create order")
		}
		return
	}
	utils.OK(c, http.StatusCreated, "order created", order)
}

// List handles GET /api/orders.
func (h *OrderHandler) List(c *gin.Context) {
	userID := currentUserID(c)
	isAdmin := currentRole(c) == domain.RoleAdmin
	orders, err := h.usecase.List(userID, isAdmin)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "failed to fetch orders")
		return
	}
	utils.OK(c, http.StatusOK, "orders fetched", orders)
}

// Get handles GET /api/orders/:id.
func (h *OrderHandler) Get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid order id")
		return
	}
	userID := currentUserID(c)
	isAdmin := currentRole(c) == domain.RoleAdmin
	order, err := h.usecase.Get(id, userID, isAdmin)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			utils.Fail(c, http.StatusNotFound, "order not found")
		case errors.Is(err, domain.ErrForbidden):
			utils.Fail(c, http.StatusForbidden, err.Error())
		default:
			utils.Fail(c, http.StatusInternalServerError, "failed to fetch order")
		}
		return
	}
	utils.OK(c, http.StatusOK, "order fetched", order)
}

// UpdateStatus handles PUT /api/orders/:id/status (admin).
func (h *OrderHandler) UpdateStatus(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid order id")
		return
	}
	var req domain.UpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := utils.ValidateStruct(req); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	order, err := h.usecase.UpdateStatus(id, req.Status)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			utils.Fail(c, http.StatusNotFound, "order not found")
		case errors.Is(err, domain.ErrInvalidStatus):
			utils.Fail(c, http.StatusBadRequest, err.Error())
		default:
			utils.Fail(c, http.StatusInternalServerError, "failed to update order status")
		}
		return
	}
	utils.OK(c, http.StatusOK, "order status updated", order)
}

func currentUserID(c *gin.Context) uint {
	if v, ok := c.Get(middleware.CtxUserID); ok {
		if id, ok := v.(uint); ok {
			return id
		}
	}
	return 0
}

func currentRole(c *gin.Context) string {
	if v, ok := c.Get(middleware.CtxRole); ok {
		if role, ok := v.(string); ok {
			return role
		}
	}
	return ""
}
