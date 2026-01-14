package router

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/wms/internal/handler"
	"github.com/wms/internal/middleware"
	"go.uber.org/zap"
)

// Handlers groups all HTTP handlers used by the router.
type Handlers struct {
	Auth    *handler.AuthHandler
	Health  *handler.HealthHandler
	Product *handler.ProductHandler
}

// Middleware groups all middlewares that router depends on.
type Middleware struct {
	Auth gin.HandlerFunc
}

type Router struct {
	engine *gin.Engine
	logger *zap.Logger
}

// NewRouter creates a new Router with base configuration (logger, mode).
func NewRouter(logger *zap.Logger, mode string) *Router {
	// Set Gin mode
	if mode == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()

	return &Router{
		engine: engine,
		logger: logger,
	}
}

// Setup registers all routes using provided handlers and middleware.
func (r *Router) Setup(h Handlers, m Middleware) *gin.Engine {
	// Global middleware
	r.engine.Use(middleware.Recovery(r.logger))
	r.engine.Use(middleware.Logger(r.logger))
	r.engine.Use(middleware.CORS())
	r.engine.Use(middleware.RequestID())

	// Health check routes (no prefix)
	if h.Health != nil {
		r.engine.GET("/health", h.Health.Health)
		r.engine.GET("/live", h.Health.Live)
		r.engine.GET("/ready", h.Health.Ready)
	}

	// Swagger documentation (auto-generated)
	r.engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1 routes
	v1 := r.engine.Group("/api/v1")
	{
		// Auth routes
		if h.Auth != nil {
			authGroup := v1.Group("/auth")
			{
				authGroup.POST("/login", h.Auth.Login)
				// Các route cần auth dùng middleware.Auth nếu được cấu hình
				if m.Auth != nil {
					authGroup.POST("/logout", m.Auth, h.Auth.Logout)
					authGroup.GET("/me", m.Auth, h.Auth.Me)
				} else {
					authGroup.POST("/logout", h.Auth.Logout)
					authGroup.GET("/me", h.Auth.Me)
				}
			}
		}

		// Product routes
		if h.Product != nil {
			product := v1.Group("/products")
			{
				// Protect write operations bằng auth middleware nếu có
				adminGuard := middleware.RequireRoles("ADMIN")
				product.POST("", m.Auth, adminGuard, h.Product.CreateProduct)
				product.PUT("/:id", m.Auth, adminGuard, h.Product.UpdateProduct)
				product.DELETE("/:id", m.Auth, adminGuard, h.Product.DeleteProduct)
				product.GET("/:id/stock", m.Auth, adminGuard, h.Product.GetStock)
				product.POST("/:id/stock", m.Auth, adminGuard, h.Product.SetStock)

				// Public/read endpoints
				product.GET("", h.Product.ListProducts)
				product.GET("/:id", h.Product.GetProduct)

				productStock := product.Group("/stock")
				{
					productStock.GET("/:id", h.Product.GetStock)
					productStock.GET("/sku/:sku", h.Product.GetStockBySKU)
					productStock.GET("/category/:category_id", h.Product.GetStockByCategory)
					productStock.GET("/category/:category_id/sku/:sku", h.Product.GetStockByCategoryAndSKU)
					productStock.GET("/category/:category_id/product-name/:product_name", h.Product.GetStockByCategoryAndProductName)
				}
			}
		}
	}

	return r.engine
}
