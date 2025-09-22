package redis

import (
	"github.com/ose-micro/core/logger"
	"github.com/ose-micro/core/tracing"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	User     string `mapstructure:"user"`
	DB       int    `mapstructure:"db"`
}

type Client struct {
	rdb    *redis.Client
	log    logger.Logger
	tracer tracing.Tracer
}

// New creates a new ose-redis client
func New(cfg Config, log logger.Logger, tracer tracing.Tracer) *Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
		Username: cfg.User,
	})
	return &Client{rdb: rdb, log: log, tracer: tracer}
}
