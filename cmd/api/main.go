package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wms/internal/config"
	"github.com/wms/internal/handler"
	"github.com/wms/internal/middleware"
	"github.com/wms/internal/repository"
	"github.com/wms/internal/router"
	"github.com/wms/internal/service"
	"github.com/wms/pkg/auth"
	"github.com/wms/pkg/cache"
	"github.com/wms/pkg/database"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	_ "github.com/wms/docs" // Swagger docs
)

// @title           WMS - Warehouse Management System API
// @version         1.0
// @description     RESTful API with authentication using PostgreSQL, Redis, and JWT.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.wms.local/support
// @contact.email  support@wms.local

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer {your_token}" (without quotes).

// @schemes http https

// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("Failed to load configuration: %v", err))
	}

	// Initialize logger with configured level
	logger := initLogger(cfg.Server.LogLevel)
	defer logger.Sync()

	logger.Info("Starting WMS API Server...")

	// Redis required for auth sessions
	if !cfg.Redis.Enabled {
		logger.Fatal("Redis must be enabled for authentication sessions")
	}

	// Initialize PostgreSQL
	db, err := database.NewPostgresDB(cfg.Database, logger)
	if err != nil {
		logger.Fatal("Failed to connect to PostgreSQL", zap.Error(err))
	}
	defer db.Close()

	// Initialize Redis
	redisCache, err := cache.NewRedisCache(cfg.Redis, logger)
	if err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisCache.Close()

	// Initialize JWT manager
	tokenTTL := time.Duration(cfg.Auth.AccessTokenTTLMinutes) * time.Minute
	jwtManager := auth.NewJWTManager(cfg.Auth.JWTSecret, tokenTTL, "wms-api")

	// Initialize layers
	userRepo := repository.NewUserRepository(db, logger)
	authService := service.NewAuthService(userRepo, redisCache, jwtManager, logger)
	authHandler := handler.NewAuthHandler(authService, logger)
	healthHandler := handler.NewHealthHandler(db, redisCache)

	// Product stack
	productRepo := repository.NewProductRepository(db, logger)
	productService := service.NewProductService(productRepo, redisCache)
	productHandler := handler.NewProductHandler(productService, logger)

	// Auth middleware
	authMW := middleware.AuthMiddleware(jwtManager, redisCache, logger)

	// Setup router
	r := router.NewRouter(logger, cfg.Server.Mode)
	engine := r.Setup(router.Handlers{
		Auth:    authHandler,
		Health:  healthHandler,
		Product: productHandler,
	}, router.Middleware{
		Auth: authMW,
	})

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      engine,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logger.Info("Server is running",
			zap.String("port", cfg.Server.Port),
			zap.String("mode", cfg.Server.Mode),
			zap.String("swagger", fmt.Sprintf("http://localhost:%s/swagger/index.html", cfg.Server.Port)),
		)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited gracefully")
}

func initLogger(level string) *zap.Logger {
	zapLevel := zap.InfoLevel
	if parsed, err := zapcore.ParseLevel(level); err == nil {
		zapLevel = parsed
	}

	config := zap.Config{
		Level:       zap.NewAtomicLevelAt(zapLevel),
		Development: true,
		Encoding:    "console",
		EncoderConfig: zapcore.EncoderConfig{
			TimeKey:        "time",
			LevelKey:       "level",
			NameKey:        "logger",
			CallerKey:      "caller",
			FunctionKey:    zapcore.OmitKey,
			MessageKey:     "msg",
			StacktraceKey:  "stacktrace",
			LineEnding:     zapcore.DefaultLineEnding,
			EncodeLevel:    zapcore.CapitalColorLevelEncoder,
			EncodeTime:     zapcore.ISO8601TimeEncoder,
			EncodeDuration: zapcore.StringDurationEncoder,
			EncodeCaller:   zapcore.ShortCallerEncoder,
		},
		OutputPaths:      []string{"stdout"},
		ErrorOutputPaths: []string{"stderr"},
	}

	logger, err := config.Build()
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize logger: %v", err))
	}

	return logger
}
