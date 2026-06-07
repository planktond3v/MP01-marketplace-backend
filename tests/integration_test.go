package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"marketplace-backend/internal/config"
	delivery "marketplace-backend/internal/delivery/http"
	"marketplace-backend/internal/domain"
	"marketplace-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// testServer bundles the router and helpers used across integration scenarios.
type testServer struct {
	router *gin.Engine
	db     *gorm.DB
	cfg    *config.Config
}

func setup(t *testing.T) *testServer {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&domain.User{}, &domain.Product{}, &domain.Order{}, &domain.OrderItem{}))
	// Isolate state between runs.
	for _, tbl := range []string{"order_items", "orders", "products", "users"} {
		db.Exec("DELETE FROM " + tbl)
	}

	cfg := &config.Config{JWTSecret: "integration-secret", JWTExpiry: time.Hour, CORSOrigin: "*"}
	return &testServer{router: delivery.NewRouter(db, cfg), db: db, cfg: cfg}
}

func (s *testServer) request(t *testing.T, method, path, token string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)
	return w
}

// token issues a JWT directly so admin scenarios don't depend on registration.
func (s *testServer) token(t *testing.T, userID uint, role string) string {
	t.Helper()
	mgr := utils.NewJWTManager(s.cfg.JWTSecret, s.cfg.JWTExpiry)
	tok, err := mgr.Generate(userID, "user@test.com", role)
	require.NoError(t, err)
	return tok
}

func decodeData(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var resp utils.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, _ := resp.Data.(map[string]interface{})
	return data
}

// ---- Auth ----

func TestIntegration_LoginSuccess(t *testing.T) {
	s := setup(t)

	reg := s.request(t, http.MethodPost, "/api/auth/register", "", domain.RegisterRequest{
		Name: "Cust", Email: "cust@test.com", Password: "secret123",
	})
	require.Equal(t, http.StatusCreated, reg.Code)

	login := s.request(t, http.MethodPost, "/api/auth/login", "", domain.LoginRequest{
		Email: "cust@test.com", Password: "secret123",
	})
	require.Equal(t, http.StatusOK, login.Code)
	assert.NotEmpty(t, decodeData(t, login)["token"])
}

func TestIntegration_LoginFailed(t *testing.T) {
	s := setup(t)

	s.request(t, http.MethodPost, "/api/auth/register", "", domain.RegisterRequest{
		Name: "Cust", Email: "cust2@test.com", Password: "secret123",
	})

	login := s.request(t, http.MethodPost, "/api/auth/login", "", domain.LoginRequest{
		Email: "cust2@test.com", Password: "wrong-password",
	})
	assert.Equal(t, http.StatusUnauthorized, login.Code)
}

// ---- Products ----

func TestIntegration_ProductCRUD(t *testing.T) {
	s := setup(t)
	admin := s.token(t, 1, domain.RoleAdmin)

	// Create
	create := s.request(t, http.MethodPost, "/api/products", admin, domain.ProductRequest{
		Name: "Laptop", Description: "Fast", Price: 1000, Stock: 5, Category: "Electronics",
	})
	require.Equal(t, http.StatusCreated, create.Code)
	id := uint(decodeData(t, create)["id"].(float64))
	assert.NotZero(t, id)

	// Get
	get := s.request(t, http.MethodGet, "/api/products/1", "", nil)
	require.Equal(t, http.StatusOK, get.Code)
	assert.Equal(t, "Laptop", decodeData(t, get)["name"])

	// Update
	upd := s.request(t, http.MethodPut, "/api/products/1", admin, domain.ProductRequest{
		Name: "Laptop Pro", Price: 1500, Stock: 3, Category: "Electronics",
	})
	require.Equal(t, http.StatusOK, upd.Code)
	assert.Equal(t, "Laptop Pro", decodeData(t, upd)["name"])

	// Delete
	del := s.request(t, http.MethodDelete, "/api/products/1", admin, nil)
	require.Equal(t, http.StatusOK, del.Code)

	// Confirm gone
	gone := s.request(t, http.MethodGet, "/api/products/1", "", nil)
	assert.Equal(t, http.StatusNotFound, gone.Code)
}

func TestIntegration_ProductCreateForbiddenForCustomer(t *testing.T) {
	s := setup(t)
	customer := s.token(t, 2, domain.RoleCustomer)

	res := s.request(t, http.MethodPost, "/api/products", customer, domain.ProductRequest{
		Name: "Hack", Price: 1, Stock: 1,
	})
	assert.Equal(t, http.StatusForbidden, res.Code)
}

// ---- Orders ----

func TestIntegration_CreateOrderAndUpdateStatus(t *testing.T) {
	s := setup(t)
	admin := s.token(t, 1, domain.RoleAdmin)
	customer := s.token(t, 2, domain.RoleCustomer)

	// Admin seeds a product.
	create := s.request(t, http.MethodPost, "/api/products", admin, domain.ProductRequest{
		Name: "Mug", Price: 50, Stock: 10, Category: "Lifestyle",
	})
	require.Equal(t, http.StatusCreated, create.Code)
	productID := uint(decodeData(t, create)["id"].(float64))

	// Customer creates an order.
	order := s.request(t, http.MethodPost, "/api/orders", customer, domain.OrderRequest{
		Items: []domain.OrderItemRequest{{ProductID: productID, Quantity: 2}},
	})
	require.Equal(t, http.StatusCreated, order.Code)
	orderData := decodeData(t, order)
	assert.Equal(t, float64(100), orderData["total"])
	orderID := uint(orderData["id"].(float64))

	// Customer lists own orders.
	list := s.request(t, http.MethodGet, "/api/orders", customer, nil)
	require.Equal(t, http.StatusOK, list.Code)

	// Admin updates the status.
	status := s.request(t, http.MethodPut, "/api/orders/1/status", admin, domain.UpdateOrderStatusRequest{
		Status: domain.OrderStatusPaid,
	})
	require.Equal(t, http.StatusOK, status.Code)
	assert.Equal(t, domain.OrderStatusPaid, decodeData(t, status)["status"])

	// Customer cannot update status.
	forbidden := s.request(t, http.MethodPut, "/api/orders/1/status", customer, domain.UpdateOrderStatusRequest{
		Status: domain.OrderStatusShipped,
	})
	assert.Equal(t, http.StatusForbidden, forbidden.Code)
	_ = orderID
}

func TestIntegration_OrderRequiresAuth(t *testing.T) {
	s := setup(t)
	res := s.request(t, http.MethodGet, "/api/orders", "", nil)
	assert.Equal(t, http.StatusUnauthorized, res.Code)
}
