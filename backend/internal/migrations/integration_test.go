package migrations

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ricardtech/deskmax-crm/backend/internal/database"
)

func integrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL não definida; teste de integração ignorado")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := database.NewPostgresPool(ctx, dbURL, database.PostgresOptions{MaxConns: 5, MinConns: 0})
	if err != nil {
		t.Fatalf("NewPostgresPool(): %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func resetPublicSchema(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE`); err != nil {
		t.Fatalf("remover schema public: %v", err)
	}
	if _, err := pool.Exec(ctx, `CREATE SCHEMA public`); err != nil {
		t.Fatalf("recriar schema public: %v", err)
	}
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func countApplied(results []Result) int {
	n := 0
	for _, r := range results {
		if r.Applied {
			n++
		}
	}
	return n
}

// TestMigrationsIntegracao valida aplicação real das migrations no banco de teste.
func TestMigrationsIntegracao(t *testing.T) {
	pool := integrationPool(t)
	logger := discardLogger()

	t.Run("aplica do zero e cria schema esperado", func(t *testing.T) {
		resetPublicSchema(t, pool)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		results, err := Apply(ctx, pool, logger)
		if err != nil {
			t.Fatalf("Apply(): %v", err)
		}
		if len(results) != 5 || countApplied(results) != 5 {
			t.Fatalf("results = %+v, esperado 5 migrations aplicadas", results)
		}

		var tables int
		if err := pool.QueryRow(ctx, `
			SELECT count(*) FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name IN (
				'tenants','users','whatsapp_instances','queues','contacts','tickets',
				'messages','kanban_lanes','kanban_cards','knowledge_documents','campaigns',
				'flows','auth_sessions','quick_replies','schema_migrations'
			)`).Scan(&tables); err != nil {
			t.Fatalf("contar tabelas: %v", err)
		}
		if tables != 15 {
			t.Errorf("tabelas encontradas = %d, esperado 15", tables)
		}

		var registered int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&registered); err != nil {
			t.Fatalf("contar schema_migrations: %v", err)
		}
		if registered != 5 {
			t.Errorf("schema_migrations = %d linhas, esperado 5", registered)
		}

		var fkCount int
		if err := pool.QueryRow(ctx, `
			SELECT count(*) FROM information_schema.table_constraints
			WHERE table_schema = 'public' AND table_name = 'flows' AND constraint_type = 'FOREIGN KEY'`).Scan(&fkCount); err != nil {
			t.Fatalf("consultar FK de flows: %v", err)
		}
		if fkCount != 1 {
			t.Errorf("FKs em flows = %d, esperado 1", fkCount)
		}
	})

	t.Run("segunda execucao e idempotente", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		results, err := Apply(ctx, pool, logger)
		if err != nil {
			t.Fatalf("Apply() segunda execução: %v", err)
		}
		if len(results) != 5 || countApplied(results) != 0 {
			t.Errorf("results = %+v, esperado nenhuma migration nova", results)
		}
	})

	t.Run("checksum divergente bloqueia execucao", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		original, err := List()
		if err != nil {
			t.Fatalf("List(): %v", err)
		}
		if _, err := pool.Exec(ctx, `UPDATE schema_migrations SET checksum = repeat('0', 64) WHERE version = '0000'`); err != nil {
			t.Fatalf("adulterar checksum: %v", err)
		}
		_, applyErr := Apply(ctx, pool, logger)
		if applyErr == nil || !strings.Contains(applyErr.Error(), "checksum divergente") {
			t.Errorf("erro = %v, esperado checksum divergente", applyErr)
		}
		if _, err := pool.Exec(ctx, `UPDATE schema_migrations SET checksum = $1 WHERE version = '0000'`, original[0].Checksum); err != nil {
			t.Fatalf("restaurar checksum: %v", err)
		}
		if _, err := Apply(ctx, pool, logger); err != nil {
			t.Errorf("Apply() após restaurar checksum: %v", err)
		}
	})

	t.Run("execucao concorrente com advisory lock", func(t *testing.T) {
		resetPublicSchema(t, pool)
		const workers = 2
		type outcome struct {
			applied int
			err     error
		}
		resultsCh := make(chan outcome, workers)
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				res, err := Apply(ctx, pool, logger)
				resultsCh <- outcome{applied: countApplied(res), err: err}
			}()
		}
		wg.Wait()
		close(resultsCh)

		totalApplied := 0
		for o := range resultsCh {
			if o.err != nil {
				t.Errorf("Apply() concorrente erro: %v", o.err)
			}
			totalApplied += o.applied
		}
		if totalApplied != 5 {
			t.Errorf("migrations aplicadas no total = %d, esperado 5", totalApplied)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var registered int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&registered); err != nil {
			t.Fatalf("contar schema_migrations: %v", err)
		}
		if registered != 5 {
			t.Errorf("schema_migrations = %d linhas, esperado 5", registered)
		}
	})
}
