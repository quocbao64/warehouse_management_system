package database

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wms/internal/config"
	"go.uber.org/zap"
)

type PostgresDB struct {
	Pool   *pgxpool.Pool
	logger *zap.Logger
}

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

const queryMetaKey contextKey = "query_meta"

type queryMeta struct {
	start time.Time
	sql   string
	args  []any
}

// sqlTracer implements pgx.QueryTracer for SQL logging
type sqlTracer struct {
	logger *zap.Logger
}

func (l *sqlTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	compactSQL := strings.Join(strings.Fields(data.SQL), " ")
	meta := &queryMeta{
		start: time.Now(),
		sql:   compactSQL,
		args:  data.Args,
	}
	return context.WithValue(ctx, queryMetaKey, meta)
}

func (l *sqlTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	meta, _ := ctx.Value(queryMetaKey).(*queryMeta)
	var duration time.Duration
	if meta != nil {
		duration = time.Since(meta.start)
	}

	if data.Err != nil {
		l.logger.Error("SQL Query Failed",
			zap.String("sql", safeSQL(meta)),
			zap.Any("args", safeArgs(meta)),
			zap.Duration("duration", duration),
			zap.Error(data.Err),
		)
	} else {
		l.logger.Info("SQL",
			zap.String("sql", safeSQL(meta)),
			zap.Any("args", safeArgs(meta)),
			zap.Int64("rows", data.CommandTag.RowsAffected()),
			zap.Duration("dur", duration),
		)
	}
}

func safeSQL(meta *queryMeta) string {
	if meta == nil {
		return ""
	}
	return meta.sql
}

func safeArgs(meta *queryMeta) []any {
	if meta == nil {
		return nil
	}
	return meta.args
}

func NewPostgresDB(cfg config.DatabaseConfig, logger *zap.Logger) (*PostgresDB, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
		cfg.SSLMode,
	)

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	// Connection pool settings
	poolConfig.MaxConns = 25
	poolConfig.MinConns = 5
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.MaxConnIdleTime = 30 * time.Minute
	poolConfig.HealthCheckPeriod = 1 * time.Minute

	// Enable SQL logging if configured
	if cfg.LogSQL {
		poolConfig.ConnConfig.Tracer = &sqlTracer{logger: logger}
		logger.Info("SQL query logging enabled")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Test connection
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info("Connected to PostgreSQL database",
		zap.String("host", cfg.Host),
		zap.String("database", cfg.DBName),
	)

	return &PostgresDB{
		Pool:   pool,
		logger: logger,
	}, nil
}

func (db *PostgresDB) Close() {
	db.Pool.Close()
	db.logger.Info("PostgreSQL connection closed")
}

func (db *PostgresDB) Health(ctx context.Context) error {
	return db.Pool.Ping(ctx)
}
