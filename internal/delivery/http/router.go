package http

import (
	"net/http"

	"marketplace-backend/internal/config"
	"marketplace-backend/internal/domain"
	"marketplace-backend/internal/middleware"
	"marketplace-backend/internal/repository"
	"marketplace-backend/internal/usecase"
	"marketplace-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NewRouter wires repositories, usecases, handlers and routes together.
func NewRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	jwtManager := utils.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiry)

	// Repositories
	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// Usecases
	authUC := usecase.NewAuthUsecase(userRepo, jwtManager)
	productUC := usecase.NewProductUsecase(productRepo)
	orderUC := usecase.NewOrderUsecase(orderRepo, productRepo)

	// Handlers
	authH := NewAuthHandler(authUC)
	productH := NewProductHandler(productUC)
	orderH := NewOrderHandler(orderUC)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS(cfg.CORSOrigin))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authH.Register)
			auth.POST("/login", authH.Login)
		}

		products := api.Group("/products")
		{
			products.GET("", productH.List)
			products.GET("/:id", productH.Get)

			admin := products.Group("")
			admin.Use(middleware.Auth(jwtManager), middleware.AdminOnly())
			{
				admin.POST("", productH.Create)
				admin.PUT("/:id", productH.Update)
				admin.DELETE("/:id", productH.Delete)
			}
		}

		orders := api.Group("/orders")
		orders.Use(middleware.Auth(jwtManager))
		{
			orders.POST("", orderH.Create)
			orders.GET("", orderH.List)
			orders.GET("/:id", orderH.Get)
			orders.PUT("/:id/status", middleware.AdminOnly(), orderH.UpdateStatus)
		}
	}

	return r
}

// Ensure domain is referenced for status enums used elsewhere.
var _ = domain.OrderStatusPending
