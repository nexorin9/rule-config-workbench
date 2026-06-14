package store

import (
	"context"
	"fmt"
	"log"
	"math"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client      *redis.Client
	hitCount    int64
	missCount   int64
	maxRetries  int
	enableLog  bool
}

// NewRedisStore creates a new Redis store with connection pooling and health check
func NewRedisStore(addr string) (*RedisStore, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     "",
		DB:           0,
		PoolSize:     20,
		MinIdleConns: 5,
		MaxRetries:   3,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolTimeout:  4 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}

	return &RedisStore{
		client:     client,
		maxRetries: 3,
		enableLog:  true,
	}, nil
}

// Close closes the Redis connection
func (s *RedisStore) Close() error {
	return s.client.Close()
}

// Ping checks Redis connectivity
func (s *RedisStore) Ping() error {
	return s.client.Ping(context.Background()).Err()
}

// withRetry executes a function with exponential backoff retry
func (s *RedisStore) withRetry(ctx context.Context, fn func() error) error {
	var lastErr error
	for attempt := 0; attempt < s.maxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(math.Pow(2, float64(attempt))) * 100 * time.Millisecond
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}
		lastErr = fn()
		if lastErr == nil {
			return nil
		}
		if s.enableLog {
			s.Logf("redis attempt %d failed: %v", attempt+1, lastErr)
		}
	}
	return fmt.Errorf("redis operation failed after %d attempts: %w", s.maxRetries, lastErr)
}

// GetCachedRule retrieves a cached rule by key
func (s *RedisStore) GetCachedRule(key string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var result string
	err := s.withRetry(ctx, func() error {
		val, err := s.client.Get(ctx, "rule:"+key).Result()
		if err == redis.Nil {
			atomic.AddInt64(&s.missCount, 1)
			result = ""
			return nil
		}
		if err != nil {
			return err
		}
		atomic.AddInt64(&s.hitCount, 1)
		result = val
		return nil
	})
	return result, err
}

// SetCachedRule stores a rule in cache with TTL (24 hours default)
func (s *RedisStore) SetCachedRule(key, value string, ttl time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if ttl == 0 {
		ttl = 24 * time.Hour
	}

	return s.withRetry(ctx, func() error {
		return s.client.Set(ctx, "rule:"+key, value, ttl).Err()
	})
}

// InvalidateRuleCache removes a rule from cache
func (s *RedisStore) InvalidateRuleCache(key string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	return s.withRetry(ctx, func() error {
		return s.client.Del(ctx, "rule:"+key).Err()
	})
}

// GetBulkCachedRules retrieves multiple cached rules by keys
func (s *RedisStore) GetBulkCachedRules(keys []string) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result := make(map[string]string)
	if len(keys) == 0 {
		return result, nil
	}

	pipe := s.client.Pipeline()
	cmds := make(map[string]*redis.StringCmd)

	for _, key := range keys {
		cmds[key] = pipe.Get(ctx, "rule:"+key)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		// Check if partial results are available
	}

	for key, cmd := range cmds {
		val, err := cmd.Result()
		if err == redis.Nil {
			atomic.AddInt64(&s.missCount, 1)
			continue
		}
		if err != nil {
			atomic.AddInt64(&s.missCount, 1)
			continue
		}
		atomic.AddInt64(&s.hitCount, 1)
		result[key] = val
	}

	return result, nil
}

// SetBulkCachedRules stores multiple rules in cache
func (s *RedisStore) SetBulkCachedRules(rules map[string]string, ttl time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if len(rules) == 0 {
		return nil
	}

	if ttl == 0 {
		ttl = 24 * time.Hour
	}

	pipe := s.client.Pipeline()
	for key, value := range rules {
		pipe.Set(ctx, "rule:"+key, value, ttl)
	}

	_, err := pipe.Exec(ctx)
	return err
}

// InvalidateBulkCache removes multiple rules from cache
func (s *RedisStore) InvalidateBulkCache(keys []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if len(keys) == 0 {
		return nil
	}

	pipe := s.client.Pipeline()
	for _, key := range keys {
		pipe.Del(ctx, "rule:"+key)
	}

	_, err := pipe.Exec(ctx)
	return err
}

// GetCacheStats returns cache hit/miss statistics
func (s *RedisStore) GetCacheStats() (hits, misses int64, hitRate float64) {
	hits = atomic.LoadInt64(&s.hitCount)
	misses = atomic.LoadInt64(&s.missCount)
	total := hits + misses
	if total > 0 {
		hitRate = float64(hits) / float64(total) * 100
	}
	return
}

// LogCacheStats logs cache hit rate
func (s *RedisStore) LogCacheStats() {
	hits, misses, hitRate := s.GetCacheStats()
	s.Logf("cache stats - hits: %d, misses: %d, hit rate: %.2f%%", hits, misses, hitRate)
}

// IsAvailable checks if Redis is available (for fallback decision)
func (s *RedisStore) IsAvailable() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	err := s.client.Ping(ctx).Err()
	return err == nil
}

// Logf logs formatted messages
func (s *RedisStore) Logf(format string, args ...interface{}) {
	if s.enableLog {
		log.Printf("[store/redis] "+format, args...)
	}
}