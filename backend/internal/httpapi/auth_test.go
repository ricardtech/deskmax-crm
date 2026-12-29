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

	"github.com/ricardtech/deskmax-crm/backend/internal/auth"
)

type fakeAuthService struct {
	loginFn      func(ctx context.Context, email, password, ua, ip string) (auth.TokenPair, auth.Principal, error)
	refreshFn    func(ctx context.Context, refreshToken, ua, ip string) (auth.TokenPair, auth.Principal, error)
	logoutFn     func(ctx context.Context, accessToken, refreshToken string) error
	authFn       func(ctx context.Context, accessToken string) (auth.Principal, error)
	listUsersFn  func(ctx context.Context, tenantID string) ([]auth.User, error)
	getUserFn    func(ctx context.Context, tenantID, userID string) (auth.User, error)
	createUserFn func(ctx context.Context, tenantID, name, email, password, role string) (auth.User, error)
}

func (f *fakeAuthService) Login(ctx context.Context, email, password, ua, ip string) (auth.TokenPair, auth.Principal, error) {
	if f.loginFn != nil {
		return f.loginFn(ctx, email, password, ua, ip)
	}
	return auth.TokenPair{}, auth.Principal{}, auth.ErrInvalidCredentials
}

func (f *fakeAuthService) Refresh(ctx context.Context, refreshToken, ua, ip string) (auth.TokenPair, auth.Principal, error) {
	if f.refreshFn != nil {
		return f.refreshFn(ctx, refreshToken, ua, ip)
	}
	return auth.TokenPair{}, auth.Principal{}, auth.ErrInvalidRefresh
}

func (f *fakeAuthService) Logout(ctx context.Context, accessToken, refreshToken string) error {
	if f.logoutFn != nil {
		return f.logoutFn(ctx, accessToken, refreshToken)
	}
	return nil
}

func (f *fakeAuthService) Authenticate(ctx context.Context, accessToken string) (auth.Principal, error) {
	if f.authFn != nil {
		return f.authFn(ctx, accessToken)
	}
	return auth.Principal{}, auth.ErrUnauthorized
}

func (f *fakeAuthService) ListUsers(ctx context.Context, tenantID string) ([]auth.User, error) {
	if f.listUsersFn != nil {
		return f.listUsersFn(ctx, tenantID)
	}
	return []auth.User{}, nil
}

func (f *fakeAuthService) GetUser(ctx context.Context, tenantID, userID string) (auth.User, error) {
	if f.getUserFn != nil {
		return f.getUserFn(ctx, tenantID, userID)
	}
	return auth.User{}, auth.ErrNotFound
}

func (f *fakeAuthService) CreateUser(ctx context.Context, tenantID, name, email, password, role string) (auth.User, error) {
	if f.createUserFn != nil {
		return f.createUserFn(ctx, tenantID, name, email, password, role)
	}
	return auth.User{}, nil
}

func testAuthServer(svc AuthService, secure bool) *Server {
	return NewServer(
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		WithAuth(svc),
		WithCookieSecure(secure),
	)
}

func samplePrincipal(role string) auth.Principal {
	return auth.Principal{
		SessionID: "sess-1",
		FamilyID:  "fam-1",
		User: auth.User{
			ID:       "user-a",
			TenantID: "tenant-a",
			Name:     "Ana",
			Email:    "ana@example.com",
			Role:     role,
			Active:   true,
		},
		Tenant: auth.Tenant{ID: "tenant-a", Name: "Tenant A", Plan: "pro", Active: true},
	}
}

func sampleTokens() auth.TokenPair {
	now := time.Now().UTC().Truncate(time.Second)
	return auth.TokenPair{
		TokenType:        "Bearer",
		AccessToken:      "dma_access-token-exemplo",
		RefreshToken:     "dmr_refresh-token-exemplo",
		AccessExpiresAt:  now.Add(15 * time.Minute),
		RefreshExpiresAt: now.Add(24 * time.Hour),
		ExpiresIn:        900,
		RefreshExpiresIn: 86400,
	}
}

