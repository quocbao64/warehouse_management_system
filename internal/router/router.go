package router

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/wms/internal/handler"
	"github.com/wms/internal/middleware"
	"go.uber.org/zap"
)

type Router struct {
	engine         *gin.Engine
	authHandler    *handler.AuthHandler
	healthHandler  *handler.HealthHandler
	authMiddleware gin.HandlerFunc
	logger         *zap.Logger
}

func NewRouter(
	authHandler *handler.AuthHandler,
	healthHandler *handler.HealthHandler,
	authMiddleware gin.HandlerFunc,
	logger *zap.Logger,
	mode string,
) *Router {
	// Set Gin mode
	if mode == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()

	return &Router{
		engine:         engine,
		healthHandler:  healthHandler,
		authHandler:    authHandler,
		authMiddleware: authMiddleware,
		logger:         logger,
	}
}

func (r *Router) Setup() *gin.Engine {
	// Global middleware
	r.engine.Use(middleware.Recovery(r.logger))
	r.engine.Use(middleware.Logger(r.logger))
	r.engine.Use(middleware.CORS())
	r.engine.Use(middleware.RequestID())

	// Health check routes (no prefix)
	r.engine.GET("/health", r.healthHandler.Health)
	r.engine.GET("/live", r.healthHandler.Live)
	r.engine.GET("/ready", r.healthHandler.Ready)

	// Swagger documentation (auto-generated)
	r.engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1 routes
	v1 := r.engine.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/login", r.authHandler.Login)
			auth.POST("/logout", r.authMiddleware, r.authHandler.Logout)
			auth.GET("/me", r.authMiddleware, r.authHandler.Me)
		}
	}

	return r.engine
}
