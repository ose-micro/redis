package redis

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// Set stores a key-value pair with a TTL
func (c *Client) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	ctx, span := c.tracer.Start(ctx, "redis.Set",
		trace.WithAttributes(
			attribute.String("redis.key", key),
			attribute.String("redis.op", "set"),
		),
	)
	defer span.End()

	err := c.rdb.Set(ctx, key, value, ttl).Err()
	if err != nil {
		c.log.Error("redis set failed", "key", key, "error", err)
		span.RecordError(err)
	}
	return err
}

// Get retrieves a value by key
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	ctx, span := c.tracer.Start(ctx, "redis.Get",
		trace.WithAttributes(
			attribute.String("redis.key", key),
			attribute.String("redis.op", "get"),
		),
	)
	defer span.End()

	val, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		c.log.Error("redis get failed", "key", key, "error", err)
		span.RecordError(err)
		return "", err
	}
	return val, nil
}

// Del deletes a key
func (c *Client) Del(ctx context.Context, key string) error {
	ctx, span := c.tracer.Start(ctx, "redis.Del",
		trace.WithAttributes(
			attribute.String("redis.key", key),
			attribute.String("redis.op", "del"),
		),
	)
	defer span.End()

	err := c.rdb.Del(ctx, key).Err()
	if err != nil {
		c.log.Error("redis del failed", "key", key, "error", err)
		span.RecordError(err)
	}
	return err
}

// Exists checks if a key exists
func (c *Client) Exists(ctx context.Context, key string) (bool, error) {
	ctx, span := c.tracer.Start(ctx, "redis.Exists",
		trace.WithAttributes(
			attribute.String("redis.key", key),
			attribute.String("redis.op", "exists"),
		),
	)
	defer span.End()

	n, err := c.rdb.Exists(ctx, key).Result()
	if err != nil {
		c.log.Error("redis exists failed", "key", key, "error", err)
		span.RecordError(err)
		return false, err
	}
	return n > 0, nil
}

// Close shuts down the client
func (c *Client) Close() error {
	return c.rdb.Close()
}
