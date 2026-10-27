// Package redis provides Redis client management.
package redis

import (
	"context"
	"fmt"
	"log"
	"time"

	redislib "github.com/redis/go-redis/v9"
)

const (
	_defaultPoolSize     = 10
	_defaultConnAttempts = 10
	_defaultConnTimeout  = time.Second
)

// Redis manages a Redis client and its connection pool.
type Redis struct {
	poolSize     int
	connAttempts int
	connTimeout  time.Duration

	// Client is the underlying Redis client.
	Client *redislib.Client
}

// New creates a Redis client using the provided URL and options.
func New(url string, opts ...Option) (*Redis, error) {
	r := &Redis{
		poolSize:     _defaultPoolSize,
		connAttempts: _defaultConnAttempts,
		connTimeout:  _defaultConnTimeout,
	}

	for _, opt := range opts {
		opt(r)
	}

	if url == "" {
		return nil, fmt.Errorf("redis.New: URL must not be empty")
	}

	if r.poolSize <= 0 {
		return nil, fmt.Errorf("redis.New: pool size must be greater than zero")
	}

	if r.connAttempts <= 0 {
		return nil, fmt.Errorf("redis.New: connection attempts must be greater than zero")
	}

	if r.connTimeout <= 0 {
		return nil, fmt.Errorf("redis.New: connection timeout must be greater than zero")
	}

	clientOptions, err := redislib.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("redis.New: redislib.ParseURL: %w", err)
	}

	clientOptions.PoolSize = r.poolSize

	client := redislib.NewClient(clientOptions)

	var lastErr error

	for attempt := 1; attempt <= r.connAttempts; attempt++ {
		err := client.Ping(context.Background()).Err()
		if err == nil {
			r.Client = client

			return r, nil
		}

		lastErr = err

		log.Printf("redis.New: connection attempt failed, attempts left: %d", r.connAttempts-attempt)

		if attempt < r.connAttempts {
			time.Sleep(r.connTimeout)
		}
	}

	_ = client.Close()

	return nil, fmt.Errorf("redis.New: connection attempts exhausted: %w", lastErr)
}

// Ping verifies that the Redis connection is available.
func (r *Redis) Ping(ctx context.Context) error {
	if r.Client == nil {
		return fmt.Errorf("redis.Redis.Ping: client is nil")
	}

	if err := r.Client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis.Redis.Ping: r.Client.Ping: %w", err)
	}

	return nil
}

// Close closes the Redis client.
func (r *Redis) Close() {
	if r.Client != nil {
		_ = r.Client.Close()
	}
}
