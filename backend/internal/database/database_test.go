package database

import (
	"context"
	"strings"
	"testing"
)

func TestNewPostgresPoolEmptyURL(t *testing.T) {
	t.Parallel()

	_, err := NewPostgresPool(context.Background(), "   ", PostgresOptions{})
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("erro = %v, esperado erro citando DATABASE_URL", err)
	}
}

func TestNewPostgresPoolInvalidURLNaoVazaSegredo(t *testing.T) {
	t.Parallel()

	const secret = "senha-super-secreta-postgres"
	_, err := NewPostgresPool(context.Background(), "postgresql://user:"+secret+"@%zz/invalido", PostgresOptions{})
	if err == nil {
		t.Fatal("esperado erro para URL inválida")
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("mensagem de erro vazou segredo: %q", err.Error())
	}
}

func TestNewRedisClientEmptyURL(t *testing.T) {
	t.Parallel()

	_, err := NewRedisClient(context.Background(), "", RedisOptions{})
	if err == nil || !strings.Contains(err.Error(), "REDIS_URL") {
		t.Fatalf("erro = %v, esperado erro citando REDIS_URL", err)
	}
}

func TestNewRedisClientInvalidURLNaoVazaSegredo(t *testing.T) {
	t.Parallel()

	const secret = "senha-super-secreta-redis"
	_, err := NewRedisClient(context.Background(), "redis://:"+secret+"@%zz/0", RedisOptions{})
	if err == nil {
		t.Fatal("esperado erro para URL inválida")
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("mensagem de erro vazou segredo: %q", err.Error())
	}
}

func TestOptionsDefaults(t *testing.T) {
	t.Parallel()

	pg := (PostgresOptions{}).withDefaults()
	if pg.MaxConns != 10 || pg.MinConns != 0 || pg.ConnectTimeout <= 0 || pg.PingTimeout <= 0 {
		t.Errorf("defaults PostgreSQL inesperados: %+v", pg)
	}
	rd := (RedisOptions{}).withDefaults()
	if rd.PoolSize != 10 || rd.MaxRetries != 2 || rd.DialTimeout <= 0 || rd.ReadTimeout <= 0 || rd.WriteTimeout <= 0 || rd.PingTimeout <= 0 {
		t.Errorf("defaults Redis inesperados: %+v", rd)
	}
}
