package auth

import (
	"errors"
	"fmt"
	"strings"
)

// Erros sentinela mapeados para respostas HTTP seguras.
var (
	ErrInvalidCredentials = errors.New("credenciais inválidas")
	ErrUnauthorized       = errors.New("sessão inválida ou expirada")
	ErrInvalidRefresh     = errors.New("refresh token inválido ou expirado")
	ErrRefreshReuse       = errors.New("reutilização de refresh token detectada")
	ErrForbidden          = errors.New("acesso negado")
	ErrNotFound           = errors.New("recurso não encontrado")
	ErrEmailInUse         = errors.New("e-mail já cadastrado")
)

// ValidationError indica dados de entrada inválidos com mensagem segura para o cliente.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func validationErrorf(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

func isValidationError(err error) bool {
	var v *ValidationError
	return errors.As(err, &v)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func truncate(value string, max int) string {
	value = strings.TrimSpace(value)
	if max <= 0 || len(value) <= max {
		return value
	}
	return value[:max]
}
