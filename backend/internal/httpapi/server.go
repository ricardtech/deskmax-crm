// Package httpapi expõe o servidor HTTP do DeskMax (healthchecks e rotas da API).
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/ricardtech/deskmax-crm/backend/internal/auth"
)

// Dependency representa uma dependência externa verificada pelo readiness.
type Dependency struct {
	Name string
	Ping func(context.Context) error
}

// AuthService é a interface HTTP do serviço de autenticação (permite fakes em testes).
type AuthService interface {
	Login(ctx context.Context, email, password, userAgent, ip string) (auth.TokenPair, auth.Principal, error)
	Refresh(ctx context.Context, refreshToken, userAgent, ip string) (auth.TokenPair, auth.Principal, error)
	Logout(ctx context.Context, accessToken, refreshToken string) error
	Authenticate(ctx context.Context, accessToken string) (auth.Principal, error)
	ListUsers(ctx context.Context, tenantID string) ([]auth.User, error)
	GetUser(ctx context.Context, tenantID, userID string) (auth.User, error)
	CreateUser(ctx context.Context, tenantID, name, email, password, role string) (auth.User, error)
}

// Option configura o servidor HTTP.
type Option func(*Server)

// WithDependency adiciona uma dependência verificada por GET /readyz.
func WithDependency(name string, ping func(context.Context) error) Option {
	return func(s *Server) {
		s.deps = append(s.deps, Dependency{Name: name, Ping: ping})
	}
}

// WithReadinessTimeout define o tempo máximo total das verificações de readiness.
func WithReadinessTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		if timeout > 0 {
			s.readinessTimeout = timeout
		}
	}
}

// WithAuth habilita as rotas de autenticação, sessão e usuários.
func WithAuth(svc AuthService) Option {
	return func(s *Server) {
		s.authSvc = svc
	}
}

// WithCookieSecure controla o atributo Secure dos cookies de sessão (default true).
func WithCookieSecure(secure bool) Option {
	return func(s *Server) {
		s.cookieSecure = secure
	}
}

// WithRedis injeta o cliente Redis para rate limiting e cache.
func WithRedis(client *redis.Client) Option {
	return func(s *Server) {
		s.redis = client
	}
}

// WithCRM habilita os módulos CRM (tickets, kanban, fluxos, IA, SSE e SPA).
func WithCRM(deps *CRMDeps) Option {
	return func(s *Server) {
		s.crm = deps
	}
}

// Server encapsula o handler HTTP e suas dependências.
type Server struct {
	mux              *http.ServeMux
	logger           *slog.Logger
	deps             []Dependency
	readinessTimeout time.Duration
	authSvc          AuthService
	cookieSecure     bool
	redis            *redis.Client
	crm              *CRMDeps
}

// NewServer cria o servidor com as rotas base e middlewares essenciais.
func NewServer(logger *slog.Logger, opts ...Option) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	s := &Server{
		mux:              http.NewServeMux(),
		logger:           logger,
		readinessTimeout: 2 * time.Second,
		cookieSecure:     true,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	s.routes()
	return s
}

