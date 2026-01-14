package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/wms/internal/config"
	"go.uber.org/zap"
)

type RedisCache struct {
	client    *redis.Client
	logger    *zap.Logger
	cacheTime time.Duration
}

func NewRedisCache(cfg config.RedisConfig, logger *zap.Logger) (*RedisCache, error) {
	cacheTime, _ := time.ParseDuration(strconv.Itoa(cfg.CacheTime) + "s")
	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     10,
		MinIdleConns: 5,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		IdleTimeout:  cacheTime,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := client.Ping(ctx).Result(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	logger.Info("Connected to Redis",
		zap.String("host", cfg.Host),
		zap.String("port", cfg.Port),
	)

	return &RedisCache{
		client:    client,
		logger:    logger,
		cacheTime: cacheTime,
	}, nil
}

func (r *RedisCache) Close() error {
	r.logger.Info("Redis connection closed")
	return r.client.Close()
}

func (r *RedisCache) Set(ctx context.Context, key string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	if err := r.client.Set(ctx, key, data, r.cacheTime).Err(); err != nil {
		return fmt.Errorf("failed to set cache: %w", err)
	}

	return nil
}

func (r *RedisCache) Get(ctx context.Context, key string, dest interface{}) error {
	data, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return fmt.Errorf("key not found: %s", key)
		}
		return fmt.Errorf("failed to get cache: %w", err)
	}

	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("failed to unmarshal value: %w", err)
	}

	return nil
}

func (r *RedisCache) Delete(ctx context.Context, keys ...string) error {
	if err := r.client.Del(ctx, keys...).Err(); err != nil {
		return fmt.Errorf("failed to delete cache: %w", err)
	}
	return nil
}

func (r *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	result, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check key existence: %w", err)
	}
	return result > 0, nil
}

func (r *RedisCache) SetWithTags(ctx context.Context, key string, value interface{}, tags ...string) error {
	if err := r.Set(ctx, key, value); err != nil {
		return err
	}

	// Add key to tag sets for cache invalidation
	for _, tag := range tags {
		tagKey := fmt.Sprintf("tag:%s", tag)
		if err := r.client.SAdd(ctx, tagKey, key).Err(); err != nil {
			r.logger.Warn("Failed to add key to tag set",
				zap.String("key", key),
				zap.String("tag", tag),
				zap.Error(err),
			)
		}
	}

	return nil
}

func (r *RedisCache) InvalidateByTag(ctx context.Context, tag string) error {
	tagKey := fmt.Sprintf("tag:%s", tag)

	keys, err := r.client.SMembers(ctx, tagKey).Result()
	if err != nil {
		return fmt.Errorf("failed to get keys for tag: %w", err)
	}

	if len(keys) > 0 {
		if err := r.client.Del(ctx, keys...).Err(); err != nil {
			return fmt.Errorf("failed to delete keys: %w", err)
		}
	}

	// Delete the tag set itself
	if err := r.client.Del(ctx, tagKey).Err(); err != nil {
		return fmt.Errorf("failed to delete tag set: %w", err)
	}

	return nil
}

func (r *RedisCache) Health(ctx context.Context) error {
	_, err := r.client.Ping(ctx).Result()
	return err
}
