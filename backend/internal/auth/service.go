package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	minPasswordBytes = 8
	maxPasswordBytes = 128
	maxEmailLength   = 255
	maxNameLength    = 255
)

// Options configura o serviço de autenticação.
type Options struct {
	Pepper     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
	Logger     *slog.Logger
}

// Service orquestra login, refresh com rotação, logout, autenticação de sessão
// e operações de usuários sempre isoladas pelo tenant da sessão.
type Service struct {
	repo       Repository
	pepper     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
	logger     *slog.Logger
	now        func() time.Time
	random     io.Reader
	dummyHash  string
}

// NewService valida opções e prepara o serviço (incluindo hash dummy para
// mitigar diferença de tempo entre e-mail inexistente e senha incorreta).
func NewService(repo Repository, opts Options) (*Service, error) {
	if repo == nil {
		return nil, errors.New("repositório de autenticação é obrigatório")
	}
	if len(opts.Pepper) < 32 {
		return nil, errors.New("AUTH_PEPPER deve ter ao menos 32 bytes")
	}
	if opts.AccessTTL <= 0 || opts.RefreshTTL <= 0 || opts.RefreshTTL <= opts.AccessTTL {
		return nil, errors.New("TTLs de autenticação inválidos")
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	dummyHash, err := HashPassword("deskmax-dummy-password-nao-utilizada", []byte(opts.Pepper))
	if err != nil {
		return nil, err
	}
	return &Service{
		repo:       repo,
		pepper:     []byte(opts.Pepper),
		accessTTL:  opts.AccessTTL,
		refreshTTL: opts.RefreshTTL,
		logger:     opts.Logger,
		now:        time.Now,
		random:     rand.Reader,
		dummyHash:  dummyHash,
	}, nil
}

func (s *Service) hashToken(raw string) string {
	return HashToken(raw, s.pepper)
}

func (s *Service) issueTokens(now time.Time) (accessRaw, refreshRaw, accessHash, refreshHash string, accessExp, refreshExp time.Time, err error) {
	accessRaw, err = generateOpaqueToken(AccessTokenPrefix, s.random)
	if err != nil {
		return "", "", "", "", time.Time{}, time.Time{}, err
	}
	refreshRaw, err = generateOpaqueToken(RefreshTokenPrefix, s.random)
	if err != nil {
		return "", "", "", "", time.Time{}, time.Time{}, err
	}
	accessExp = now.Add(s.accessTTL)
	refreshExp = now.Add(s.refreshTTL)
	return accessRaw, refreshRaw, s.hashToken(accessRaw), s.hashToken(refreshRaw), accessExp, refreshExp, nil
}

// Login valida e-mail/senha com Argon2id + pepper e cria uma nova sessão.
// Falhas de credencial retornam sempre o mesmo erro genérico.
func (s *Service) Login(ctx context.Context, email, password, userAgent, ip string) (TokenPair, Principal, error) {
	email = normalizeEmail(email)
	if email == "" || password == "" || len(password) > maxPasswordBytes || len(email) > maxEmailLength {
		return TokenPair{}, Principal{}, ErrInvalidCredentials
	}

	user, err := s.repo.FindUserByEmail(ctx, email)
	if errors.Is(err, ErrNotFound) {
		_, _ = VerifyPassword(password, s.dummyHash, s.pepper)
		return TokenPair{}, Principal{}, ErrInvalidCredentials
	}
	if err != nil {
		return TokenPair{}, Principal{}, err
	}

	valid, err := VerifyPassword(password, user.PasswordHash, s.pepper)
	if err != nil || !valid {
		return TokenPair{}, Principal{}, ErrInvalidCredentials
	}
	if !user.Active {
		return TokenPair{}, Principal{}, ErrInvalidCredentials
	}

	tenant, err := s.repo.FindTenant(ctx, user.TenantID)
	if errors.Is(err, ErrNotFound) || (err == nil && !tenant.Active) {
		return TokenPair{}, Principal{}, ErrInvalidCredentials
	}
	if err != nil {
		return TokenPair{}, Principal{}, err
	}

	now := s.now()
	accessRaw, refreshRaw, accessHash, refreshHash, accessExp, refreshExp, err := s.issueTokens(now)
	if err != nil {
		return TokenPair{}, Principal{}, err
	}

	session, err := s.repo.CreateSession(ctx, Session{
		TenantID:         user.TenantID,
		UserID:           user.ID,
		RefreshTokenHash: refreshHash,
		AccessTokenHash:  accessHash,
		AccessExpiresAt:  accessExp,
		RefreshExpiresAt: refreshExp,
		UserAgent:        truncate(userAgent, 512),
		IPAddress:        truncate(ip, 64),
	})
	if err != nil {
		return TokenPair{}, Principal{}, err
	}

	user.PasswordHash = ""
	pair := TokenPair{
		TokenType:        "Bearer",
		AccessToken:      accessRaw,
		RefreshToken:     refreshRaw,
		AccessExpiresAt:  accessExp,
		RefreshExpiresAt: refreshExp,
		ExpiresIn:        int64(s.accessTTL.Seconds()),
		RefreshExpiresIn: int64(s.refreshTTL.Seconds()),
	}
	principal := Principal{SessionID: session.ID, FamilyID: session.FamilyID, User: user, Tenant: tenant}
	s.logger.Info("login efetuado", "user_id", user.ID, "tenant_id", tenant.ID, "session_id", session.ID)
	return pair, principal, nil
}

// Refresh valida o refresh token, aplica rotação com detecção de reuso e emite
// um novo par access/refresh pertencente à mesma família e tenant.
func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent, ip string) (TokenPair, Principal, error) {
	if !looksLikeToken(refreshToken, RefreshTokenPrefix) {
		return TokenPair{}, Principal{}, ErrInvalidRefresh
	}
	now := s.now()
	accessRaw, refreshRaw, accessHash, refreshHash, accessExp, refreshExp, err := s.issueTokens(now)
	if err != nil {
		return TokenPair{}, Principal{}, err
	}

	sc, err := s.repo.RotateSession(ctx, s.hashToken(refreshToken), Session{
		RefreshTokenHash: refreshHash,
		AccessTokenHash:  accessHash,
		AccessExpiresAt:  accessExp,
		RefreshExpiresAt: refreshExp,
		UserAgent:        truncate(userAgent, 512),
		IPAddress:        truncate(ip, 64),
	}, now)
	if errors.Is(err, ErrRefreshReuse) {
		s.logger.Warn("reutilização de refresh token detectada; família revogada")
		return TokenPair{}, Principal{}, ErrRefreshReuse
	}
	if err != nil {
		return TokenPair{}, Principal{}, err
	}

	sc.User.PasswordHash = ""
	pair := TokenPair{
		TokenType:        "Bearer",
		AccessToken:      accessRaw,
		RefreshToken:     refreshRaw,
		AccessExpiresAt:  accessExp,
		RefreshExpiresAt: refreshExp,
		ExpiresIn:        int64(s.accessTTL.Seconds()),
		RefreshExpiresIn: int64(s.refreshTTL.Seconds()),
	}
	principal := Principal{SessionID: sc.Session.ID, FamilyID: sc.Session.FamilyID, User: sc.User, Tenant: sc.Tenant}
	return pair, principal, nil
}

