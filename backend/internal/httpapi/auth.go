// Handlers HTTP de autenticação, sessão e usuários multi-tenant.
package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/ricardtech/deskmax-crm/backend/internal/auth"
)

const (
	accessCookieName  = "deskmax_access"
	refreshCookieName = "deskmax_refresh"
	refreshCookiePath = "/api/v1/auth"

	maxAuthBodyBytes = 4 << 10
	maxUserBodyBytes = 8 << 10
)

type principalContextKey struct{}

func principalFromContext(ctx context.Context) (auth.Principal, bool) {
	p, ok := ctx.Value(principalContextKey{}).(auth.Principal)
	return p, ok
}

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

func (s *Server) checkLoginRateLimit(ctx context.Context, ip, email string) bool {
	if s.redis == nil {
		return true
	}
	ipKey := "deskmax:ratelimit:login:ip:" + ip
	ipCount, err := s.redis.Incr(ctx, ipKey).Result()
	if err == nil {
		if ipCount == 1 {
			_ = s.redis.Expire(ctx, ipKey, time.Minute).Err()
		}
		if ipCount > 15 {
			return false
		}
	}
	normEmail := strings.ToLower(strings.TrimSpace(email))
	if normEmail != "" {
		sum := sha256.Sum256([]byte(normEmail))
		emailKey := "deskmax:ratelimit:login:email:" + hex.EncodeToString(sum[:])
		if count, err := s.redis.Get(ctx, emailKey).Int64(); err == nil && count >= 5 {
			return false
		}
	}
	return true
}

func (s *Server) recordLoginFailure(ctx context.Context, email string) {
	if s.redis == nil {
		return
	}
	normEmail := strings.ToLower(strings.TrimSpace(email))
	if normEmail == "" {
		return
	}
	sum := sha256.Sum256([]byte(normEmail))
	emailKey := "deskmax:ratelimit:login:email:" + hex.EncodeToString(sum[:])
	if count, err := s.redis.Incr(ctx, emailKey).Result(); err == nil && count == 1 {
		_ = s.redis.Expire(ctx, emailKey, 5*time.Minute).Err()
	}
}

func (s *Server) clearLoginFailures(ctx context.Context, email string) {
	if s.redis == nil {
		return
	}
	normEmail := strings.ToLower(strings.TrimSpace(email))
	if normEmail == "" {
		return
	}
	sum := sha256.Sum256([]byte(normEmail))
	_ = s.redis.Del(ctx, "deskmax:ratelimit:login:email:"+hex.EncodeToString(sum[:])).Err()
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSONBody(w, r, maxAuthBodyBytes, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "corpo JSON inválido")
		return
	}
	ip := clientIP(r)
	if !s.checkLoginRateLimit(r.Context(), ip, req.Email) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "rate_limited", "muitas tentativas de login; aguarde alguns minutos")
		return
	}
	tokens, principal, err := s.authSvc.Login(r.Context(), req.Email, req.Password, r.UserAgent(), ip)
	if err != nil {
		s.recordLoginFailure(r.Context(), req.Email)
		s.writeAuthError(w, err, "credenciais inválidas")
		return
	}
	s.clearLoginFailures(r.Context(), req.Email)
	s.setAuthCookies(w, tokens)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, authSessionResponse{
		TokenPair: tokens,
		User:      principal.User,
		Tenant:    principal.Tenant,
	})
}

func (s *Server) handleRefresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := decodeJSONBody(w, r, maxAuthBodyBytes, &req, true); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "corpo JSON inválido")
		return
	}
	refreshToken := strings.TrimSpace(req.RefreshToken)
	if refreshToken == "" {
		if c, err := r.Cookie(refreshCookieName); err == nil {
			refreshToken = c.Value
		}
	}
	tokens, principal, err := s.authSvc.Refresh(r.Context(), refreshToken, r.UserAgent(), clientIP(r))
	if err != nil {
		s.clearAuthCookies(w)
		s.writeAuthError(w, err, "refresh token inválido ou expirado")
		return
	}
	s.setAuthCookies(w, tokens)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, authSessionResponse{
		TokenPair: tokens,
		User:      principal.User,
		Tenant:    principal.Tenant,
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	accessToken := accessTokenFromRequest(r)
	refreshToken := ""
	if c, err := r.Cookie(refreshCookieName); err == nil {
		refreshToken = c.Value
	}
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if r.Body != nil {
		if err := decodeJSONBody(w, r, maxAuthBodyBytes, &req, true); err == nil && strings.TrimSpace(req.RefreshToken) != "" {
			refreshToken = strings.TrimSpace(req.RefreshToken)
		}
	}
	if err := s.authSvc.Logout(r.Context(), accessToken, refreshToken); err != nil {
		s.logger.Warn("falha ao revogar sessão no logout", "erro", err)
	}
	s.clearAuthCookies(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "autenticação necessária")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"user":   p.User,
		"tenant": p.Tenant,
	})
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "autenticação necessária")
		return
	}
	// O tenant vem exclusivamente da sessão; query/header não são consultados.
	users, err := s.authSvc.ListUsers(r.Context(), p.Tenant.ID)
	if err != nil {
		s.writeAuthError(w, err, "não foi possível listar usuários")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

func (s *Server) handleGetUser(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "autenticação necessária")
		return
	}
	userID := r.PathValue("id")
	user, err := s.authSvc.GetUser(r.Context(), p.Tenant.ID, userID)
	if err != nil {
		s.writeAuthError(w, err, "não foi possível consultar usuário")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "autenticação necessária")
		return
	}
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
		// Campo explicitamente aceito e ignorado: o tenant sempre vem da sessão.
		TenantID string `json:"tenant_id"`
	}
	if err := decodeJSONBody(w, r, maxUserBodyBytes, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "corpo JSON inválido")
		return
	}
	user, err := s.authSvc.CreateUser(r.Context(), p.Tenant.ID, req.Name, req.Email, req.Password, req.Role)
	if err != nil {
		s.writeAuthError(w, err, "não foi possível criar usuário")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": user})
}

