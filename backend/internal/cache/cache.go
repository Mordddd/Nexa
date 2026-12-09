package cache

import (
	"context"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache is used for rate limiting, payment temp state, container status
// and frequently accessed marketplace data. It is NEVER the source of
// truth for financial records.
type Cache interface {
	Incr(ctx context.Context, key string, ttl time.Duration) (int64, error)
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, ttl time.Duration) error
	Del(ctx context.Context, key string) error
	Close() error
}

type memEntry struct {
	val string
	exp time.Time
	n   int64
}

type MemoryCache struct {
	mu sync.Mutex
	m  map[string]*memEntry
}

func NewMemory() *MemoryCache { return &MemoryCache{m: map[string]*memEntry{}} }

func (c *MemoryCache) Incr(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	e, ok := c.m[key]
	if !ok || (!e.exp.IsZero() && now.After(e.exp)) {
		e = &memEntry{exp: now.Add(ttl)}
		c.m[key] = e
	}
	e.n++
	return e.n, nil
}
func (c *MemoryCache) Get(ctx context.Context, key string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[key]
	if !ok || (!e.exp.IsZero() && time.Now().After(e.exp)) {
		return "", redis.Nil
	}
	return e.val, nil
}
func (c *MemoryCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	exp := time.Time{}
	if ttl > 0 {
		exp = time.Now().Add(ttl)
	}
	c.m[key] = &memEntry{val: value, exp: exp}
	return nil
}
func (c *MemoryCache) Del(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.m, key)
	return nil
}
func (c *MemoryCache) Close() error { return nil }

type RedisCache struct{ client *redis.Client }

func NewRedis(url string) (*RedisCache, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	cl := redis.NewClient(opt)
	if err := cl.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}
	return &RedisCache{client: cl}, nil
}
func (c *RedisCache) Incr(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	n, err := c.client.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if n == 1 {
		c.client.Expire(ctx, key, ttl)
	}
	return n, nil
}
func (c *RedisCache) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}
func (c *RedisCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return c.client.Set(ctx, key, value, ttl).Err()
}
func (c *RedisCache) Del(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}
func (c *RedisCache) Close() error { return c.client.Close() }

// New returns a Redis cache when REDIS_URL is set and reachable,
// otherwise an in-memory fallback (documented in README).
func New(redisURL string) Cache {
	if redisURL != "" {
		if rc, err := NewRedis(redisURL); err == nil {
			return rc
		}
	}
	return NewMemory()
}
