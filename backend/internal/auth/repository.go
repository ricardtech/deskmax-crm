package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository define a persistência usada pelo serviço de autenticação.
// Todas as consultas de domínio são explicitamente filtradas por tenant.
type Repository interface {
	FindUserByEmail(ctx context.Context, email string) (User, error)
	FindTenant(ctx context.Context, tenantID string) (Tenant, error)
	CreateSession(ctx context.Context, session Session) (Session, error)
	RotateSession(ctx context.Context, oldRefreshHash string, next Session, now time.Time) (SessionContext, error)
	RevokeFamiliesByTokens(ctx context.Context, accessHash, refreshHash string, now time.Time) error
	FindSessionContextByAccessHash(ctx context.Context, accessHash string, now time.Time) (SessionContext, error)
	ListUsers(ctx context.Context, tenantID string) ([]User, error)
	FindUserByID(ctx context.Context, tenantID, userID string) (User, error)
	CreateUser(ctx context.Context, user User) (User, error)
}

// PostgresRepository implementa Repository usando pgxpool no PostgreSQL central.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository valida o pool e cria o repositório de autenticação.
func NewPostgresRepository(pool *pgxpool.Pool) (*PostgresRepository, error) {
	if pool == nil {
		return nil, errors.New("pool PostgreSQL é obrigatório")
	}
	return &PostgresRepository{pool: pool}, nil
}

func isPgErrorCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}

func mapInvalidUUID(err error) error {
	if isPgErrorCode(err, "22P02") {
		return ErrNotFound
	}
	return err
}

func (r *PostgresRepository) FindUserByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, tenant_id::text, name, email, password_hash, role, active, online, created_at
		FROM users
		WHERE lower(email) = lower($1)
		LIMIT 1`, strings.TrimSpace(email),
	).Scan(&u.ID, &u.TenantID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.Active, &u.Online, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("buscar usuário por e-mail: %w", err)
	}
	return u, nil
}

func (r *PostgresRepository) FindTenant(ctx context.Context, tenantID string) (Tenant, error) {
	var t Tenant
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, name, plan, active
		FROM tenants
		WHERE id = $1::uuid`, tenantID,
	).Scan(&t.ID, &t.Name, &t.Plan, &t.Active)
	if errors.Is(err, pgx.ErrNoRows) || isPgErrorCode(err, "22P02") {
		return Tenant{}, ErrNotFound
	}
	if err != nil {
		return Tenant{}, fmt.Errorf("buscar tenant: %w", err)
	}
	return t, nil
}

