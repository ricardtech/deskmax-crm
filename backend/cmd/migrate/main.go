// Command migrate aplica as migrations SQL versionadas embutidas no backend Go.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ricardtech/deskmax-crm/backend/internal/config"
	"github.com/ricardtech/deskmax-crm/backend/internal/database"
	"github.com/ricardtech/deskmax-crm/backend/internal/logging"
	"github.com/ricardtech/deskmax-crm/backend/internal/migrations"
)

func main() {
	if err := run(); err != nil {
		slog.Error("migrations encerradas com erro", "erro", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("configuração inválida: %w", err)
	}
	logger := logging.New(cfg.LogLevel)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL, database.PostgresOptions{
		MaxConns: cfg.DBMaxConns,
		MinConns: cfg.DBMinConns,
	})
	if err != nil {
		return fmt.Errorf("PostgreSQL: %w", err)
	}
	defer pool.Close()

	results, err := migrations.Apply(ctx, pool, logger)
	if err != nil {
		return fmt.Errorf("aplicar migrations: %w", err)
	}
	applied := 0
	for _, r := range results {
		if r.Applied {
			applied++
		}
	}
	logger.Info("migrations concluídas", "total", len(results), "aplicadas", applied, "ja_aplicadas", len(results)-applied)
	return nil
}
