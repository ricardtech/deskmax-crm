package database

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestIntegracaoPostgresRedis executa contra infraestrutura real somente quando
// TEST_DATABASE_URL e TEST_REDIS_URL estão definidas (ex.: banco de teste no srv01br).
func TestIntegracaoPostgresRedis(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	redisURL := os.Getenv("TEST_REDIS_URL")
	if dbURL == "" || redisURL == "" {
		t.Skip("TEST_DATABASE_URL/TEST_REDIS_URL não definidas; teste de integração ignorado")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := NewPostgresPool(ctx, dbURL, PostgresOptions{MaxConns: 2, MinConns: 0})
	if err != nil {
		t.Fatalf("NewPostgresPool() erro: %v", err)
	}
	defer pool.Close()

	pingCtx, cancelPing := context.WithTimeout(ctx, 5*time.Second)
	defer cancelPing()
	if err := pool.Ping(pingCtx); err != nil {
		t.Fatalf("Ping PostgreSQL erro: %v", err)
	}

	client, err := NewRedisClient(ctx, redisURL, RedisOptions{PoolSize: 2, MaxRetries: 1})
	if err != nil {
		t.Fatalf("NewRedisClient() erro: %v", err)
	}
	defer func() { _ = client.Close() }()

	key := "deskmax:test:ping:" + time.Now().Format("20060102150405.000000000")
	if err := client.Set(ctx, key, "ok", 10*time.Second).Err(); err != nil {
		t.Fatalf("SET Redis erro: %v", err)
	}
	defer func() { _ = client.Del(context.Background(), key).Err() }()

	got, err := client.Get(ctx, key).Result()
	if err != nil {
		t.Fatalf("GET Redis erro: %v", err)
	}
	if got != "ok" {
		t.Errorf("GET Redis = %q, esperado ok", got)
	}
}
