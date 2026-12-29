package database

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisOptions controla timeouts e pool do cliente Redis.
type RedisOptions struct {
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	PingTimeout  time.Duration
	PoolSize     int
	MaxRetries   int
}

func (o RedisOptions) withDefaults() RedisOptions {
	if o.DialTimeout <= 0 {
		o.DialTimeout = 3 * time.Second
	}
	if o.ReadTimeout <= 0 {
		o.ReadTimeout = 2 * time.Second
	}
	if o.WriteTimeout <= 0 {
		o.WriteTimeout = 2 * time.Second
	}
	if o.PingTimeout <= 0 {
		o.PingTimeout = 5 * time.Second
	}
	if o.PoolSize <= 0 {
		o.PoolSize = 10
	}
	if o.MaxRetries <= 0 {
		o.MaxRetries = 2
	}
	return o
}

// NewRedisClient interpreta REDIS_URL, configura o cliente e valida a conexão.
// Erros de parsing não incluem a URL para evitar vazamento de credenciais em logs.
func NewRedisClient(ctx context.Context, redisURL string, opts RedisOptions) (*redis.Client, error) {
	if strings.TrimSpace(redisURL) == "" {
		return nil, errors.New("REDIS_URL é obrigatória")
	}
	opts = opts.withDefaults()

	parsed, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, errors.New("REDIS_URL inválida para o cliente Redis")
	}
	parsed.DialTimeout = opts.DialTimeout
	parsed.ReadTimeout = opts.ReadTimeout
	parsed.WriteTimeout = opts.WriteTimeout
	parsed.PoolSize = opts.PoolSize
	parsed.MaxRetries = opts.MaxRetries

	client := redis.NewClient(parsed)

	pingCtx, cancel := context.WithTimeout(ctx, opts.PingTimeout)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("conectar ao Redis: %w", err)
	}
	return client, nil
}
