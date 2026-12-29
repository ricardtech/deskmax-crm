package auth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ricardtech/deskmax-crm/backend/internal/database"
	"github.com/ricardtech/deskmax-crm/backend/internal/migrations"
)

const integrationPassword = "SenhaIntegracao#2026"

type authFixture struct {
	pool     *pgxpool.Pool
	svc      *Service
	tenantA  string
	tenantB  string
	adminA   User
	adminB   User
	agentA   User
	password string
}

func setupAuthFixture(t *testing.T) *authFixture {
	t.Helper()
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
			t.Fatalf("criar tenant %s: %v", name, err)
		}
		return id
	}
	tenantA := insertTenant("Tenant Auth A")
	tenantB := insertTenant("Tenant Auth B")
	t.Cleanup(func() {
		cleanupCtx, cancelCleanup := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancelCleanup()
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM tenants WHERE id IN ($1::uuid, $2::uuid)`, tenantA, tenantB); err != nil {
			t.Logf("limpeza dos tenants de teste falhou: %v", err)
		}
	})

	repo, err := NewPostgresRepository(pool)
	if err != nil {
		t.Fatalf("NewPostgresRepository(): %v", err)
	}
	svc, err := NewService(repo, Options{
		Pepper:     string(testPepper),
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 24 * time.Hour,
		Logger:     logger,
	})
	if err != nil {
		t.Fatalf("NewService(): %v", err)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	mustCreate := func(tenantID, name, email, role string) User {
		t.Helper()
		u, err := svc.CreateUser(ctx, tenantID, name, email, integrationPassword, role)
		if err != nil {
			t.Fatalf("CreateUser(%s): %v", email, err)
		}
		return u
	}
	return &authFixture{
		pool:     pool,
		svc:      svc,
		tenantA:  tenantA,
		tenantB:  tenantB,
		adminA:   mustCreate(tenantA, "Admin A", "it-auth-"+suffix+"-admin-a@example.com", RoleAdmin),
		adminB:   mustCreate(tenantB, "Admin B", "it-auth-"+suffix+"-admin-b@example.com", RoleAdmin),
		agentA:   mustCreate(tenantA, "Agente A", "it-auth-"+suffix+"-agent-a@example.com", RoleAgent),
		password: integrationPassword,
	}
}

func TestAuthIntegracao(t *testing.T) {
	f := setupAuthFixture(t)
	ctx := context.Background()

	t.Run("login sucesso e falhas genericas", func(t *testing.T) {
		tokens, principal, err := f.svc.Login(ctx, "  "+strings.ToUpper(f.adminA.Email)+"  ", f.password, "go-test", "127.0.0.1")
		if err != nil {
			t.Fatalf("Login() erro: %v", err)
		}
		if !strings.HasPrefix(tokens.AccessToken, AccessTokenPrefix) || !strings.HasPrefix(tokens.RefreshToken, RefreshTokenPrefix) {
			t.Errorf("prefixos de token inesperados")
		}
		if tokens.TokenType != "Bearer" || tokens.ExpiresIn != 900 || tokens.RefreshExpiresIn != 86400 {
			t.Errorf("metadados do token inesperados: %+v", tokens)
		}
		if principal.User.ID != f.adminA.ID || principal.Tenant.ID != f.tenantA || principal.User.Role != RoleAdmin {
			t.Errorf("principal inesperado: %+v", principal)
		}
		if principal.User.PasswordHash != "" {
			t.Error("principal não deve carregar hash de senha")
		}

		got, err := f.svc.Authenticate(ctx, tokens.AccessToken)
		if err != nil {
			t.Fatalf("Authenticate() erro: %v", err)
		}
		if got.User.ID != f.adminA.ID || got.Tenant.ID != f.tenantA || got.SessionID == "" {
			t.Errorf("sessão autenticada inesperada: %+v", got)
		}

		if _, _, err := f.svc.Login(ctx, f.adminA.Email, "senha-errada", "", ""); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("senha errada: err = %v, esperado ErrInvalidCredentials", err)
		}
		if _, _, err := f.svc.Login(ctx, "inexistente-auth@example.com", f.password, "", ""); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("e-mail inexistente: err = %v, esperado ErrInvalidCredentials", err)
		}
		if _, err := f.svc.Authenticate(ctx, AccessTokenPrefix+strings.Repeat("a", 43)); !errors.Is(err, ErrUnauthorized) {
			t.Errorf("token inexistente: err = %v, esperado ErrUnauthorized", err)
		}
	})

	t.Run("refresh com rotacao e deteccao de reuso", func(t *testing.T) {
		tokens, principal, err := f.svc.Login(ctx, f.agentA.Email, f.password, "go-test", "127.0.0.1")
		if err != nil {
			t.Fatalf("Login() erro: %v", err)
		}
		rotated, principal2, err := f.svc.Refresh(ctx, tokens.RefreshToken, "go-test", "127.0.0.1")
		if err != nil {
			t.Fatalf("Refresh() erro: %v", err)
		}
		if rotated.AccessToken == tokens.AccessToken || rotated.RefreshToken == tokens.RefreshToken {
			t.Error("refresh deveria emitir novos tokens")
		}
		if principal2.User.ID != principal.User.ID || principal2.Tenant.ID != f.tenantA || principal2.FamilyID != principal.FamilyID {
			t.Errorf("rotação alterou identidade/família: antes=%+v depois=%+v", principal, principal2)
		}
		if _, err := f.svc.Authenticate(ctx, rotated.AccessToken); err != nil {
			t.Fatalf("novo access token deveria autenticar: %v", err)
		}

		// Reutilizar o refresh antigo revoga toda a família, inclusive o token novo.
		if _, _, err := f.svc.Refresh(ctx, tokens.RefreshToken, "go-test", "127.0.0.1"); !errors.Is(err, ErrRefreshReuse) {
			t.Fatalf("reuso do refresh antigo: err = %v, esperado ErrRefreshReuse", err)
		}
		if _, err := f.svc.Authenticate(ctx, rotated.AccessToken); !errors.Is(err, ErrUnauthorized) {
			t.Errorf("access da família revogada deveria falhar: err = %v", err)
		}
		if _, _, err := f.svc.Refresh(ctx, rotated.RefreshToken, "go-test", "127.0.0.1"); err == nil {
			t.Error("refresh da família revogada deveria falhar")
		}
	})

	t.Run("logout revoga familia e é idempotente", func(t *testing.T) {
		tokens, _, err := f.svc.Login(ctx, f.agentA.Email, f.password, "", "")
		if err != nil {
			t.Fatalf("Login() erro: %v", err)
		}
		if err := f.svc.Logout(ctx, tokens.AccessToken, tokens.RefreshToken); err != nil {
			t.Fatalf("Logout() erro: %v", err)
		}
		if _, err := f.svc.Authenticate(ctx, tokens.AccessToken); !errors.Is(err, ErrUnauthorized) {
			t.Errorf("access após logout: err = %v, esperado ErrUnauthorized", err)
		}
		if _, _, err := f.svc.Refresh(ctx, tokens.RefreshToken, "", ""); !errors.Is(err, ErrInvalidRefresh) {
			t.Errorf("refresh após logout: err = %v, esperado ErrInvalidRefresh", err)
		}
		if err := f.svc.Logout(ctx, tokens.AccessToken, tokens.RefreshToken); err != nil {
			t.Errorf("Logout() repetido deveria ser idempotente: %v", err)
		}
		if err := f.svc.Logout(ctx, "", ""); err != nil {
			t.Errorf("Logout() sem tokens deveria ser idempotente: %v", err)
		}
	})

	t.Run("expiracao de access e refresh", func(t *testing.T) {
		tokens, principal, err := f.svc.Login(ctx, f.adminA.Email, f.password, "", "")
		if err != nil {
			t.Fatalf("Login() erro: %v", err)
		}
		if _, err := f.pool.Exec(ctx,
			`UPDATE auth_sessions SET access_expires_at = now() - interval '1 second' WHERE id = $1::uuid`, principal.SessionID,
		); err != nil {
			t.Fatalf("expirar access: %v", err)
		}
		if _, err := f.svc.Authenticate(ctx, tokens.AccessToken); !errors.Is(err, ErrUnauthorized) {
			t.Errorf("access expirado: err = %v, esperado ErrUnauthorized", err)
		}

		tokens2, principal2, err := f.svc.Login(ctx, f.adminA.Email, f.password, "", "")
		if err != nil {
			t.Fatalf("Login() #2 erro: %v", err)
		}
		if _, err := f.pool.Exec(ctx,
			`UPDATE auth_sessions SET refresh_expires_at = now() - interval '1 second' WHERE id = $1::uuid`, principal2.SessionID,
		); err != nil {
			t.Fatalf("expirar refresh: %v", err)
		}
		if _, _, err := f.svc.Refresh(ctx, tokens2.RefreshToken, "", ""); !errors.Is(err, ErrInvalidRefresh) {
			t.Errorf("refresh expirado: err = %v, esperado ErrInvalidRefresh", err)
		}
	})

	t.Run("isolamento multi-tenant e IDOR", func(t *testing.T) {
		usersA, err := f.svc.ListUsers(ctx, f.tenantA)
		if err != nil {
			t.Fatalf("ListUsers(tenantA): %v", err)
		}
		if len(usersA) == 0 {
			t.Fatal("ListUsers(tenantA) retornou vazio")
		}
		foundAdminB := false
		for _, u := range usersA {
			if u.TenantID != f.tenantA {
				t.Errorf("ListUsers(tenantA) vazou usuário de outro tenant: %+v", u)
			}
			if u.ID == f.adminB.ID {
				foundAdminB = true
			}
		}
		if foundAdminB {
			t.Error("ListUsers(tenantA) incluiu admin do tenant B")
		}

		if _, err := f.svc.GetUser(ctx, f.tenantA, f.adminB.ID); !errors.Is(err, ErrNotFound) {
			t.Errorf("IDOR tenant A -> usuário B: err = %v, esperado ErrNotFound", err)
		}
		if _, err := f.svc.GetUser(ctx, f.tenantB, f.agentA.ID); !errors.Is(err, ErrNotFound) {
			t.Errorf("IDOR tenant B -> usuário A: err = %v, esperado ErrNotFound", err)
		}
		if u, err := f.svc.GetUser(ctx, f.tenantA, f.agentA.ID); err != nil || u.ID != f.agentA.ID {
			t.Errorf("GetUser mesmo tenant = (%+v,%v)", u, err)
		}

		if _, err := f.svc.CreateUser(ctx, f.tenantA, "Duplicado", f.adminB.Email, f.password, RoleAgent); !errors.Is(err, ErrEmailInUse) {
			t.Errorf("e-mail duplicado entre tenants: err = %v, esperado ErrEmailInUse", err)
		}

		suffix := fmt.Sprintf("%d", time.Now().UnixNano())
		novoEmail := "it-auth-" + suffix + "-novo@example.com"
		novo, err := f.svc.CreateUser(ctx, f.tenantA, "Novo Supervisor", novoEmail, f.password, RoleSupervisor)
		if err != nil {
			t.Fatalf("CreateUser(tenantA): %v", err)
		}
		if novo.TenantID != f.tenantA || novo.Role != RoleSupervisor || novo.Email != novoEmail {
			t.Errorf("usuário criado inesperado: %+v", novo)
		}
		tokens, principal, err := f.svc.Login(ctx, novoEmail, f.password, "", "")
		if err != nil {
			t.Fatalf("login do novo usuário: %v", err)
		}
		if principal.Tenant.ID != f.tenantA || principal.User.Role != RoleSupervisor || tokens.AccessToken == "" {
			t.Errorf("login do novo usuário retornou principal inesperado: %+v", principal)
		}
	})

	t.Run("usuario e tenant inativos invalidam sessao", func(t *testing.T) {
		tokens, _, err := f.svc.Login(ctx, f.agentA.Email, f.password, "", "")
		if err != nil {
			t.Fatalf("Login(agentA): %v", err)
		}
		if _, err := f.pool.Exec(ctx, `UPDATE users SET active = false WHERE id = $1::uuid`, f.agentA.ID); err != nil {
			t.Fatalf("desativar usuário: %v", err)
		}
		if _, err := f.svc.Authenticate(ctx, tokens.AccessToken); !errors.Is(err, ErrUnauthorized) {
			t.Errorf("usuário inativo: err = %v, esperado ErrUnauthorized", err)
		}
		if _, _, err := f.svc.Refresh(ctx, tokens.RefreshToken, "", ""); !errors.Is(err, ErrInvalidRefresh) {
			t.Errorf("refresh de usuário inativo: err = %v, esperado ErrInvalidRefresh", err)
		}
		if _, err := f.pool.Exec(ctx, `UPDATE users SET active = true WHERE id = $1::uuid`, f.agentA.ID); err != nil {
			t.Fatalf("reativar usuário: %v", err)
		}

		tokensAdmin, _, err := f.svc.Login(ctx, f.adminA.Email, f.password, "", "")
		if err != nil {
			t.Fatalf("Login(adminA): %v", err)
		}
		if _, err := f.pool.Exec(ctx, `UPDATE tenants SET active = false WHERE id = $1::uuid`, f.tenantA); err != nil {
			t.Fatalf("desativar tenant: %v", err)
		}
		defer func() {
			_, _ = f.pool.Exec(ctx, `UPDATE tenants SET active = true WHERE id = $1::uuid`, f.tenantA)
		}()
		if _, err := f.svc.Authenticate(ctx, tokensAdmin.AccessToken); !errors.Is(err, ErrUnauthorized) {
			t.Errorf("tenant inativo: err = %v, esperado ErrUnauthorized", err)
		}
		if _, _, err := f.svc.Login(ctx, f.adminA.Email, f.password, "", ""); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("login de tenant inativo: err = %v, esperado ErrInvalidCredentials", err)
		}
	})
}
