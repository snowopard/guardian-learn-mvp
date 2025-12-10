package database

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
	prefix string
}

func NewRedisCache(client *redis.Client, prefix string) *RedisCache {
	return &RedisCache{
		client: client,
		prefix: prefix,
	}
}

func (c *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	jsonData, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	fullKey := c.prefix + key
	return c.client.Set(ctx, fullKey, jsonData, ttl).Err()
}

func (c *RedisCache) Get(ctx context.Context, key string, target interface{}) (bool, error) {
	fullKey := c.prefix + key
	data, err := c.client.Get(ctx, fullKey).Result()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to get from cache: %w", err)
	}

	if err := json.Unmarshal([]byte(data), target); err != nil {
		return false, fmt.Errorf("failed to unmarshal cached value: %w", err)
	}

	return true, nil
}

func (c *RedisCache) Delete(ctx context.Context, key string) error {
	fullKey := c.prefix + key
	return c.client.Del(ctx, fullKey).Err()
}

func (c *RedisCache) Clear(ctx context.Context) error {
	pattern := c.prefix + "*"
	keys, err := c.client.Keys(ctx, pattern).Result()
	if err != nil {
		return fmt.Errorf("failed to get cache keys: %w", err)
	}

	if len(keys) > 0 {
		return c.client.Del(ctx, keys...).Err()
	}

	return nil
}

func (c *RedisCache) Increment(ctx context.Context, key string) (int64, error) {
	fullKey := c.prefix + key
	return c.client.Incr(ctx, fullKey).Result()
}

func (c *RedisCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
	fullKey := c.prefix + key
	return c.client.Expire(ctx, fullKey, ttl).Err()
}

// Rate limiting implementation
func (c *RedisCache) CheckRateLimit(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	fullKey := c.prefix + "ratelimit:" + key

	// Use Redis transactions for atomic operations
	pipe := c.client.TxPipeline()

	// Increment counter
	incr := pipe.Incr(ctx, fullKey)

	// Set expiry if key is new
	pipe.ExpireNX(ctx, fullKey, window)

	// Execute transaction
	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("rate limit check failed: %w", err)
	}

	// Check if limit exceeded
	count := incr.Val()
	return count <= int64(limit), nil
}

// Distributed lock implementation
func (c *RedisCache) AcquireLock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	fullKey := c.prefix + "lock:" + key
	return c.client.SetNX(ctx, fullKey, "1", ttl).Result()
}

func (c *RedisCache) ReleaseLock(ctx context.Context, key string) error {
	fullKey := c.prefix + "lock:" + key
	return c.client.Del(ctx, fullKey).Err()
}

// Cache statistics
func (c *RedisCache) GetStats(ctx context.Context) (map[string]interface{}, error) {
	info, err := c.client.Info(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get Redis info: %w", err)
	}

	stats := make(map[string]interface{})

	// Parse Redis INFO output
	stats["version"] = extractInfoField(info, "redis_version")
	stats["uptime_days"] = extractInfoField(info, "uptime_in_days")
	stats["connected_clients"] = extractInfoField(info, "connected_clients")
	stats["used_memory_human"] = extractInfoField(info, "used_memory_human")
	stats["total_connections_received"] = extractInfoField(info, "total_connections_received")
	stats["total_commands_processed"] = extractInfoField(info, "total_commands_processed")

	// Get keys count
	pattern := c.prefix + "*"
	keys, err := c.client.Keys(ctx, pattern).Result()
	if err == nil {
		stats["cache_keys"] = len(keys)
	}

	return stats, nil
}

func extractInfoField(info, field string) string {
	lines := []rune(info)
	for i := 0; i < len(lines); {
		line := ""
		for i < len(lines) && lines[i] != '\n' {
			line += string(lines[i])
			i++
		}
		i++ // Skip newline

		if len(line) > len(field)+1 && line[:len(field)] == field && line[len(field)] == ':' {
			return line[len(field)+1:]
		}
	}
	return ""
}