func (r *PostgresRepository) CreateSession(ctx context.Context, session Session) (Session, error) {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO auth_sessions (
			tenant_id, user_id, family_id, refresh_token_hash, access_token_hash,
			access_expires_at, refresh_expires_at, user_agent, ip_address
		) VALUES ($1::uuid, $2::uuid, gen_random_uuid(), $3, $4, $5, $6, $7, $8)
		RETURNING id::text, family_id::text, created_at`,
		session.TenantID, session.UserID, session.RefreshTokenHash, session.AccessTokenHash,
		session.AccessExpiresAt, session.RefreshExpiresAt, session.UserAgent, session.IPAddress,
	).Scan(&session.ID, &session.FamilyID, &session.CreatedAt)
	if err != nil {
		return Session{}, fmt.Errorf("criar sessão: %w", err)
	}
	return session, nil
}

func (r *PostgresRepository) RotateSession(ctx context.Context, oldRefreshHash string, next Session, now time.Time) (SessionContext, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return SessionContext{}, fmt.Errorf("iniciar transação de refresh: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var old Session
	err = tx.QueryRow(ctx, `
		SELECT id::text, tenant_id::text, user_id::text, family_id::text,
		       refresh_expires_at, revoked_at, replaced_by_id::text
		FROM auth_sessions
		WHERE refresh_token_hash = $1
		FOR UPDATE`, oldRefreshHash,
	).Scan(&old.ID, &old.TenantID, &old.UserID, &old.FamilyID,
		&old.RefreshExpiresAt, &old.RevokedAt, &old.ReplacedByID)
	if errors.Is(err, pgx.ErrNoRows) {
		return SessionContext{}, ErrInvalidRefresh
	}
	if err != nil {
		return SessionContext{}, fmt.Errorf("consultar sessão para refresh: %w", err)
	}

	// Token já rotacionado sendo reutilizado: revoga toda a família (reuse detection).
	if old.ReplacedByID != nil {
		if _, err := tx.Exec(ctx, `
			UPDATE auth_sessions
			SET revoked_at = COALESCE(revoked_at, $1)
			WHERE family_id = $2::uuid AND revoked_at IS NULL`, now, old.FamilyID,
		); err != nil {
			return SessionContext{}, fmt.Errorf("revogar família por reuso de refresh: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return SessionContext{}, fmt.Errorf("commit da revogação por reuso: %w", err)
		}
		return SessionContext{}, ErrRefreshReuse
	}
	// Sessão revogada (logout/revogação administrativa) não pode ser renovada.
	if old.RevokedAt != nil {
		return SessionContext{}, ErrInvalidRefresh
	}
	if !old.RefreshExpiresAt.After(now) {
		return SessionContext{}, ErrInvalidRefresh
	}

	user, err := findUserByIDTenantTx(ctx, tx, old.TenantID, old.UserID)
	if errors.Is(err, ErrNotFound) {
		return SessionContext{}, ErrInvalidRefresh
	}
	if err != nil {
		return SessionContext{}, err
	}
	tenant, err := findTenantTx(ctx, tx, old.TenantID)
	if errors.Is(err, ErrNotFound) {
		return SessionContext{}, ErrInvalidRefresh
	}
	if err != nil {
		return SessionContext{}, err
	}
	if !user.Active || !tenant.Active {
		return SessionContext{}, ErrInvalidRefresh
	}

	next.TenantID = old.TenantID
	next.UserID = old.UserID
	next.FamilyID = old.FamilyID
	if err := tx.QueryRow(ctx, `
		INSERT INTO auth_sessions (
			tenant_id, user_id, family_id, refresh_token_hash, access_token_hash,
			access_expires_at, refresh_expires_at, user_agent, ip_address
		) VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7, $8, $9)
		RETURNING id::text, created_at`,
		next.TenantID, next.UserID, next.FamilyID, next.RefreshTokenHash, next.AccessTokenHash,
		next.AccessExpiresAt, next.RefreshExpiresAt, next.UserAgent, next.IPAddress,
	).Scan(&next.ID, &next.CreatedAt); err != nil {
		return SessionContext{}, fmt.Errorf("criar nova sessão rotacionada: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE auth_sessions
		SET revoked_at = $1, replaced_by_id = $2::uuid, last_used_at = $1
		WHERE id = $3::uuid AND revoked_at IS NULL`,
		now, next.ID, old.ID,
	); err != nil {
		return SessionContext{}, fmt.Errorf("revogar sessão rotacionada: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return SessionContext{}, fmt.Errorf("commit da rotação de sessão: %w", err)
	}
	return SessionContext{Session: next, User: user, Tenant: tenant}, nil
}

func (r *PostgresRepository) RevokeFamiliesByTokens(ctx context.Context, accessHash, refreshHash string, now time.Time) error {
	if accessHash == "" && refreshHash == "" {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE auth_sessions
		SET revoked_at = COALESCE(revoked_at, $1)
		WHERE revoked_at IS NULL
		  AND family_id IN (
			SELECT family_id FROM auth_sessions
			WHERE ($2 <> '' AND access_token_hash = $2)
			   OR ($3 <> '' AND refresh_token_hash = $3)
		  )`, now, accessHash, refreshHash)
	if err != nil {
		return fmt.Errorf("revogar sessões: %w", err)
	}
	return nil
}

func (r *PostgresRepository) FindSessionContextByAccessHash(ctx context.Context, accessHash string, now time.Time) (SessionContext, error) {
	var sc SessionContext
	err := r.pool.QueryRow(ctx, `
		SELECT s.id::text, s.family_id::text, s.tenant_id::text, s.user_id::text,
		       u.name, u.email, u.password_hash, u.role, u.active, u.online, u.created_at,
		       t.name, t.plan, t.active
		FROM auth_sessions s
		JOIN users u ON u.id = s.user_id
		JOIN tenants t ON t.id = s.tenant_id
		WHERE s.access_token_hash = $1
		  AND s.revoked_at IS NULL
		  AND s.access_expires_at > $2`,
		accessHash, now,
	).Scan(
		&sc.Session.ID, &sc.Session.FamilyID, &sc.Session.TenantID, &sc.Session.UserID,
		&sc.User.Name, &sc.User.Email, &sc.User.PasswordHash, &sc.User.Role,
		&sc.User.Active, &sc.User.Online, &sc.User.CreatedAt,
		&sc.Tenant.Name, &sc.Tenant.Plan, &sc.Tenant.Active,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return SessionContext{}, ErrNotFound
	}
	if err != nil {
		return SessionContext{}, fmt.Errorf("consultar sessão por access token: %w", err)
	}
	sc.User.ID = sc.Session.UserID
	sc.User.TenantID = sc.Session.TenantID
	sc.Tenant.ID = sc.Session.TenantID
	return sc, nil
}

func (r *PostgresRepository) ListUsers(ctx context.Context, tenantID string) ([]User, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, tenant_id::text, name, email, role, active, online, created_at
		FROM users
		WHERE tenant_id = $1::uuid
		ORDER BY name, id`, tenantID)
	if isPgErrorCode(err, "22P02") {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("listar usuários: %w", err)
	}
	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.TenantID, &u.Name, &u.Email, &u.Role, &u.Active, &u.Online, &u.CreatedAt); err != nil {
			return nil, fmt.Errorf("ler usuário: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterar usuários: %w", err)
	}
	return users, nil
}