func cookieByName(cookies []*http.Cookie, name string) *http.Cookie {
	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestLoginSucessoDefineCookiesSeguros(t *testing.T) {
	t.Parallel()

	tokens := sampleTokens()
	principal := samplePrincipal(auth.RoleAdmin)
	fake := &fakeAuthService{
		loginFn: func(_ context.Context, email, password, ua, ip string) (auth.TokenPair, auth.Principal, error) {
			if email != "ana@example.com" || password != "SenhaSegura#2026" {
				t.Errorf("credenciais recebidas = (%q,%q)", email, password)
			}
			if ua == "" || ip == "" {
				t.Errorf("metadados de sessão ausentes: ua=%q ip=%q", ua, ip)
			}
			return tokens, principal, nil
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"ana@example.com","password":"SenhaSegura#2026"}`))
	req.Header.Set("User-Agent", "go-test")
	rec := httptest.NewRecorder()
	testAuthServer(fake, true).Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200; body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q, esperado no-store", rec.Header().Get("Cache-Control"))
	}
	var body authSessionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if body.AccessToken != tokens.AccessToken || body.User.ID != "user-a" || body.Tenant.ID != "tenant-a" {
		t.Errorf("resposta inesperada: %+v", body)
	}

	cookies := rec.Result().Cookies()
	access := cookieByName(cookies, accessCookieName)
	refresh := cookieByName(cookies, refreshCookieName)
	if access == nil || refresh == nil {
		t.Fatalf("cookies esperados ausentes: %+v", cookies)
	}
	for _, c := range []*http.Cookie{access, refresh} {
		if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
			t.Errorf("cookie %q sem atributos seguros: %+v", c.Name, c)
		}
	}
	if access.Path != "/" || refresh.Path != refreshCookiePath {
		t.Errorf("paths inesperados: access=%q refresh=%q", access.Path, refresh.Path)
	}
	if access.MaxAge != 900 || refresh.MaxAge != 86400 {
		t.Errorf("max-age inesperado: access=%d refresh=%d", access.MaxAge, refresh.MaxAge)
	}
}

func TestLoginInvalidoRetorna401SemDetalhes(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"ana@example.com","password":"errada"}`))
	rec := httptest.NewRecorder()
	testAuthServer(&fakeAuthService{}, true).Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, esperado 401", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "errada") || strings.Contains(rec.Body.String(), "senha") {
		t.Errorf("resposta de erro não deve vazar detalhes: %s", rec.Body.String())
	}
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if body.Error.Code != "invalid_credentials" {
		t.Errorf("code = %q, esperado invalid_credentials", body.Error.Code)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Errorf("login inválido não deve definir cookies")
	}
}

func TestLoginJSONInvalido(t *testing.T) {
	t.Parallel()

	for _, payload := range []string{`{`, `{"email":"a@b.com","password":"x","extra":1}`, `{"email":"a@b.com","password":"x"}{"x":1}`} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(payload))
		rec := httptest.NewRecorder()
		testAuthServer(&fakeAuthService{}, true).Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("payload %q: status = %d, esperado 400", payload, rec.Code)
		}
	}
}

func TestRequireAuthSemTokenRetorna401(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	rec := httptest.NewRecorder()
	testAuthServer(&fakeAuthService{}, true).Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, esperado 401", rec.Code)
	}
	if rec.Header().Get("WWW-Authenticate") != "Bearer" {
		t.Errorf("WWW-Authenticate = %q, esperado Bearer", rec.Header().Get("WWW-Authenticate"))
	}
}

