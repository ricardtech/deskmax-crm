package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ricardtech/deskmax-crm/backend/internal/auth"
	"github.com/ricardtech/deskmax-crm/backend/internal/database"
	"github.com/ricardtech/deskmax-crm/backend/internal/migrations"
)

func TestHTTPAuthIntegracao(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL não definida; teste de integração ignorado")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, dbURL, database.PostgresOptions{MaxConns: 5, MinConns: 0})
	if err != nil {
		t.Fatalf("NewPostgresPool(): %v", err)
	}
	t.Cleanup(pool.Close)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := migrations.Apply(ctx, pool, logger); err != nil {
		t.Fatalf("migrations.Apply(): %v", err)
	}

	insertTenant := func(name string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO tenants (name, plan, active) VALUES ($1, 'pro', true) RETURNING id::text`, name,
		).Scan(&id); err != nil {
			t.Fatalf("criar tenant: %v", err)
		}
		return id
	}
	tenantA := insertTenant("HTTP Tenant A")
	tenantB := insertTenant("HTTP Tenant B")
	t.Cleanup(func() {
		cleanupCtx, cancelCleanup := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancelCleanup()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM tenants WHERE id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
	})

	repo, err := auth.NewPostgresRepository(pool)
	if err != nil {
		t.Fatalf("NewPostgresRepository(): %v", err)
	}
	svc, err := auth.NewService(repo, auth.Options{
		Pepper:     "pepper-de-teste-com-mais-de-32-bytes-0000",
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 24 * time.Hour,
		Logger:     logger,
	})
	if err != nil {
		t.Fatalf("NewService(): %v", err)
	}

	const password = "SenhaIntegracao#2026"
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	adminA, err := svc.CreateUser(ctx, tenantA, "Admin A HTTP", "it-http-"+suffix+"-admin-a@example.com", password, auth.RoleAdmin)
	if err != nil {
		t.Fatalf("CreateUser(adminA): %v", err)
	}
	adminB, err := svc.CreateUser(ctx, tenantB, "Admin B HTTP", "it-http-"+suffix+"-admin-b@example.com", password, auth.RoleAdmin)
	if err != nil {
		t.Fatalf("CreateUser(adminB): %v", err)
	}
	agentA, err := svc.CreateUser(ctx, tenantA, "Agente A HTTP", "it-http-"+suffix+"-agent-a@example.com", password, auth.RoleAgent)
	if err != nil {
		t.Fatalf("CreateUser(agentA): %v", err)
	}

	handler := NewServer(logger, WithAuth(svc), WithCookieSecure(true)).Handler()

	do := func(method, path string, payload any, cookies []*http.Cookie, headers map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		var body io.Reader
		if payload != nil {
			raw, err := json.Marshal(payload)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			body = bytes.NewReader(raw)
		}
		req := httptest.NewRequest(method, path, body)
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		for _, c := range cookies {
			req.AddCookie(c)
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	login := func(email string) (*httptest.ResponseRecorder, *http.Cookie, *http.Cookie) {
		t.Helper()
		rec := do(http.MethodPost, "/api/v1/auth/login", map[string]string{"email": email, "password": password}, nil, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("login %s: status = %d; body=%s", email, rec.Code, rec.Body.String())
		}
		cookies := rec.Result().Cookies()
		return rec, cookieByName(cookies, accessCookieName), cookieByName(cookies, refreshCookieName)
	}

	// Login e /me: tenant vem da sessão, headers de spoof são ignorados.
	_, accessA, refreshA := login(adminA.Email)
	if accessA == nil || refreshA == nil {
		t.Fatal("login não retornou cookies de sessão")
	}
	rec := do(http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{accessA}, map[string]string{"X-Tenant-ID": tenantB})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /me: status = %d; body=%s", rec.Code, rec.Body.String())
	}
	var me struct {
		User   auth.User   `json:"user"`
		Tenant auth.Tenant `json:"tenant"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
		t.Fatalf("JSON /me: %v", err)
	}
	if me.User.ID != adminA.ID || me.Tenant.ID != tenantA {
		t.Errorf("/me retornou identidade errada: %+v", me)
	}

	if rec := do(http.MethodGet, "/api/v1/auth/me", nil, nil, nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("GET /me sem sessão: status = %d, esperado 401", rec.Code)
	}
	if rec := do(http.MethodGet, "/api/v1/auth/me", nil, nil, map[string]string{"Authorization": "Bearer dma_invalido"}); rec.Code != http.StatusUnauthorized {
		t.Errorf("GET /me token inválido: status = %d, esperado 401", rec.Code)
	}

	// Listagem ignora tenant_id da query e isola o tenant da sessão.
	rec = do(http.MethodGet, "/api/v1/users?tenant_id="+tenantB, nil, []*http.Cookie{accessA}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /users: status = %d; body=%s", rec.Code, rec.Body.String())
	}
	var list struct {
		Users []auth.User `json:"users"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("JSON /users: %v", err)
	}
	if len(list.Users) == 0 {
		t.Fatal("GET /users retornou lista vazia")
	}
	for _, u := range list.Users {
		if u.TenantID != tenantA || u.ID == adminB.ID {
			t.Errorf("listagem vazou usuário de outro tenant: %+v", u)
		}
	}

	// IDOR cross-tenant: usuário do tenant B não é acessível pelo tenant A.
	rec = do(http.MethodGet, "/api/v1/users/"+adminB.ID, nil, []*http.Cookie{accessA}, nil)
	if rec.Code != http.StatusNotFound {
		t.Errorf("IDOR GET /users/{id}: status = %d, esperado 404; body=%s", rec.Code, rec.Body.String())
	}
	rec = do(http.MethodGet, "/api/v1/users/"+agentA.ID, nil, []*http.Cookie{accessA}, nil)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /users/{id} mesmo tenant: status = %d, esperado 200; body=%s", rec.Code, rec.Body.String())
	}

	// Agente não pode criar usuário (403).
	_, accessAgent, _ := login(agentA.Email)
	rec = do(http.MethodPost, "/api/v1/users", map[string]string{
		"name": "Negado", "email": "it-http-" + suffix + "-negado@example.com", "password": password, "role": "agent",
	}, []*http.Cookie{accessAgent}, nil)
	if rec.Code != http.StatusForbidden {
		t.Errorf("POST /users como agente: status = %d, esperado 403; body=%s", rec.Code, rec.Body.String())
	}

	// Admin cria usuário no próprio tenant mesmo tentando enviar tenant_id do outro.
	novoEmail := "it-http-" + suffix + "-novo@example.com"
	rec = do(http.MethodPost, "/api/v1/users", map[string]string{
		"name": "Novo HTTP", "email": novoEmail, "password": password, "role": "supervisor", "tenant_id": tenantB,
	}, []*http.Cookie{accessA}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /users admin: status = %d; body=%s", rec.Code, rec.Body.String())
	}
	var created struct {
		User auth.User `json:"user"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("JSON POST /users: %v", err)
	}
	if created.User.TenantID != tenantA || created.User.Role != auth.RoleSupervisor {
		t.Errorf("usuário criado no tenant errado: %+v", created.User)
	}
	if strings.Contains(rec.Body.String(), password) || strings.Contains(rec.Body.String(), "password_hash") {
		t.Errorf("resposta de criação vazou senha/hash")
	}

	// Refresh via cookie rotaciona; reutilizar o refresh antigo revoga a família.
	rec = do(http.MethodPost, "/api/v1/auth/refresh", nil, []*http.Cookie{refreshA}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh: status = %d; body=%s", rec.Code, rec.Body.String())
	}
	rotatedCookies := rec.Result().Cookies()
	newAccess := cookieByName(rotatedCookies, accessCookieName)
	newRefresh := cookieByName(rotatedCookies, refreshCookieName)
	if newAccess == nil || newRefresh == nil || newRefresh.Value == refreshA.Value {
		t.Fatalf("refresh não rotacionou cookies corretamente")
	}
	rec = do(http.MethodPost, "/api/v1/auth/refresh", map[string]string{"refresh_token": refreshA.Value}, nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("reuso do refresh antigo: status = %d, esperado 401", rec.Code)
	}
	rec = do(http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{newAccess}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("access da família revogada por reuso: status = %d, esperado 401", rec.Code)
	}

	// Logout limpa cookies e revoga a sessão.
	_, accessLogout, refreshLogout := login(agentA.Email)
	rec = do(http.MethodPost, "/api/v1/auth/logout", nil, []*http.Cookie{accessLogout, refreshLogout}, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout: status = %d, esperado 204; body=%s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{accessLogout}, nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("GET /me após logout: status = %d, esperado 401", rec.Code)
	}
	if rec := do(http.MethodPost, "/api/v1/auth/refresh", nil, []*http.Cookie{refreshLogout}, nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("refresh após logout: status = %d, esperado 401", rec.Code)
	}
}
