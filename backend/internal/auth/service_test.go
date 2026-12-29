package auth

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"
)

type fakeRepo struct {
	user          User
	findUserErr   error
	findTenantErr error
	tenant        Tenant
	createdUser   User
	createErr     error
	createCalls   int
	listUsers     []User
	getUser       User
	getUserErr    error
	getUserTenant string
	getUserID     string
	logoutCalled  bool
	session       Session
	rotateResult  SessionContext
	rotateErr     error
	authResult    SessionContext
	authErr       error
}

func (f *fakeRepo) FindUserByEmail(context.Context, string) (User, error) {
	if f.findUserErr != nil {
		return User{}, f.findUserErr
	}
	return f.user, nil
}

func (f *fakeRepo) FindTenant(context.Context, string) (Tenant, error) {
	if f.findTenantErr != nil {
		return Tenant{}, f.findTenantErr
	}
	return f.tenant, nil
}

func (f *fakeRepo) CreateSession(_ context.Context, s Session) (Session, error) {
	s.ID, s.FamilyID = "session-1", "family-1"
	return s, nil
}

func (f *fakeRepo) RotateSession(context.Context, string, Session, time.Time) (SessionContext, error) {
	return f.rotateResult, f.rotateErr
}

func (f *fakeRepo) RevokeFamiliesByTokens(context.Context, string, string, time.Time) error {
	f.logoutCalled = true
	return nil
}

func (f *fakeRepo) FindSessionContextByAccessHash(context.Context, string, time.Time) (SessionContext, error) {
	return f.authResult, f.authErr
}

func (f *fakeRepo) ListUsers(context.Context, string) ([]User, error) {
	return f.listUsers, nil
}

func (f *fakeRepo) FindUserByID(_ context.Context, tenantID, userID string) (User, error) {
	f.getUserTenant, f.getUserID = tenantID, userID
	return f.getUser, f.getUserErr
}

func (f *fakeRepo) CreateUser(_ context.Context, u User) (User, error) {
	f.createCalls++
	if f.createErr != nil {
		return User{}, f.createErr
	}
	u.ID = "user-new"
	u.Online = false
	f.createdUser = u
	return u, nil
}

func newTestService(t *testing.T, repo Repository) *Service {
	t.Helper()
	svc, err := NewService(repo, Options{
		Pepper:     string(testPepper),
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 24 * time.Hour,
		Logger:     slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatalf("NewService() erro: %v", err)
	}
	return svc
}

func TestNewServiceValidacoes(t *testing.T) {
	t.Parallel()

	if _, err := NewService(nil, Options{Pepper: string(testPepper), AccessTTL: time.Minute, RefreshTTL: time.Hour}); err == nil {
		t.Error("repositório nil deveria falhar")
	}
	if _, err := NewService(&fakeRepo{}, Options{Pepper: "curto", AccessTTL: time.Minute, RefreshTTL: time.Hour}); err == nil {
		t.Error("pepper curto deveria falhar")
	}
	if _, err := NewService(&fakeRepo{}, Options{Pepper: string(testPepper), AccessTTL: time.Hour, RefreshTTL: time.Minute}); err == nil {
		t.Error("refresh menor que access deveria falhar")
	}
}

func TestLoginCredenciaisInvalidas(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, &fakeRepo{findUserErr: ErrNotFound})
	if _, _, err := svc.Login(context.Background(), "", "senha", "", ""); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("email vazio: err = %v, esperado ErrInvalidCredentials", err)
	}
	if _, _, err := svc.Login(context.Background(), "a@b.com", strings.Repeat("x", maxPasswordBytes+1), "", ""); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("senha longa: err = %v, esperado ErrInvalidCredentials", err)
	}
	if _, _, err := svc.Login(context.Background(), "naoexiste@example.com", "qualquer-senha", "", ""); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("usuário inexistente: err = %v, esperado ErrInvalidCredentials", err)
	}
}