// Handler retorna o http.Handler raiz (para uso em http.Server e testes).
func (s *Server) Handler() http.Handler {
	return securityHeaders(s.requestLog(s.mux))
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealthz)
	s.mux.HandleFunc("GET /readyz", s.handleReadyz)

	if s.authSvc != nil {
		s.mux.HandleFunc("POST /api/v1/auth/login", s.handleLogin)
		s.mux.HandleFunc("POST /api/v1/auth/refresh", s.handleRefresh)
		s.mux.HandleFunc("POST /api/v1/auth/logout", s.handleLogout)
		s.mux.HandleFunc("GET /api/v1/auth/me", s.requireAuth(s.handleMe))
		s.mux.HandleFunc("POST /api/v1/auth/change-password", s.requireAuth(s.handleChangePassword))
		s.mux.HandleFunc("GET /api/v1/users", s.requireAuth(s.handleListUsers))
		s.mux.HandleFunc("POST /api/v1/users", s.requireAuth(s.requireRole(auth.RoleAdmin, s.handleCreateUser)))
		s.mux.HandleFunc("GET /api/v1/users/{id}", s.requireAuth(s.handleGetUser))
	}

	if s.crm != nil {
		s.mux.HandleFunc("GET /api/tickets", s.requireAuth(s.handleListTickets))
		s.mux.HandleFunc("GET /api/tickets/{id}/messages", s.requireAuth(s.handleTicketMessages))
		s.mux.HandleFunc("POST /api/tickets/{id}/send", s.requireAuth(s.handleSendTicketMessage))
		s.mux.HandleFunc("POST /api/tickets/{id}/close", s.requireAuth(s.handleCloseTicket))
		s.mux.HandleFunc("POST /api/tickets/{id}/transfer", s.requireAuth(s.handleTransferTicket))
		s.mux.HandleFunc("POST /api/tickets/{id}/toggle-ai", s.requireAuth(s.handleToggleTicketAI))

		s.mux.HandleFunc("GET /api/kanban/lanes", s.requireAuth(s.handleKanbanLanes))
		s.mux.HandleFunc("POST /api/kanban/cards", s.requireAuth(s.handleCreateKanbanCard))
		s.mux.HandleFunc("PUT /api/kanban/cards/{id}/move", s.requireAuth(s.handleMoveKanbanCard))
		s.mux.HandleFunc("PUT /api/kanban/cards/{id}", s.requireAuth(s.handleUpdateKanbanCard))
		s.mux.HandleFunc("DELETE /api/kanban/cards/{id}", s.requireAuth(s.handleDeleteKanbanCard))
		s.mux.HandleFunc("GET /api/dashboard", s.requireAuth(s.handleDashboard))
		s.mux.HandleFunc("GET /api/contacts", s.requireAuth(s.handleListContacts))
		s.mux.HandleFunc("POST /api/contacts", s.requireAuth(s.handleCreateContact))
		s.mux.HandleFunc("PUT /api/contacts/{id}", s.requireAuth(s.handleUpdateContact))
		s.mux.HandleFunc("DELETE /api/contacts/{id}", s.requireAuth(s.handleDeleteContact))
		s.mux.HandleFunc("GET /api/contacts/{id}/details", s.requireAuth(s.handleContactDetails))

		s.mux.HandleFunc("GET /api/instances", s.requireAuth(s.handleListInstances))
		s.mux.HandleFunc("POST /api/instances", s.requireAuth(s.handleCreateInstance))
		s.mux.HandleFunc("GET /api/instances/{id}/qrcode", s.requireAuth(s.handleInstanceQRCode))
		s.mux.HandleFunc("DELETE /api/instances/{id}", s.requireAuth(s.handleDeleteInstance))

		s.mux.HandleFunc("GET /api/queues", s.requireAuth(s.handleListQueues))
		s.mux.HandleFunc("POST /api/queues", s.requireAuth(s.handleCreateQueue))
		s.mux.HandleFunc("PUT /api/queues/{id}", s.requireAuth(s.handleUpdateQueue))
		s.mux.HandleFunc("DELETE /api/queues/{id}", s.requireAuth(s.handleDeleteQueue))
		s.mux.HandleFunc("GET /api/users", s.requireAuth(s.handleCRMUsers))
		s.mux.HandleFunc("GET /api/quick-replies", s.requireAuth(s.handleQuickReplies))
		s.mux.HandleFunc("POST /api/quick-replies", s.requireAuth(s.handleCreateQuickReply))
		s.mux.HandleFunc("PUT /api/quick-replies/{id}", s.requireAuth(s.handleUpdateQuickReply))
		s.mux.HandleFunc("DELETE /api/quick-replies/{id}", s.requireAuth(s.handleDeleteQuickReply))

		s.mux.HandleFunc("GET /api/radar", s.requireAuth(s.handleRadar))
		s.mux.HandleFunc("POST /api/contacts/import", s.requireAuth(s.handleImportContacts))
		s.mux.HandleFunc("GET /api/products", s.requireAuth(s.handleListProducts))
		s.mux.HandleFunc("POST /api/products", s.requireAuth(s.handleCreateProduct))
		s.mux.HandleFunc("PUT /api/products/{id}", s.requireAuth(s.handleUpdateProduct))
		s.mux.HandleFunc("DELETE /api/products/{id}", s.requireAuth(s.handleDeleteProduct))
		s.mux.HandleFunc("GET /api/tasks", s.requireAuth(s.handleListTasks))
		s.mux.HandleFunc("POST /api/tasks", s.requireAuth(s.handleCreateTask))
		s.mux.HandleFunc("PUT /api/tasks/{id}", s.requireAuth(s.handleUpdateTask))
		s.mux.HandleFunc("DELETE /api/tasks/{id}", s.requireAuth(s.handleDeleteTask))
		s.mux.HandleFunc("POST /api/kanban/lanes", s.requireAuth(s.handleCreateKanbanLane))
		s.mux.HandleFunc("PUT /api/kanban/lanes/{id}", s.requireAuth(s.handleUpdateKanbanLane))
		s.mux.HandleFunc("DELETE /api/kanban/lanes/{id}", s.requireAuth(s.handleDeleteKanbanLane))
		s.mux.HandleFunc("GET /api/tags", s.requireAuth(s.handleListTags))
		s.mux.HandleFunc("POST /api/tags", s.requireAuth(s.handleCreateTag))
		s.mux.HandleFunc("PUT /api/tags/{id}", s.requireAuth(s.handleUpdateTag))
		s.mux.HandleFunc("DELETE /api/tags/{id}", s.requireAuth(s.handleDeleteTag))
		s.mux.HandleFunc("GET /api/ai/agents", s.requireAuth(s.handleListAIAgents))
		s.mux.HandleFunc("POST /api/ai/agents", s.requireAuth(s.handleCreateAIAgent))
		s.mux.HandleFunc("DELETE /api/ai/agents/{id}", s.requireAuth(s.handleDeleteAIAgent))
		s.mux.HandleFunc("GET /api/ai/followups", s.requireAuth(s.handleListAIFollowups))
		s.mux.HandleFunc("POST /api/ai/followups", s.requireAuth(s.handleCreateAIFollowup))
		s.mux.HandleFunc("DELETE /api/ai/followups/{id}", s.requireAuth(s.handleDeleteAIFollowup))
		s.mux.HandleFunc("GET /api/webhooks", s.requireAuth(s.handleListWebhooks))
		s.mux.HandleFunc("POST /api/webhooks", s.requireAuth(s.handleCreateWebhook))
		s.mux.HandleFunc("DELETE /api/webhooks/{id}", s.requireAuth(s.handleDeleteWebhook))
		s.mux.HandleFunc("GET /api/api-tokens", s.requireAuth(s.handleListAPITokens))
		s.mux.HandleFunc("POST /api/api-tokens", s.requireAuth(s.handleCreateAPIToken))
		s.mux.HandleFunc("DELETE /api/api-tokens/{id}", s.requireAuth(s.handleDeleteAPIToken))
		s.mux.HandleFunc("GET /api/audit-logs", s.requireAuth(s.handleListAuditLogs))
		s.mux.HandleFunc("GET /api/v1/auth/sessions", s.requireAuth(s.handleListAuthSessions))
		s.mux.HandleFunc("GET /api/antiban/status", s.requireAuth(s.handleAntiBanStatus))
		s.mux.HandleFunc("GET /api/flows", s.requireAuth(s.handleListFlows))
		s.mux.HandleFunc("POST /api/flows", s.requireAuth(s.handleCreateFlow))
		s.mux.HandleFunc("PUT /api/flows/{id}", s.requireAuth(s.handleUpdateFlow))
		s.mux.HandleFunc("DELETE /api/flows/{id}", s.requireAuth(s.handleDeleteFlow))
		s.mux.HandleFunc("GET /api/knowledge", s.requireAuth(s.handleKnowledge))
		s.mux.HandleFunc("POST /api/knowledge", s.requireAuth(s.handleKnowledge))
		s.mux.HandleFunc("PUT /api/knowledge/{id}", s.requireAuth(s.handleUpdateKnowledge))
		s.mux.HandleFunc("DELETE /api/knowledge/{id}", s.requireAuth(s.handleDeleteKnowledge))
		s.mux.HandleFunc("GET /api/campaigns", s.requireAuth(s.handleListCampaigns))
		s.mux.HandleFunc("POST /api/campaigns", s.requireAuth(s.handleCreateCampaign))
		s.mux.HandleFunc("DELETE /api/campaigns/{id}", s.requireAuth(s.handleDeleteCampaign))
		s.mux.HandleFunc("POST /api/ai/ask", s.requireAuth(s.handleAIAsk))
		s.mux.HandleFunc("GET /api/utils/cep/{cep}", s.requireAuth(s.handleLookupCEP))
		s.mux.HandleFunc("GET /api/utils/cnpj/{cnpj}", s.requireAuth(s.handleLookupCNPJ))

		s.mux.HandleFunc("GET /api/events/sse", s.requireAuth(s.handleSSE))
		s.mux.HandleFunc("POST /api/webhook/evolution", s.handleEvolutionWebhook)
		s.mux.HandleFunc("/", s.handleServeSPA)
	}
}

