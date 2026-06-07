package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"marketplace-backend/internal/domain"
	"marketplace-backend/internal/middleware"

	delivery "marketplace-backend/internal/delivery/http"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func init() { gin.SetMode(gin.TestMode) }

// ---- Mocks ----

type MockAuthUsecase struct{ mock.Mock }

func (m *MockAuthUsecase) Register(req domain.RegisterRequest) (*domain.AuthResponse, error) {
	args := m.Called(req)
	if r, ok := args.Get(0).(*domain.AuthResponse); ok {
		return r, args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *MockAuthUsecase) Login(req domain.LoginRequest) (*domain.AuthResponse, error) {
	args := m.Called(req)
	if r, ok := args.Get(0).(*domain.AuthResponse); ok {
		return r, args.Error(1)
	}
	return nil, args.Error(1)
}

type MockProductUsecase struct{ mock.Mock }

func (m *MockProductUsecase) Create(req domain.ProductRequest) (*domain.Product, error) {
	args := m.Called(req)
	if p, ok := args.Get(0).(*domain.Product); ok {
		return p, args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *MockProductUsecase) List(f domain.ProductFilter) ([]domain.Product, int64, error) {
	args := m.Called(f)
	return args.Get(0).([]domain.Product), args.Get(1).(int64), args.Error(2)
}
func (m *MockProductUsecase) Get(id uint) (*domain.Product, error) {
	args := m.Called(id)
	if p, ok := args.Get(0).(*domain.Product); ok {
		return p, args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *MockProductUsecase) Update(id uint, req domain.ProductRequest) (*domain.Product, error) {
	args := m.Called(id, req)
	if p, ok := args.Get(0).(*domain.Product); ok {
		return p, args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *MockProductUsecase) Delete(id uint) error { return m.Called(id).Error(0) }

type MockOrderUsecase struct{ mock.Mock }

func (m *MockOrderUsecase) Create(userID uint, req domain.OrderRequest) (*domain.Order, error) {
	args := m.Called(userID, req)
	if o, ok := args.Get(0).(*domain.Order); ok {
		return o, args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *MockOrderUsecase) List(userID uint, isAdmin bool) ([]domain.Order, error) {
	args := m.Called(userID, isAdmin)
	return args.Get(0).([]domain.Order), args.Error(1)
}
func (m *MockOrderUsecase) Get(id, userID uint, isAdmin bool) (*domain.Order, error) {
	args := m.Called(id, userID, isAdmin)
	if o, ok := args.Get(0).(*domain.Order); ok {
		return o, args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *MockOrderUsecase) UpdateStatus(id uint, status string) (*domain.Order, error) {
	args := m.Called(id, status)
	if o, ok := args.Get(0).(*domain.Order); ok {
		return o, args.Error(1)
	}
	return nil, args.Error(1)
}

// ---- helpers ----

func performJSON(r http.Handler, method, path string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// injectAuth seeds gin context with auth values, simulating the middleware.
func injectAuth(userID uint, role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(middleware.CtxUserID, userID)
		c.Set(middleware.CtxRole, role)
		c.Next()
	}
}

// ---- Auth handler tests ----

func TestAuthHandler_LoginSuccess(t *testing.T) {
	uc := new(MockAuthUsecase)
	h := delivery.NewAuthHandler(uc)
	r := gin.New()
	r.POST("/login", h.Login)

	uc.On("Login", mock.Anything).Return(&domain.AuthResponse{Token: "tok"}, nil)

	w := performJSON(r, http.MethodPost, "/login", domain.LoginRequest{Email: "a@b.com", Password: "secret123"})
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "tok")
}

func TestAuthHandler_LoginInvalid(t *testing.T) {
	uc := new(MockAuthUsecase)
	h := delivery.NewAuthHandler(uc)
	r := gin.New()
	r.POST("/login", h.Login)

	uc.On("Login", mock.Anything).Return(nil, domain.ErrInvalidCredentials)

	w := performJSON(r, http.MethodPost, "/login", domain.LoginRequest{Email: "a@b.com", Password: "wrongpass"})
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthHandler_LoginValidationError(t *testing.T) {
	uc := new(MockAuthUsecase)
	h := delivery.NewAuthHandler(uc)
	r := gin.New()
	r.POST("/login", h.Login)

	w := performJSON(r, http.MethodPost, "/login", map[string]string{"email": "not-an-email"})
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandler_RegisterSuccess(t *testing.T) {
	uc := new(MockAuthUsecase)
	h := delivery.NewAuthHandler(uc)
	r := gin.New()
	r.POST("/register", h.Register)

	uc.On("Register", mock.Anything).Return(&domain.AuthResponse{Token: "tok"}, nil)

	w := performJSON(r, http.MethodPost, "/register", domain.RegisterRequest{Name: "Al", Email: "a@b.com", Password: "secret123"})
	assert.Equal(t, http.StatusCreated, w.Code)
}

// ---- Product handler tests ----

func TestProductHandler_List(t *testing.T) {
	uc := new(MockProductUsecase)
	h := delivery.NewProductHandler(uc)
	r := gin.New()
	r.GET("/products", h.List)

	uc.On("List", mock.Anything).Return([]domain.Product{{ID: 1, Name: "X"}}, int64(1), nil)

	w := performJSON(r, http.MethodGet, "/products", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "X")
}

func TestProductHandler_GetNotFound(t *testing.T) {
	uc := new(MockProductUsecase)
	h := delivery.NewProductHandler(uc)
	r := gin.New()
	r.GET("/products/:id", h.Get)

	uc.On("Get", uint(5)).Return(nil, domain.ErrNotFound)

	w := performJSON(r, http.MethodGet, "/products/5", nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestProductHandler_Create(t *testing.T) {
	uc := new(MockProductUsecase)
	h := delivery.NewProductHandler(uc)
	r := gin.New()
	r.POST("/products", h.Create)

	uc.On("Create", mock.Anything).Return(&domain.Product{ID: 1, Name: "New"}, nil)

	w := performJSON(r, http.MethodPost, "/products", domain.ProductRequest{Name: "New", Price: 10, Stock: 1})
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestProductHandler_CreateValidationError(t *testing.T) {
	uc := new(MockProductUsecase)
	h := delivery.NewProductHandler(uc)
	r := gin.New()
	r.POST("/products", h.Create)

	w := performJSON(r, http.MethodPost, "/products", domain.ProductRequest{Name: ""})
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestProductHandler_Update(t *testing.T) {
	uc := new(MockProductUsecase)
	h := delivery.NewProductHandler(uc)
	r := gin.New()
	r.PUT("/products/:id", h.Update)

	uc.On("Update", uint(1), mock.Anything).Return(&domain.Product{ID: 1, Name: "Up"}, nil)

	w := performJSON(r, http.MethodPut, "/products/1", domain.ProductRequest{Name: "Up", Price: 5, Stock: 1})
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestProductHandler_Delete(t *testing.T) {
	uc := new(MockProductUsecase)
	h := delivery.NewProductHandler(uc)
	r := gin.New()
	r.DELETE("/products/:id", h.Delete)

	uc.On("Delete", uint(1)).Return(nil)

	w := performJSON(r, http.MethodDelete, "/products/1", nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

// ---- Order handler tests ----

func TestOrderHandler_Create(t *testing.T) {
	uc := new(MockOrderUsecase)
	h := delivery.NewOrderHandler(uc)
	r := gin.New()
	r.POST("/orders", injectAuth(1, domain.RoleCustomer), h.Create)

	uc.On("Create", uint(1), mock.Anything).Return(&domain.Order{ID: 1, Total: 20}, nil)

	w := performJSON(r, http.MethodPost, "/orders", domain.OrderRequest{Items: []domain.OrderItemRequest{{ProductID: 1, Quantity: 2}}})
	require.Equal(t, http.StatusCreated, w.Code)
}

func TestOrderHandler_CreateInsufficientStock(t *testing.T) {
	uc := new(MockOrderUsecase)
	h := delivery.NewOrderHandler(uc)
	r := gin.New()
	r.POST("/orders", injectAuth(1, domain.RoleCustomer), h.Create)

	uc.On("Create", uint(1), mock.Anything).Return(nil, domain.ErrInsufficientStock)

	w := performJSON(r, http.MethodPost, "/orders", domain.OrderRequest{Items: []domain.OrderItemRequest{{ProductID: 1, Quantity: 2}}})
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestOrderHandler_List(t *testing.T) {
	uc := new(MockOrderUsecase)
	h := delivery.NewOrderHandler(uc)
	r := gin.New()
	r.GET("/orders", injectAuth(1, domain.RoleCustomer), h.List)

	uc.On("List", uint(1), false).Return([]domain.Order{{ID: 1}}, nil)

	w := performJSON(r, http.MethodGet, "/orders", nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestOrderHandler_UpdateStatus(t *testing.T) {
	uc := new(MockOrderUsecase)
	h := delivery.NewOrderHandler(uc)
	r := gin.New()
	r.PUT("/orders/:id/status", injectAuth(1, domain.RoleAdmin), h.UpdateStatus)

	uc.On("UpdateStatus", uint(1), domain.OrderStatusPaid).Return(&domain.Order{ID: 1, Status: domain.OrderStatusPaid}, nil)

	w := performJSON(r, http.MethodPut, "/orders/1/status", domain.UpdateOrderStatusRequest{Status: domain.OrderStatusPaid})
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestOrderHandler_UpdateStatusNotFound(t *testing.T) {
	uc := new(MockOrderUsecase)
	h := delivery.NewOrderHandler(uc)
	r := gin.New()
	r.PUT("/orders/:id/status", injectAuth(1, domain.RoleAdmin), h.UpdateStatus)

	uc.On("UpdateStatus", uint(9), domain.OrderStatusPaid).Return(nil, domain.ErrNotFound)

	w := performJSON(r, http.MethodPut, "/orders/9/status", domain.UpdateOrderStatusRequest{Status: domain.OrderStatusPaid})
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestOrderHandler_UpdateStatusValidation(t *testing.T) {
	uc := new(MockOrderUsecase)
	h := delivery.NewOrderHandler(uc)
	r := gin.New()
	r.PUT("/orders/:id/status", injectAuth(1, domain.RoleAdmin), h.UpdateStatus)

	w := performJSON(r, http.MethodPut, "/orders/1/status", map[string]string{"status": "bogus"})
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestOrderHandler_GetFound(t *testing.T) {
	uc := new(MockOrderUsecase)
	h := delivery.NewOrderHandler(uc)
	r := gin.New()
	r.GET("/orders/:id", injectAuth(1, domain.RoleCustomer), h.Get)

	uc.On("Get", uint(1), uint(1), false).Return(&domain.Order{ID: 1}, nil)

	w := performJSON(r, http.MethodGet, "/orders/1", nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestOrderHandler_GetForbidden(t *testing.T) {
	uc := new(MockOrderUsecase)
	h := delivery.NewOrderHandler(uc)
	r := gin.New()
	r.GET("/orders/:id", injectAuth(5, domain.RoleCustomer), h.Get)

	uc.On("Get", uint(2), uint(5), false).Return(nil, domain.ErrForbidden)

	w := performJSON(r, http.MethodGet, "/orders/2", nil)
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestOrderHandler_GetBadID(t *testing.T) {
	uc := new(MockOrderUsecase)
	h := delivery.NewOrderHandler(uc)
	r := gin.New()
	r.GET("/orders/:id", injectAuth(1, domain.RoleCustomer), h.Get)

	w := performJSON(r, http.MethodGet, "/orders/abc", nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestOrderHandler_CreateValidation(t *testing.T) {
	uc := new(MockOrderUsecase)
	h := delivery.NewOrderHandler(uc)
	r := gin.New()
	r.POST("/orders", injectAuth(1, domain.RoleCustomer), h.Create)

	w := performJSON(r, http.MethodPost, "/orders", domain.OrderRequest{Items: nil})
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandler_RegisterEmailTaken(t *testing.T) {
	uc := new(MockAuthUsecase)
	h := delivery.NewAuthHandler(uc)
	r := gin.New()
	r.POST("/register", h.Register)

	uc.On("Register", mock.Anything).Return(nil, domain.ErrEmailTaken)

	w := performJSON(r, http.MethodPost, "/register", domain.RegisterRequest{Name: "Al", Email: "a@b.com", Password: "secret123"})
	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestProductHandler_UpdateNotFound(t *testing.T) {
	uc := new(MockProductUsecase)
	h := delivery.NewProductHandler(uc)
	r := gin.New()
	r.PUT("/products/:id", h.Update)

	uc.On("Update", uint(9), mock.Anything).Return(nil, domain.ErrNotFound)

	w := performJSON(r, http.MethodPut, "/products/9", domain.ProductRequest{Name: "XY", Price: 1, Stock: 1})
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestProductHandler_DeleteNotFound(t *testing.T) {
	uc := new(MockProductUsecase)
	h := delivery.NewProductHandler(uc)
	r := gin.New()
	r.DELETE("/products/:id", h.Delete)

	uc.On("Delete", uint(9)).Return(domain.ErrNotFound)

	w := performJSON(r, http.MethodDelete, "/products/9", nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestProductHandler_GetSuccess(t *testing.T) {
	uc := new(MockProductUsecase)
	h := delivery.NewProductHandler(uc)
	r := gin.New()
	r.GET("/products/:id", h.Get)

	uc.On("Get", uint(1)).Return(&domain.Product{ID: 1, Name: "Yo"}, nil)

	w := performJSON(r, http.MethodGet, "/products/1", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Yo")
}

func TestProductHandler_BadID(t *testing.T) {
	uc := new(MockProductUsecase)
	h := delivery.NewProductHandler(uc)
	r := gin.New()
	r.GET("/products/:id", h.Get)

	w := performJSON(r, http.MethodGet, "/products/xyz", nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