func TestLoginUsuarioInativo(t *testing.T) {
	t.Parallel()

	hash, err := HashPassword("SenhaSegura#2026", testPepper)
	if err != nil {
		t.Fatalf("HashPassword(): %v", err)
	}
	repo := &fakeRepo{
		user: User{ID: "u1", TenantID: "t1", Email: "a@b.com", PasswordHash: hash, Active: false},
	}
	svc := newTestService(t, repo)
	if _, _, err := svc.Login(context.Background(), "a@b.com", "SenhaSegura#2026", "", ""); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("erro = %v, esperado ErrInvalidCredentials", err)
	}
}

func TestRefreshTokenFormatoInvalido(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, &fakeRepo{})
	if _, _, err := svc.Refresh(context.Background(), "token-invalido", "", ""); !errors.Is(err, ErrInvalidRefresh) {
		t.Errorf("erro = %v, esperado ErrInvalidRefresh", err)
	}
}

func TestAuthenticateTokenInvalido(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, &fakeRepo{})
	if _, err := svc.Authenticate(context.Background(), "invalido"); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("erro = %v, esperado ErrUnauthorized", err)
	}
	svc2 := newTestService(t, &fakeRepo{authErr: ErrNotFound})
	if _, err := svc2.Authenticate(context.Background(), AccessTokenPrefix+strings.Repeat("a", 43)); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("sessão inexistente: erro = %v, esperado ErrUnauthorized", err)
	}
}

func TestLogoutSemTokens(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{}
	svc := newTestService(t, repo)
	if err := svc.Logout(context.Background(), "", ""); err != nil {
		t.Fatalf("Logout() vazio deveria ser idempotente: %v", err)
	}
	if repo.logoutCalled {
		t.Error("repositório não deveria ser chamado sem tokens")
	}
}

func TestGetUserRepassaTenantDaSessao(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{getUser: User{ID: "u2", TenantID: "tenant-a"}}
	svc := newTestService(t, repo)
	u, err := svc.GetUser(context.Background(), "tenant-a", "u2")
	if err != nil || u.ID != "u2" {
		t.Fatalf("GetUser() = (%+v,%v)", u, err)
	}
	if repo.getUserTenant != "tenant-a" || repo.getUserID != "u2" {
		t.Errorf("repositório recebeu tenant=%q user=%q", repo.getUserTenant, repo.getUserID)
	}
}

func TestCreateUserValidacoes(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name, userName, email, password, role string
	}{
		{"nome vazio", " ", "a@b.com", "SenhaSegura#2026", "agent"},
		{"email inválido", "Ana", "sem-arroba", "SenhaSegura#2026", "agent"},
		{"email com espaços", "Ana", "a b@c.com", "SenhaSegura#2026", "agent"},
		{"senha curta", "Ana", "a@b.com", "curta", "agent"},
		{"senha longa", "Ana", "a@b.com", strings.Repeat("s", maxPasswordBytes+1), "agent"},
		{"papel inválido", "Ana", "a@b.com", "SenhaSegura#2026", "superuser"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := &fakeRepo{}
			svc := newTestService(t, repo)
			_, err := svc.CreateUser(context.Background(), "tenant-a", tc.userName, tc.email, tc.password, tc.role)
			var vErr *ValidationError
			if !errors.As(err, &vErr) {
				t.Errorf("erro = %v, esperado ValidationError", err)
			}
			if repo.createCalls != 0 {
				t.Error("repositório não deveria ser chamado em entrada inválida")
			}
		})
	}
}

func TestCreateUserHashArgon2id(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{}
	svc := newTestService(t, repo)
	u, err := svc.CreateUser(context.Background(), "tenant-a", " Ana Silva ", "Ana@Example.com", "SenhaSegura#2026", "ADMIN")
	if err != nil {
		t.Fatalf("CreateUser() erro: %v", err)
	}
	if u.TenantID != "tenant-a" || u.Email != "ana@example.com" || u.Role != RoleAdmin {
		t.Errorf("usuário criado inesperado: %+v", u)
	}
	if strings.Contains(repo.createdUser.PasswordHash, "SenhaSegura#2026") {
		t.Fatal("senha em claro não pode ser armazenada")
	}
	if ok, err := VerifyPassword("SenhaSegura#2026", repo.createdUser.PasswordHash, testPepper); err != nil || !ok {
		t.Errorf("hash armazenado não valida a senha: (%v,%v)", ok, err)
	}
}
