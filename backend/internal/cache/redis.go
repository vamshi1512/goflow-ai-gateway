package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache provides Redis-backed caching with graceful degradation.
type Cache struct {
	client *redis.Client
}

// NewCache creates a new Redis-backed Cache.
func NewCache(redisURL string) (*Cache, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}

	client := redis.NewClient(opt)
	return &Cache{client: client}, nil
}

// Get retrieves a value from Redis by key.
func (c *Cache) Get(ctx context.Context, key string) (string, error) {
	if !c.isAvailable() {
		return "", nil
	}
	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", nil
		}
		slog.Warn("redis get error", "key", key, "error", err.Error())
		return "", err
	}
	return val, nil
}

// Set stores a value in Redis with a TTL.
func (c *Cache) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	if !c.isAvailable() {
		return nil
	}
	if err := c.client.Set(ctx, key, value, ttl).Err(); err != nil {
		slog.Warn("redis set error", "key", key, "error", err.Error())
		return err
	}
	return nil
}

// Delete removes a value from Redis.
func (c *Cache) Delete(ctx context.Context, key string) error {
	if !c.isAvailable() {
		return nil
	}
	if err := c.client.Del(ctx, key).Err(); err != nil {
		slog.Warn("redis delete error", "key", key, "error", err.Error())
		return err
	}
	return nil
}

// GetCachedResponse retrieves a cached AI response by prompt hash.
func (c *Cache) GetCachedResponse(ctx context.Context, promptHash string) (*string, error) {
	if !c.isAvailable() {
		return nil, nil
	}
	key := "response:" + promptHash
	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		slog.Warn("redis get response error", "key", key, "error", err.Error())
		return nil, err
	}
	return &val, nil
}

// SetCachedResponse caches an AI response by prompt hash.
func (c *Cache) SetCachedResponse(ctx context.Context, promptHash string, response string, ttl time.Duration) error {
	if !c.isAvailable() {
		return nil
	}
	key := "response:" + promptHash
	if err := c.client.Set(ctx, key, response, ttl).Err(); err != nil {
		slog.Warn("redis set response error", "key", key, "error", err.Error())
		return err
	}
	return nil
}

// CheckRateLimit checks if a request is within the rate limit using Redis INCR + EXPIRE.
// Returns whether the request is allowed, remaining requests, and any error.
func (c *Cache) CheckRateLimit(ctx context.Context, key string, limit int, window time.Duration) (allowed bool, remaining int, err error) {
	if !c.isAvailable() {
		return true, limit, nil // Allow all if Redis unavailable
	}

	pipe := c.client.Pipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, window)

	_, err = pipe.Exec(ctx)
	if err != nil {
		slog.Warn("redis ratelimit error", "key", key, "error", err.Error())
		return true, limit, nil // Allow on Redis error (graceful degradation)
	}

	count := int(incr.Val())
	rem := limit - count
	if rem < 0 {
		rem = 0
	}
	return count <= limit, rem, nil
}

// Ping checks Redis connectivity.
func (c *Cache) Ping(ctx context.Context) error {
	if !c.isAvailable() {
		return fmt.Errorf("redis client not available")
	}
	return c.client.Ping(ctx).Err()
}

// Close closes the Redis connection.
func (c *Cache) Close() error {
	if !c.isAvailable() {
		return nil
	}
	return c.client.Close()
}

// HashPrompt generates a SHA256 hash for a prompt + model combination.
func HashPrompt(prompt, model string) string {
	hasher := sha256.New()
	hasher.Write([]byte(prompt + "|" + model))
	return hex.EncodeToString(hasher.Sum(nil))[:32]
}
