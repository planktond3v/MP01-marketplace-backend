package http

import (
	"errors"
	"net/http"
	"strconv"

	"marketplace-backend/internal/domain"
	"marketplace-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// ProductHandler handles product endpoints.
type ProductHandler struct {
	usecase domain.ProductUsecase
}

// NewProductHandler builds a ProductHandler.
func NewProductHandler(usecase domain.ProductUsecase) *ProductHandler {
	return &ProductHandler{usecase: usecase}
}

// List handles GET /api/products.
func (h *ProductHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "12"))
	filter := domain.ProductFilter{
		Search:   c.Query("search"),
		Category: c.Query("category"),
		Page:     page,
		Limit:    limit,
	}

	products, total, err := h.usecase.List(filter)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "failed to fetch products")
		return
	}
	meta := gin.H{"page": filter.Page, "limit": filter.Limit, "total": total}
	utils.OKMeta(c, http.StatusOK, "products fetched", products, meta)
}

// Get handles GET /api/products/:id.
func (h *ProductHandler) Get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid product id")
		return
	}
	product, err := h.usecase.Get(id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			utils.Fail(c, http.StatusNotFound, "product not found")
			return
		}
		utils.Fail(c, http.StatusInternalServerError, "failed to fetch product")
		return
	}
	utils.OK(c, http.StatusOK, "product fetched", product)
}

// Create handles POST /api/products (admin).
func (h *ProductHandler) Create(c *gin.Context) {
	var req domain.ProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := utils.ValidateStruct(req); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	product, err := h.usecase.Create(req)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "failed to create product")
		return
	}
	utils.OK(c, http.StatusCreated, "product created", product)
}

// Update handles PUT /api/products/:id (admin).
func (h *ProductHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid product id")
		return
	}
	var req domain.ProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := utils.ValidateStruct(req); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	product, err := h.usecase.Update(id, req)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			utils.Fail(c, http.StatusNotFound, "product not found")
			return
		}
		utils.Fail(c, http.StatusInternalServerError, "failed to update product")
		return
	}
	utils.OK(c, http.StatusOK, "product updated", product)
}

// Delete handles DELETE /api/products/:id (admin).
func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid product id")
		return
	}
	if err := h.usecase.Delete(id); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			utils.Fail(c, http.StatusNotFound, "product not found")
			return
		}
		utils.Fail(c, http.StatusInternalServerError, "failed to delete product")
		return
	}
	utils.OK(c, http.StatusOK, "product deleted", nil)
}

func parseID(c *gin.Context) (uint, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