var unixEpoch = time.Unix(0, 0).UTC()

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type readinessResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks,omitempty"`
}

func (s *Server) handleReadyz(w http.ResponseWriter, r *http.Request) {
	if len(s.deps) == 0 {
		writeJSON(w, http.StatusOK, readinessResponse{Status: "ready"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), s.readinessTimeout)
	defer cancel()

	statuses := make([]string, len(s.deps))
	errs := make([]error, len(s.deps))
	var wg sync.WaitGroup

	for i, dep := range s.deps {
		wg.Add(1)
		go func(i int, dep Dependency) {
			defer wg.Done()
			if dep.Ping == nil {
				errs[i] = errors.New("ping não configurado")
				statuses[i] = "error"
				return
			}
			if err := dep.Ping(ctx); err != nil {
				errs[i] = err
				statuses[i] = "error"
				return
			}
			statuses[i] = "ok"
		}(i, dep)
	}
	wg.Wait()

	checks := make(map[string]string, len(s.deps))
	ready := true
	for i, dep := range s.deps {
		checks[dep.Name] = statuses[i]
		if statuses[i] != "ok" {
			ready = false
			s.logger.Warn("readiness falhou", "dependencia", dep.Name, "erro", errs[i])
		}
	}

	resp := readinessResponse{Status: "ready", Checks: checks}
	status := http.StatusOK
	if !ready {
		resp.Status = "not_ready"
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, resp)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Error("falha ao codificar resposta JSON", "erro", err)
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (s *Server) requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		s.logger.Info("requisição HTTP",
			"metodo", r.Method,
			"rota", r.URL.Path,
			"status", rec.status,
			"duracao_ms", time.Since(start).Milliseconds(),
		)
	})
}