// Logout revoga toda a família de sessões associada ao access/refresh token.
// É idempotente: tokens ausentes ou já revogados não geram erro.
func (s *Service) Logout(ctx context.Context, accessToken, refreshToken string) error {
	var accessHash, refreshHash string
	if accessToken != "" && len(accessToken) <= maxTokenLength {
		accessHash = s.hashToken(accessToken)
	}
	if refreshToken != "" && len(refreshToken) <= maxTokenLength {
		refreshHash = s.hashToken(refreshToken)
	}
	if accessHash == "" && refreshHash == "" {
		return nil
	}
	return s.repo.RevokeFamiliesByTokens(ctx, accessHash, refreshHash, s.now())
}

// Authenticate valida o access token opaco e retorna a identidade da sessão.
// Usuário ou tenant inativos invalidam a sessão imediatamente.
func (s *Service) Authenticate(ctx context.Context, accessToken string) (Principal, error) {
	if !looksLikeToken(accessToken, AccessTokenPrefix) {
		return Principal{}, ErrUnauthorized
	}
	sc, err := s.repo.FindSessionContextByAccessHash(ctx, s.hashToken(accessToken), s.now())
	if errors.Is(err, ErrNotFound) {
		return Principal{}, ErrUnauthorized
	}
	if err != nil {
		return Principal{}, err
	}
	if !sc.User.Active || !sc.Tenant.Active {
		return Principal{}, ErrUnauthorized
	}
	sc.User.PasswordHash = ""
	return Principal{SessionID: sc.Session.ID, FamilyID: sc.Session.FamilyID, User: sc.User, Tenant: sc.Tenant}, nil
}

