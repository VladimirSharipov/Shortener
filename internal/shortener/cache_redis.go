package shortener

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache wraps a Redis client used to speed up short-code lookups so that
// resolving a popular link doesn't have to hit MongoDB every time.
type Cache struct {
	client *redis.Client
	ttl    time.Duration
}

// NewCache creates a Cache backed by the given Redis address.
func NewCache(addr string, ttl time.Duration) *Cache {
	return &Cache{
		client: redis.NewClient(&redis.Options{Addr: addr}),
		ttl:    ttl,
	}
}

// Get returns the cached original URL for a code, if present.
func (c *Cache) Get(ctx context.Context, code string) (string, bool, error) {
	val, err := c.client.Get(ctx, code).Result()
	if err == redis.Nil {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

// Set caches the original URL for a code with the configured TTL.
func (c *Cache) Set(ctx context.Context, code, originalURL string) error {
	return c.client.Set(ctx, code, originalURL, c.ttl).Err()
}
