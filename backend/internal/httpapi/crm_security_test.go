package httpapi

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEvolutionWebhookSecretEnforcement(t *testing.T) {
	t.Parallel()

	srv := NewServer(slog.Default(), WithCRM(&CRMDeps{
		EvolutionWebhookSecret: "super-secret-webhook-key",
	}))

	// Sem segredo -> 401
	req := httptest.NewRequest(http.MethodPost, "/api/webhook/evolution", bytes.NewBufferString(`{"event":"CONNECTION_UPDATE","instance":"x"}`))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("esperado 401 sem segredo, obtido %d", rec.Code)
	}

	// Segredo incorreto -> 401
	reqBad := httptest.NewRequest(http.MethodPost, "/api/webhook/evolution", bytes.NewBufferString(`{"event":"CONNECTION_UPDATE","instance":"x"}`))
	reqBad.Header.Set("X-Webhook-Secret", "wrong-key")
	recBad := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusUnauthorized {
		t.Fatalf("esperado 401 com segredo inválido, obtido %d", recBad.Code)
	}
}
