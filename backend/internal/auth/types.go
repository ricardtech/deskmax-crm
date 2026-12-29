// Package auth implementa autenticação, sessões opacas e autorização
// multi-tenant do backend DeskMax.
package auth

import "time"

// Papéis reconhecidos de usuário dentro de um tenant.
const (
	RoleAdmin      = "admin"
	RoleSupervisor = "supervisor"
	RoleAgent      = "agent"
)

// User representa um usuário persistido na tabela users.
// PasswordHash nunca é serializado em respostas HTTP.
type User struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	Active       bool      `json:"active"`
	Online       bool      `json:"online"`
	CreatedAt    time.Time `json:"created_at"`
}

// Tenant representa o tenant (empresa) ao qual a sessão pertence.
type Tenant struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Plan   string `json:"plan"`
	Active bool   `json:"active"`
}

// Principal é a identidade autenticada extraída exclusivamente da sessão.
// O tenant nunca é aceito de query, body ou header enviados pelo cliente.
type Principal struct {
	SessionID string
	FamilyID  string
	User      User
	Tenant    Tenant
}

// Session representa uma linha de auth_sessions. Apenas hashes HMAC dos
// tokens são persistidos; os tokens opacos existem somente em memória/trânsito.
type Session struct {
	ID               string
	TenantID         string
	UserID           string
	FamilyID         string
	RefreshTokenHash string
	AccessTokenHash  string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
	RevokedAt        *time.Time
	ReplacedByID     *string
	UserAgent        string
	IPAddress        string
	CreatedAt        time.Time
}

// SessionContext agrega a sessão e os registros de usuário/tenant associados.
type SessionContext struct {
	Session Session
	User    User
	Tenant  Tenant
}

// TokenPair é o par de tokens opacos emitido no login e na rotação do refresh.
type TokenPair struct {
	TokenType        string    `json:"token_type"`
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token"`
	AccessExpiresAt  time.Time `json:"access_expires_at"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at"`
	ExpiresIn        int64     `json:"expires_in"`
	RefreshExpiresIn int64     `json:"refresh_expires_in"`
}
