// Command api inicia o backend Go do DeskMax CRM.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ricardtech/deskmax-crm/backend/internal/auth"
	"github.com/ricardtech/deskmax-crm/backend/internal/config"
	"github.com/ricardtech/deskmax-crm/backend/internal/crm"
	"github.com/ricardtech/deskmax-crm/backend/internal/database"
	"github.com/ricardtech/deskmax-crm/backend/internal/httpapi"
	"github.com/ricardtech/deskmax-crm/backend/internal/logging"
	"github.com/ricardtech/deskmax-crm/backend/internal/migrations"
)

func main() {
	if err := run(); err != nil {
		slog.Error("backend encerrado com erro", "erro", err)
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

	bootCtx, cancelBoot := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelBoot()

	pool, err := database.NewPostgresPool(bootCtx, cfg.DatabaseURL, database.PostgresOptions{
		MaxConns: cfg.DBMaxConns,
		MinConns: cfg.DBMinConns,
	})
	if err != nil {
		return fmt.Errorf("PostgreSQL: %w", err)
	}
	defer pool.Close()

	redisClient, err := database.NewRedisClient(bootCtx, cfg.RedisURL, database.RedisOptions{})
	if err != nil {
		return fmt.Errorf("Redis: %w", err)
	}
	defer func() {
		if cerr := redisClient.Close(); cerr != nil {
			logger.Warn("falha ao fechar cliente Redis", "erro", cerr)
		}
	}()

	if cfg.AutoMigrate {
		results, err := migrations.Apply(bootCtx, pool, logger)
		if err != nil {
			return fmt.Errorf("migrations: %w", err)
		}
		applied := 0
		for _, r := range results {
			if r.Applied {
				applied++
			}
		}
		logger.Info("migrations verificadas no boot", "total", len(results), "aplicadas", applied)
	}

	authRepo, err := auth.NewPostgresRepository(pool)
	if err != nil {
		return fmt.Errorf("repositório de autenticação: %w", err)
	}
	authService, err := auth.NewService(authRepo, auth.Options{
		Pepper:     cfg.AuthPepper,
		AccessTTL:  cfg.AuthAccessTTL,
		RefreshTTL: cfg.AuthRefreshTTL,
		Logger:     logger,
	})
	if err != nil {
		return fmt.Errorf("serviço de autenticação: %w", err)
	}

	handler := httpapi.NewServer(logger,
		httpapi.WithDependency("postgres", pool.Ping),
		httpapi.WithDependency("redis", func(ctx context.Context) error {
			return redisClient.Ping(ctx).Err()
		}),
		httpapi.WithRedis(redisClient),
		httpapi.WithAuth(authService),
		httpapi.WithCookieSecure(cfg.AuthCookieSecure),
		httpapi.WithCRM(&httpapi.CRMDeps{
			Pool:                   pool,
			Hub:                    crm.NewEventHub(),
			Evolution:              crm.NewEvolutionClient(cfg.EvolutionAPIURL, cfg.EvolutionAPIKey),
			EvolutionWebhookSecret: cfg.EvolutionWebhookSecret,
			GeminiAPIKey:           cfg.GeminiAPIKey,
			PublicDir:              cfg.PublicDir,
			HTTP:                   &http.Client{Timeout: 15 * time.Second},
		}),
	).Handler()

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("backend iniciado", "endereco", cfg.HTTPAddr, "ambiente", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("servidor HTTP: %w", err)
		}
		return nil
	case <-ctx.Done():
		logger.Info("sinal de encerramento recebido; aguardando requisições em curso")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown gracioso: %w", err)
	}

	if err := <-errCh; err != nil {
		return fmt.Errorf("servidor HTTP: %w", err)
	}
	logger.Info("backend encerrado com sucesso")
	return nil
}
