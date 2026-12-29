package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testServer(opts ...Option) *Server {
	return NewServer(slog.New(slog.NewTextHandler(io.Discard, nil)), opts...)
}

func TestHealthz(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	testServer().Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"status":"ok"}` {
		t.Errorf("body = %q, esperado status ok", got)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("header de segurança ausente")
	}
}

func TestReadyzSemDependencias(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()

	testServer().Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"status":"ready"}` {
		t.Errorf("body = %q, esperado status ready", got)
	}
}

func TestReadyzDependenciasOK(t *testing.T) {
	t.Parallel()

	called := make(chan string, 2)
	srv := testServer(
		WithDependency("postgres", func(context.Context) error {
			called <- "postgres"
			return nil
		}),
		WithDependency("redis", func(context.Context) error {
			called <- "redis"
			return nil
		}),
	)

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200; body=%s", rec.Code, rec.Body.String())
	}
	var body readinessResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if body.Status != "ready" {
		t.Errorf("status = %q, esperado ready", body.Status)
	}
	if body.Checks["postgres"] != "ok" || body.Checks["redis"] != "ok" {
		t.Errorf("checks = %v, esperado postgres/redis ok", body.Checks)
	}
	close(called)
	if len(called) != 2 {
		t.Errorf("pings executados = %d, esperado 2", len(called))
	}
}

func TestReadyzDependenciaFalhando(t *testing.T) {
	t.Parallel()

	srv := testServer(
		WithDependency("postgres", func(context.Context) error { return nil }),
		WithDependency("redis", func(context.Context) error { return errors.New("conexão recusada: senha-super-secreta") }),
	)

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, esperado 503", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "senha-super-secreta") {
		t.Errorf("resposta de readiness não deve expor detalhes internos do erro")
	}
	var body readinessResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if body.Status != "not_ready" {
		t.Errorf("status = %q, esperado not_ready", body.Status)
	}
	if body.Checks["postgres"] != "ok" || body.Checks["redis"] != "error" {
		t.Errorf("checks = %v", body.Checks)
	}
}

func TestReadyzTimeout(t *testing.T) {
	t.Parallel()

	srv := testServer(
		WithReadinessTimeout(50*time.Millisecond),
		WithDependency("postgres", func(ctx context.Context) error {
			<-ctx.Done()
			return ctx.Err()
		}),
	)

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	start := time.Now()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, esperado 503", rec.Code)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("readiness demorou %v, deveria respeitar timeout de 50ms", elapsed)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/healthz", nil)
	rec := httptest.NewRecorder()

	testServer().Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, esperado 405", rec.Code)
	}
}

func TestNotFound(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/nao-existe", nil)
	rec := httptest.NewRecorder()

	testServer().Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, esperado 404", rec.Code)
	}
}
