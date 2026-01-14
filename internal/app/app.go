package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/wms/internal/config"
	"github.com/wms/internal/router"
	"github.com/wms/pkg/cache"
	"github.com/wms/pkg/database"
	"github.com/wms/pkg/logger"
	"github.com/wms/pkg/messaging"
	"go.uber.org/zap"
)

// App holds all application dependencies
type App struct {
	Config *config.Config
	Logger *zap.Logger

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
	logger, err := zap.NewProduction()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}
	app.Logger = logger

	app.Logger.Info("Initializing application...")

	// Initialize PostgreSQL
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
	if err := kafkaClient.EnsureTopicExists(topicCtx, "product", 3, 1); err != nil {
		app.Logger.Warn("Failed to ensure Kafka topic exists", zap.Error(err))
	}

	// Build dependency graph
	app.buildDependencies()

	app.Logger.Info("Application initialized successfully")
	return app, nil
}

func (a *App) buildDependencies() {
	// Repositories

	// Services

	// Router (hiện chưa dùng App làm entrypoint chính, nên chỉ khởi tạo cơ bản)
	a.Router = router.NewRouter(a.Logger, a.Config.Server.Mode)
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