// ListUsers lista usuários apenas do tenant informado (derivado da sessão).
func (s *Service) ListUsers(ctx context.Context, tenantID string) ([]User, error) {
	if strings.TrimSpace(tenantID) == "" {
		return nil, ErrUnauthorized
	}
	return s.repo.ListUsers(ctx, tenantID)
}

// GetUser busca um usuário dentro do tenant da sessão. IDs de outro tenant
// retornam ErrNotFound para não revelar existência (IDOR/BOLA).
func (s *Service) GetUser(ctx context.Context, tenantID, userID string) (User, error) {
	if strings.TrimSpace(tenantID) == "" || strings.TrimSpace(userID) == "" {
		return User{}, ErrNotFound
	}
	return s.repo.FindUserByID(ctx, tenantID, userID)
}

// CreateUser cria um usuário no tenant da sessão com senha Argon2id + pepper.
// O tenant nunca é aceito do payload: é sempre o tenant derivado da sessão.
func (s *Service) CreateUser(ctx context.Context, tenantID, name, email, password, role string) (User, error) {
	name = strings.TrimSpace(name)
	email = normalizeEmail(email)
	role = strings.ToLower(strings.TrimSpace(role))

	if n := utf8.RuneCountInString(name); n < 1 || n > maxNameLength {
		return User{}, validationErrorf("nome é obrigatório e deve ter até %d caracteres", maxNameLength)
	}
	if err := validateEmail(email); err != nil {
		return User{}, err
	}
	if len(password) < minPasswordBytes || len(password) > maxPasswordBytes {
		return User{}, validationErrorf("senha deve ter entre %d e %d bytes", minPasswordBytes, maxPasswordBytes)
	}
	switch role {
	case RoleAdmin, RoleSupervisor, RoleAgent:
	default:
		return User{}, validationErrorf("papel inválido (use admin, supervisor ou agent)")
	}
	if strings.TrimSpace(tenantID) == "" {
		return User{}, ErrUnauthorized
	}

	hash, err := HashPassword(password, s.pepper)
	if err != nil {
		return User{}, err
	}
	user, err := s.repo.CreateUser(ctx, User{
		TenantID:     tenantID,
		Name:         name,
		Email:        email,
		PasswordHash: hash,
		Role:         role,
		Active:       true,
	})
	if err != nil {
		return User{}, err
	}
	user.PasswordHash = ""
	s.logger.Info("usuário criado", "user_id", user.ID, "tenant_id", user.TenantID, "role", user.Role)
	return user, nil
}

func validateEmail(email string) error {
	if email == "" || len(email) > maxEmailLength || strings.ContainsAny(email, " \t\r\n") {
		return validationErrorf("e-mail inválido")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Name != "" || !strings.EqualFold(addr.Address, email) || !strings.Contains(email, "@") {
		return validationErrorf("e-mail inválido")
	}
	return nil
}

func (s *Service) ChangePassword(ctx context.Context, tenantID, userID, currentPassword, newPassword string) error {
	if len(newPassword) < 8 {
		return validationErrorf("nova senha deve ter pelo menos 8 caracteres")
	}
	u, err := s.repo.FindUserByID(ctx, tenantID, userID)
	if err != nil {
		return err
	}
	ok, err := VerifyPassword(currentPassword, u.PasswordHash, s.pepper)
	if err != nil || !ok {
		return ErrInvalidCredentials
	}
	hash, err := HashPassword(newPassword, s.pepper)
	if err != nil {
		return err
	}
	updater, ok := s.repo.(interface {
		UpdatePasswordHash(ctx context.Context, tenantID, userID, passwordHash string) error
	})
	if !ok {
		return errors.New("repositório não suporta atualização de senha")
	}
	return updater.UpdatePasswordHash(ctx, tenantID, userID, hash)
}
