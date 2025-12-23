package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/wms/internal/config"
	"github.com/wms/internal/handler"
	"github.com/wms/internal/repository"
	"github.com/wms/internal/router"
	"github.com/wms/internal/service"
	"github.com/wms/pkg/cache"
	"github.com/wms/pkg/database"
	"github.com/wms/pkg/logger"
	"github.com/wms/pkg/messaging"
)

// App holds all application dependencies
type App struct {
	Config *config.Config
	Logger logger.Logger

	// Infrastructure
	DB    *database.PostgresDB
	Cache *cache.RedisCache
	Kafka *messaging.KafkaClient

	// HTTP Server
	Server *http.Server
	Router *router.Router
}

// New creates a new application instance with all dependencies
func New(ctx context.Context) (*App, error) {
	app := &App{}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	app.Config = cfg

	// Initialize logger
	log := logger.NewFromEnv()
	app.Logger = log

	log.Info("Initializing application...")

	// Initialize PostgreSQL
	zapLogger, _ := log.(*logger.Logger)
	_ = zapLogger // For libraries that need zap.Logger directly

	db, err := database.NewPostgresDB(cfg.Database, nil) // Pass nil, will update
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}
	app.DB = db

	// Initialize Redis
	redisCache, err := cache.NewRedisCache(cfg.Redis, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}
	app.Cache = redisCache

	// Initialize Kafka
	kafkaClient, err := messaging.NewKafkaClient(cfg.Kafka, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Kafka: %w", err)
	}
	app.Kafka = kafkaClient

	// Ensure Kafka topics exist
	topicCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := kafkaClient.EnsureTopicExists(topicCtx, cfg.Kafka.TopicProduct, 3, 1); err != nil {
		log.Warn("Failed to ensure Kafka topic exists", logger.Error(err))
	}

	// Build dependency graph
	app.buildDependencies()

	log.Info("Application initialized successfully")
	return app, nil
}

func (a *App) buildDependencies() {
	// Repositories
	productRepo := repository.NewProductRepository(a.DB, nil)

	// Services
	productService := service.NewProductService(productRepo, a.Cache, a.Kafka, nil)

	// Handlers
	productHandler := handler.NewProductHandler(productService, nil)
	healthHandler := handler.NewHealthHandler(a.DB, a.Cache)

	// Router
	a.Router = router.NewRouter(productHandler, healthHandler, nil, a.Config.Server.Mode)

	// HTTP Server
	a.Server = &http.Server{
		Addr:         fmt.Sprintf(":%s", a.Config.Server.Port),
		Handler:      a.Router.Setup(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

// Start starts the HTTP server
func (a *App) Start() error {
	a.Logger.Info("Starting server",
		logger.String("port", a.Config.Server.Port),
		logger.String("mode", a.Config.Server.Mode),
	)
	return a.Server.ListenAndServe()
}

// Shutdown gracefully shuts down the application
func (a *App) Shutdown(ctx context.Context) error {
	a.Logger.Info("Shutting down application...")

	// Shutdown HTTP server
	if err := a.Server.Shutdown(ctx); err != nil {
		a.Logger.Error("Failed to shutdown HTTP server", logger.Error(err))
	}

	// Close Kafka
	if a.Kafka != nil {
		if err := a.Kafka.Close(); err != nil {
			a.Logger.Error("Failed to close Kafka", logger.Error(err))
		}
	}

	// Close Redis
	if a.Cache != nil {
		if err := a.Cache.Close(); err != nil {
			a.Logger.Error("Failed to close Redis", logger.Error(err))
		}
	}

	// Close Database
	if a.DB != nil {
		a.DB.Close()
	}

	// Sync logger
	a.Logger.Sync()

	a.Logger.Info("Application shutdown complete")
	return nil
}