func (r *PostgresRepository) FindUserByID(ctx context.Context, tenantID, userID string) (User, error) {
	var u User
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, tenant_id::text, name, email, role, active, online, created_at
		FROM users
		WHERE tenant_id = $1::uuid AND id = $2::uuid`, tenantID, userID,
	).Scan(&u.ID, &u.TenantID, &u.Name, &u.Email, &u.Role, &u.Active, &u.Online, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) || isPgErrorCode(err, "22P02") {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("buscar usuário do tenant: %w", err)
	}
	return u, nil
}

func findUserByIDTenantTx(ctx context.Context, tx pgx.Tx, tenantID, userID string) (User, error) {
	var u User
	err := tx.QueryRow(ctx, `
		SELECT id::text, tenant_id::text, name, email, password_hash, role, active, online, created_at
		FROM users
		WHERE tenant_id = $1::uuid AND id = $2::uuid`, tenantID, userID,
	).Scan(&u.ID, &u.TenantID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.Active, &u.Online, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) || isPgErrorCode(err, "22P02") {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("buscar usuário da sessão: %w", err)
	}
	return u, nil
}

func findTenantTx(ctx context.Context, tx pgx.Tx, tenantID string) (Tenant, error) {
	var t Tenant
	err := tx.QueryRow(ctx, `
		SELECT id::text, name, plan, active
		FROM tenants
		WHERE id = $1::uuid`, tenantID,
	).Scan(&t.ID, &t.Name, &t.Plan, &t.Active)
	if errors.Is(err, pgx.ErrNoRows) || isPgErrorCode(err, "22P02") {
		return Tenant{}, ErrNotFound
	}
	if err != nil {
		return Tenant{}, fmt.Errorf("buscar tenant da sessão: %w", err)
	}
	return t, nil
}

func (r *PostgresRepository) CreateUser(ctx context.Context, user User) (User, error) {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO users (tenant_id, name, email, password_hash, role, active)
		VALUES ($1::uuid, $2, $3, $4, $5, $6)
		RETURNING id::text, tenant_id::text, name, email, password_hash, role, active, online, created_at`,
		user.TenantID, user.Name, user.Email, user.PasswordHash, user.Role, user.Active,
	).Scan(&user.ID, &user.TenantID, &user.Name, &user.Email, &user.PasswordHash,
		&user.Role, &user.Active, &user.Online, &user.CreatedAt)
	if isPgErrorCode(err, "23505") {
		return User{}, ErrEmailInUse
	}
	if isPgErrorCode(err, "22P02") {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("criar usuário: %w", err)
	}
	return user, nil
}

func (r *PostgresRepository) UpdatePasswordHash(ctx context.Context, tenantID, userID, passwordHash string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE users SET password_hash = $1, updated_at = NOW()
		WHERE id = $2::uuid AND tenant_id = $3::uuid AND active = true`,
		passwordHash, userID, tenantID)
	if err != nil {
		return fmt.Errorf("atualizar senha: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