func TestAuthMeComBearerECookie(t *testing.T) {
	t.Parallel()

	fake := &fakeAuthService{
		authFn: func(_ context.Context, token string) (auth.Principal, error) {
			if token != "dma_token-valido" {
				return auth.Principal{}, auth.ErrUnauthorized
			}
			return samplePrincipal(auth.RoleAgent), nil
		},
	}
	srv := testAuthServer(fake, true)

	for _, tc := range []struct {
		name   string
		header string
		cookie *http.Cookie
	}{
		{name: "bearer", header: "Bearer dma_token-valido"},
		{name: "cookie", cookie: &http.Cookie{Name: accessCookieName, Value: "dma_token-valido"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			if tc.cookie != nil {
				req.AddCookie(tc.cookie)
			}
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, esperado 200; body=%s", rec.Code, rec.Body.String())
			}
			var body struct {
				User   auth.User   `json:"user"`
				Tenant auth.Tenant `json:"tenant"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("JSON inválido: %v", err)
			}
			if body.User.ID != "user-a" || body.Tenant.ID != "tenant-a" {
				t.Errorf("identidade inesperada: %+v", body)
			}
			if strings.Contains(rec.Body.String(), "password") {
				t.Errorf("resposta não deve conter password_hash: %s", rec.Body.String())
			}
		})
	}
}

func TestRequireAuthBearerMalformadoIgnoraCookie(t *testing.T) {
	t.Parallel()

	fake := &fakeAuthService{
		authFn: func(context.Context, string) (auth.Principal, error) {
			t.Error("Authenticate não deveria ser chamado com header malformado")
			return auth.Principal{}, auth.ErrUnauthorized
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Basic abc")
	req.AddCookie(&http.Cookie{Name: accessCookieName, Value: "dma_token-valido"})
	rec := httptest.NewRecorder()
	testAuthServer(fake, true).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, esperado 401", rec.Code)
	}
}

func TestTenantSempreVemDaSessao(t *testing.T) {
	t.Parallel()

	var seenTenant string
	fake := &fakeAuthService{
		authFn: func(context.Context, string) (auth.Principal, error) {
			return samplePrincipal(auth.RoleAgent), nil
		},
		listUsersFn: func(_ context.Context, tenantID string) ([]auth.User, error) {
			seenTenant = tenantID
			return []auth.User{{ID: "user-a", TenantID: tenantID, Name: "Ana", Email: "ana@example.com", Role: "agent", Active: true}}, nil
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users?tenant_id=tenant-b", nil)
	req.Header.Set("Authorization", "Bearer dma_token-valido")
	req.Header.Set("X-Tenant-ID", "tenant-b")
	rec := httptest.NewRecorder()
	testAuthServer(fake, true).Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200; body=%s", rec.Code, rec.Body.String())
	}
	if seenTenant != "tenant-a" {
		t.Fatalf("tenant repassado ao serviço = %q, esperado tenant-a (nunca query/header)", seenTenant)
	}
	if strings.Contains(rec.Body.String(), "tenant-b") {
		t.Errorf("resposta vazou tenant spoofado: %s", rec.Body.String())
	}
}

func TestGetUserCrossTenantRetorna404(t *testing.T) {
	t.Parallel()

	var seenTenant, seenID string
	fake := &fakeAuthService{
		authFn: func(context.Context, string) (auth.Principal, error) {
			return samplePrincipal(auth.RoleAgent), nil
		},
		getUserFn: func(_ context.Context, tenantID, userID string) (auth.User, error) {
			seenTenant, seenID = tenantID, userID
			return auth.User{}, auth.ErrNotFound
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/user-do-tenant-b", nil)
	req.Header.Set("Authorization", "Bearer dma_token-valido")
	rec := httptest.NewRecorder()
	testAuthServer(fake, true).Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, esperado 404; body=%s", rec.Code, rec.Body.String())
	}
	if seenTenant != "tenant-a" || seenID != "user-do-tenant-b" {
		t.Errorf("consulta recebeu tenant=%q id=%q", seenTenant, seenID)
	}
}

func TestCreateUserExigeAdminEIignoraTenantDoBody(t *testing.T) {
	t.Parallel()

	var seenTenant string
	fake := &fakeAuthService{
		authFn: func(context.Context, string) (auth.Principal, error) {
			return samplePrincipal(auth.RoleAgent), nil
		},
		createUserFn: func(_ context.Context, tenantID, name, email, password, role string) (auth.User, error) {
			seenTenant = tenantID
			return auth.User{ID: "novo", TenantID: tenantID, Name: name, Email: email, Role: role, Active: true}, nil
		},
	}
	payload := `{"name":"Bruno","email":"bruno@example.com","password":"SenhaSegura#2026","role":"agent","tenant_id":"tenant-b"}`

	// Agente não pode criar usuário (403).
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(payload))
	req.Header.Set("Authorization", "Bearer dma_token-valido")
	rec := httptest.NewRecorder()
	testAuthServer(fake, true).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("agente: status = %d, esperado 403; body=%s", rec.Code, rec.Body.String())
	}

	// Admin cria, mas o tenant usado é o da sessão (tenant-a), não tenant_id do body.
	fake.authFn = func(context.Context, string) (auth.Principal, error) {
		return samplePrincipal(auth.RoleAdmin), nil
	}
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(payload))
	req.Header.Set("Authorization", "Bearer dma_token-valido")
	rec = httptest.NewRecorder()
	testAuthServer(fake, true).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("admin: status = %d, esperado 201; body=%s", rec.Code, rec.Body.String())
	}
	if seenTenant != "tenant-a" {
		t.Errorf("tenant usado = %q, esperado tenant-a", seenTenant)
	}
	if strings.Contains(rec.Body.String(), "password_hash") || strings.Contains(rec.Body.String(), "SenhaSegura") {
		t.Errorf("resposta não deve conter senha/hash: %s", rec.Body.String())
	}
}

func TestCreateUserConflitoEmail(t *testing.T) {
	t.Parallel()

	fake := &fakeAuthService{
		authFn: func(context.Context, string) (auth.Principal, error) {
			return samplePrincipal(auth.RoleAdmin), nil
		},
		createUserFn: func(context.Context, string, string, string, string, string) (auth.User, error) {
			return auth.User{}, auth.ErrEmailInUse
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(`{"name":"Bruno","email":"bruno@example.com","password":"SenhaSegura#2026","role":"agent"}`))
	req.Header.Set("Authorization", "Bearer dma_token-valido")
	rec := httptest.NewRecorder()
	testAuthServer(fake, true).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, esperado 409; body=%s", rec.Code, rec.Body.String())
	}
}

func TestRefreshRotacionaCookiesEUsaBodyOuCookie(t *testing.T) {
	t.Parallel()

	tokens := sampleTokens()
	tokens.RefreshToken = "dmr_novo-refresh"
	fake := &fakeAuthService{
		refreshFn: func(_ context.Context, refreshToken, _, _ string) (auth.TokenPair, auth.Principal, error) {
			if refreshToken != "dmr_refresh-antigo" {
				return auth.TokenPair{}, auth.Principal{}, auth.ErrInvalidRefresh
			}
			return tokens, samplePrincipal(auth.RoleAgent), nil
		},
	}
	srv := testAuthServer(fake, true)

	// Via body JSON
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", strings.NewReader(`{"refresh_token":"dmr_refresh-antigo"}`))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("via body: status = %d, esperado 200; body=%s", rec.Code, rec.Body.String())
	}
	if cookieByName(rec.Result().Cookies(), refreshCookieName) == nil {
		t.Errorf("refresh via body não definiu cookie rotacionado")
	}

	// Via cookie (sem body)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	req.AddCookie(&http.Cookie{Name: refreshCookieName, Value: "dmr_refresh-antigo"})
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("via cookie: status = %d, esperado 200; body=%s", rec.Code, rec.Body.String())
	}
}

func TestRefreshInvalidoLimpaCookies(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", strings.NewReader(`{"refresh_token":"dmr_invalido"}`))
	rec := httptest.NewRecorder()
	testAuthServer(&fakeAuthService{}, true).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, esperado 401", rec.Code)
	}
	for _, name := range []string{accessCookieName, refreshCookieName} {
		c := cookieByName(rec.Result().Cookies(), name)
		if c == nil || c.MaxAge >= 0 {
			t.Errorf("cookie %q deveria ser limpo: %+v", name, c)
		}
	}
}

func TestLogoutRevogaELimpaCookies(t *testing.T) {
	t.Parallel()

	var seenAccess, seenRefresh string
	fake := &fakeAuthService{
		logoutFn: func(_ context.Context, accessToken, refreshToken string) error {
			seenAccess, seenRefresh = accessToken, refreshToken
			return errors.New("erro simulado no repositório")
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: accessCookieName, Value: "dma_access"})
	req.AddCookie(&http.Cookie{Name: refreshCookieName, Value: "dmr_refresh"})
	rec := httptest.NewRecorder()
	testAuthServer(fake, true).Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, esperado 204", rec.Code)
	}
	if seenAccess != "dma_access" || seenRefresh != "dmr_refresh" {
		t.Errorf("tokens repassados = (%q,%q)", seenAccess, seenRefresh)
	}
	for _, name := range []string{accessCookieName, refreshCookieName} {
		c := cookieByName(rec.Result().Cookies(), name)
		if c == nil || c.MaxAge >= 0 {
			t.Errorf("cookie %q deveria ser limpo no logout: %+v", name, c)
		}
	}
}