type authSessionResponse struct {
	auth.TokenPair
	User   auth.User   `json:"user"`
	Tenant auth.Tenant `json:"tenant"`
}

func (s *Server) writeAuthError(w http.ResponseWriter, err error, fallback string) {
	var validation *auth.ValidationError
	switch {
	case errors.As(err, &validation):
		writeError(w, http.StatusBadRequest, "invalid_request", validation.Message)
	case errors.Is(err, auth.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "credenciais inválidas")
	case errors.Is(err, auth.ErrRefreshReuse):
		s.logger.Warn("refresh token reutilizado; sessões da família revogadas")
		writeError(w, http.StatusUnauthorized, "invalid_refresh_token", "refresh token inválido ou expirado")
	case errors.Is(err, auth.ErrInvalidRefresh):
		writeError(w, http.StatusUnauthorized, "invalid_refresh_token", "refresh token inválido ou expirado")
	case errors.Is(err, auth.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "unauthorized", "sessão inválida ou expirada")
	case errors.Is(err, auth.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "acesso negado")
	case errors.Is(err, auth.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "recurso não encontrado")
	case errors.Is(err, auth.ErrEmailInUse):
		writeError(w, http.StatusConflict, "email_in_use", "e-mail já cadastrado")
	default:
		s.logger.Error("erro interno em autenticação", "erro", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		_ = fallback
	}
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := accessTokenFromRequest(r)
		if token == "" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, "unauthorized", "autenticação necessária")
			return
		}
		principal, err := s.authSvc.Authenticate(r.Context(), token)
		if err != nil {
			if !errors.Is(err, auth.ErrUnauthorized) && !errors.Is(err, auth.ErrNotFound) {
				s.logger.Error("falha ao autenticar sessão", "erro", err)
			}
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, "unauthorized", "sessão inválida ou expirada")
			return
		}
		ctx := context.WithValue(r.Context(), principalContextKey{}, principal)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) requireRole(role string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := principalFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized", "autenticação necessária")
			return
		}
		if p.User.Role != role {
			writeError(w, http.StatusForbidden, "forbidden", "acesso negado")
			return
		}
		next(w, r)
	}
}

func accessTokenFromRequest(r *http.Request) string {
	if header := strings.TrimSpace(r.Header.Get("Authorization")); header != "" {
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return ""
		}
		return strings.TrimSpace(parts[1])
	}
	if c, err := r.Cookie(accessCookieName); err == nil {
		return c.Value
	}
	return ""
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return strings.TrimSpace(host)
}

func (s *Server) setAuthCookies(w http.ResponseWriter, tokens auth.TokenPair) {
	http.SetCookie(w, &http.Cookie{
		Name:     accessCookieName,
		Value:    tokens.AccessToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  tokens.AccessExpiresAt,
		MaxAge:   int(tokens.ExpiresIn),
	})
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    tokens.RefreshToken,
		Path:     refreshCookiePath,
		HttpOnly: true,
		Secure:   s.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  tokens.RefreshExpiresAt,
		MaxAge:   int(tokens.RefreshExpiresIn),
	})
}

func (s *Server) clearAuthCookies(w http.ResponseWriter) {
	for _, c := range []struct {
		name string
		path string
	}{
		{name: accessCookieName, path: "/"},
		{name: refreshCookieName, path: refreshCookiePath},
	} {
		http.SetCookie(w, &http.Cookie{
			Name:     c.name,
			Value:    "",
			Path:     c.path,
			HttpOnly: true,
			Secure:   s.cookieSecure,
			SameSite: http.SameSiteLaxMode,
			Expires:  unixEpoch,
			MaxAge:   -1,
		})
	}
}

func decodeJSONBody(w http.ResponseWriter, r *http.Request, maxBytes int64, dst any, allowEmpty bool) error {
	if r.Body == nil {
		if allowEmpty {
			return nil
		}
		return io.EOF
	}
	limited := http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(limited)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if allowEmpty && errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("corpo JSON deve conter um único objeto")
	}
	return nil
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	changer, ok := s.authSvc.(interface {
		ChangePassword(ctx context.Context, tenantID, userID, currentPassword, newPassword string) error
	})
	if !ok {
		writeError(w, http.StatusNotImplemented, "not_implemented", "alteração de senha indisponível")
		return
	}
	var req struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := decodeJSONBody(w, r, maxAuthBodyBytes, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "corpo JSON inválido")
		return
	}
	if err := changer.ChangePassword(r.Context(), p.Tenant.ID, p.User.ID, req.CurrentPassword, req.NewPassword); err != nil {
		s.writeAuthError(w, err, "não foi possível alterar a senha")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}
