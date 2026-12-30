# Changelog — DeskMax CRM

Todas as alterações notáveis deste projeto serão documentadas neste arquivo.

O formato é baseado no [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/),
e este projeto adere ao [Versionamento Semântico](https://semver.org/lang/pt-BR/).

---

## [v2.2.0] - 30/12/2026

### Adicionado
- **Pacote Completo IPTV + Core CRM (`backend/` + `frontend_vue/`):**
  - **Migration `0004_iptv_crm_modules.sql`:** tabelas `products`, `tasks`, `tags`, `ai_agents`, `ai_followups`, `webhooks`, `api_tokens` e `audit_logs`, todas com **Row-Level Security (RLS)** (`tenant_isolation` por `app.current_tenant_id`).
  - **Backend Go (`backend/internal/httpapi/crm_iptv.go`):**
    - `GET /api/radar`: lista conversas abertas/pendentes sem resposta há `N` horas.
    - `GET/POST /api/products`, `PUT/DELETE /api/products/{id}`: catálogo de planos IPTV e serviços.
    - `GET/POST /api/tasks`, `PUT/DELETE /api/tasks/{id}`: tarefas e lembretes de renovação.
    - `POST /api/contacts/import`: importação em lote (CSV/JSON) com deduplicação por telefone no tenant.
    - `POST /api/kanban/lanes`, `PUT/DELETE /api/kanban/lanes/{id}`, `PUT/DELETE /api/kanban/cards/{id}`: CRUD completo do funil Kanban.
    - `GET/POST /api/tags`, `PUT/DELETE /api/tags/{id}`: gestão completa de etiquetas comerciais.
    - `GET/POST /api/ai/agents`, `DELETE /api/ai/agents/{id}`, `GET/POST /api/ai/followups`, `DELETE /api/ai/followups/{id}`: Multi-Agentes e Follow-ups automáticos de IA.
    - `GET/POST /api/webhooks`, `DELETE /api/webhooks/{id}`, `GET/POST /api/api-tokens`, `DELETE /api/api-tokens/{id}`, `GET /api/audit-logs`, `GET /api/v1/auth/sessions` e `GET/POST/DELETE /api/campaigns`.
  - **Frontend Vue 3 (`frontend_vue/src/`):**
    - Menu lateral recolhível (`w-16` ↔ `w-60`) agrupado por objetivo em `DeskMaxWorkspace.vue` com persistência em `localStorage`.
    - Novas views: `RadarView.vue`, `ProductsView.vue`, `TasksView.vue`, `CampaignsView.vue` e `AuditView.vue`.
    - Upgrades: criação/exclusão de etapas e edição/exclusão de cards no `KanbanView.vue`; importação CSV no `ContactsView.vue`; abas Multi-Agentes e Follow-ups no `AiKnowledgeView.vue`; Tags CRUD, Webhooks de saída, API Tokens e Sessões Ativas no `SettingsView.vue`.

### 📊 Métricas de Código (`backend/` + `frontend_vue/`)
- **Total**: **13.266 linhas** de código em **65 arquivos-fonte** (`35` `.go` · `15` `.vue` · `8` `.ts` · `1` `.css` · `1` `.html` · `5` `.sql`).

## [v2.1.0] - 29/12/2026

### Adicionado
- **Frontend SPA Modular (`frontend_vue/src/`):**
  - Modularizado `DeskMaxWorkspace.vue` (de 3.728 para 81 linhas) em 8 views dedicadas sob `frontend_vue/src/views/` (`DashboardView.vue`, `ChatInboxView.vue`, `KanbanView.vue`, `ContactsView.vue`, `FlowsView.vue`, `ConnectionsView.vue`, `AiKnowledgeView.vue`, `SettingsView.vue`) e tipagem compartilhada em `frontend_vue/src/types/crm.ts`.
  - **Logo & PWA (`frontend_vue/public/`):** Criado logotipo vetorial `branding/deskmax-logo.svg`, ícones PNG (`icon-192.png`, `icon-512.png`, `apple-touch-icon.png`), `manifest.webmanifest` e meta tags PWA em `index.html`.
- **Novos Endpoints Backend Go (`backend/internal/httpapi/crm_resources.go`, `crm.go`, `crm/evolution.go`):**
  - `GET /api/dashboard`: agregação multi-tenant real no PostgreSQL (tickets por status/IA, contatos/opt-out, instâncias conectadas, pipeline Kanban e distribuição por fila).
  - CRUD completo de Contatos (`GET/POST /api/contacts`, `PUT/DELETE /api/contacts/{id}`), Filas (`POST /api/queues`, `PUT/DELETE /api/queues/{id}`), Respostas Rápidas (`POST /api/quick-replies`, `PUT/DELETE /api/quick-replies/{id}`) e Instâncias Evolution API (`GET/POST /api/instances`, `GET /api/instances/{id}/qrcode`, `DELETE /api/instances/{id}`).
  - `POST /api/ai/ask`: RAG multi-tenant em `knowledge_documents` integrado à API Gemini (`gemini-2.5-flash`) quando `GEMINI_API_KEY` está configurada, com fallback seguro para RAG local.
- **Migration `0003_quick_replies_and_rls.sql`:**
  - Tabela `quick_replies` com índice único `(tenant_id, shortcut)` e **Row-Level Security (RLS)** habilitada com política `tenant_isolation` (`app.current_tenant_id`) em todas as 13 tabelas multi-tenant.

### Segurança
- **Webhook Evolution (`EVOLUTION_WEBHOOK_SECRET`):** Validação em tempo constante (`subtle.ConstantTimeCompare`) via header `X-Webhook-Secret`, `Authorization: Bearer` ou query `?secret=` em `POST /api/webhook/evolution`.
- **Rate Limiting no Login via Redis:** Proteção contra brute-force em `POST /api/v1/auth/login` (`deskmax:ratelimit:login:ip:*` 15/min e `deskmax:ratelimit:login:email:*` 5 falhas/5min) retornando HTTP `429 Too Many Requests` com `Retry-After: 60`.
- **Remoção de Mocks e Chaves Placeholder:** Eliminados dados mockados e chaves placeholder (`AIzaSy...` / `sk-or-v1-...`) que residiam no antigo `DeskMaxWorkspace.vue`.

### Alterado
- `frontend_vue/package.json`: versão atualizada para `2.1.0`.
- `README.md` e `DOCUMENTACAO_COMPLETA.md`: atualizados com a arquitetura modular v2.1.0, novos endpoints, RLS, rate limit e PWA.

### 📊 Métricas de Código (`backend/` + `frontend_vue/`)
- **Total**: **9.870 linhas** de código em **58 arquivos-fonte** (`34` `.go` · `10` `.vue` · `8` `.ts` · `1` `.css` · `1` `.html` · `4` `.sql`).

## [v2.0.0] - 29/12/2026

### Adicionado
- **Backend Go (`backend/` — Go 1.27.1 + `pgx/v5.14.1` + `go-redis/v9.24.1`):**
  - `internal/crm/types.go`, `internal/crm/hub.go`, `internal/crm/evolution.go`: Tipos CRM multi-tenant, `EventHub` SSE em memória isolado por `tenant_id`, cliente HTTP Evolution API v2 e detector de opt-out (`SAIR`/`PARE`/`STOP`/`CANCELAR`/`DESCADASTRAR`).
  - `internal/httpapi/crm.go`: Todos os endpoints REST de negócio com isolamento estrito por `tenant_id` derivado da sessão autenticada (`principalFromContext`):
    - Tickets & Chat: `GET /api/tickets`, `GET /api/tickets/{id}/messages`, `POST /api/tickets/{id}/send`, `POST /api/tickets/{id}/close`, `POST /api/tickets/{id}/transfer`, `POST /api/tickets/{id}/toggle-ai`.
    - Kanban & Contatos: `GET /api/kanban/lanes`, `POST /api/kanban/cards`, `PUT /api/kanban/cards/{id}/move`, `GET /api/contacts/{id}/details`.
    - Filas, Usuários, Respostas Rápidas, Anti-Ban, Fluxos, Base de Conhecimento, IA e Utilitários: `GET /api/queues`, `GET /api/users`, `GET /api/quick-replies`, `GET /api/antiban/status`, `GET /api/flows`, `PUT /api/flows/{id}`, `GET/POST /api/knowledge`, `POST /api/ai/ask`, `GET /api/utils/cep/{cep}`, `GET /api/utils/cnpj/{cnpj}`.
  - `internal/httpapi/crm_realtime.go`: Streaming SSE `GET /api/events/sse` (com `http.Flusher` em `statusRecorder`), webhook `POST /api/webhook/evolution` (`CONNECTION_UPDATE`, `QRCODE_UPDATED`, `MESSAGES_UPSERT`) e `handleServeSPA` para servir `frontend_vue/dist` com `Cache-Control: no-store`.
- **Frontend SPA Estático (`frontend_vue/` — Vue 3.5 + Vite 8 + Tailwind CSS v4):**
  - Migrado do monólito Nuxt 4 SSR (`app/`) para SPA estático compilado via Bun (`App.vue` com login/sessão multi-tenant `/api/v1/auth/me` + `/api/v1/auth/login`, `DeskMaxWorkspace.vue`, `api/client.ts` com auto-refresh em `401`, `composables/`, `utils/`, `public/branding/`).
- **Docker Multi-Stage (`Dockerfile.go-vue`):**
  - Build unificado (`oven/bun:1-alpine` + `golang:1.27-alpine` + `alpine:3.21`), imagem `alaxricard/deskmax-crm:v2.0.0` / `:latest` (`sha256:3ba53ce3b6eaf02bdcad1b087e85c1e90f1130c9ecd2ccf7e4e166c83b5cb6f9`).

### Alterado
- `backend/go.mod`: Atualizadas dependências (`pgx/v5 v5.14.1`, `puddle/v2 v2.2.4`).
- `backend/internal/config/config.go`: Adicionadas variáveis opcionais `PUBLIC_DIR`, `EVOLUTION_API_URL`, `EVOLUTION_API_KEY`, `GEMINI_API_KEY`, `APTABASE_APP_KEY`, `APTABASE_HOST`.

### 📊 Métricas de Código (`backend/` + `frontend_vue/`)
- **Total**: **11.159 linhas** de código em **47 arquivos-fonte** (`32` `.go` · `2` `.vue` · `8` `.ts` · `1` `.css` · `1` `.html` · `3` `.sql`).

## [v1.0.4] - 24/12/2026

### Adicionado
- **Backend Go — autenticação, sessão e autorização multi-tenant (E1-03)**:
  - `internal/auth`: hashing de senhas com **Argon2id** (`m=19456 KiB`, `t=2`, `p=1`), salt único de 16 bytes e pepper secreto obrigatório (`AUTH_PEPPER`, ≥32 bytes) aplicado via HMAC-SHA256; verificação em tempo constante com parser PHC limitado e tolerante a hashes legados/dummy.
  - Tokens opacos de 32 bytes (`dma_` access, `dmr_` refresh) com apenas o HMAC-SHA256 persistido em `auth_sessions`.
  - Sessões multi-tenant com rotação de refresh em transação (`SELECT ... FOR UPDATE`), detecção de reuso revogando toda a família, logout idempotente e invalidação imediata por usuário/tenant inativos.
  - `internal/auth`: `Service` (`Login`, `Refresh`, `Logout`, `Authenticate`, `ListUsers`, `GetUser`, `CreateUser`) e `PostgresRepository` com filtros obrigatórios por tenant.
  - Rotas HTTP: `POST /api/v1/auth/login`, `POST /api/v1/auth/refresh`, `POST /api/v1/auth/logout`, `GET /api/v1/auth/me`, `GET /api/v1/users`, `GET /api/v1/users/{id}` e `POST /api/v1/users` (exige papel `admin`).
  - Cookies `deskmax_access` (`Path=/`) e `deskmax_refresh` (`Path=/api/v1/auth`) com `HttpOnly`, `Secure` e `SameSite=Lax`; suporte a `Authorization: Bearer` com precedência sobre cookie.
  - Migration `0002_auth_sessions.sql`: tabela `auth_sessions`, índices únicos dos hashes de tokens e índice único `users_email_lower_unique_idx` em `lower(email)`.
  - Novas variáveis de ambiente do backend: `AUTH_PEPPER` (obrigatória), `AUTH_ACCESS_TTL` (`15m`), `AUTH_REFRESH_TTL` (`720h`, deve ser maior que access) e `AUTH_COOKIE_SECURE` (`true`).
- Testes unitários (`auth`, `httpapi/auth`, `config`) e de integração real contra PostgreSQL central: login/refresh/logout, expiração, rotação/reuso de refresh, isolamento multi-tenant, IDOR (`404`), RBAC (`403`), spoof de `tenant_id`/`X-Tenant-ID` ignorado e usuário/tenant inativos.

### Alterado
- `cmd/api` cria `auth.PostgresRepository`/`auth.Service` e injeta no servidor HTTP via `httpapi.WithAuth`/`WithCookieSecure`.
- Dependência Go adicionada: `golang.org/x/crypto` v0.62.0 (Argon2id).
- `backend/README.md`, `docs/ENV_VARS.md`, `DOCUMENTACAO_COMPLETA.md` e `README.md` documentam auth/sessão/RBAC, migrations, endpoints, variáveis e testes.
- Versão do projeto atualizada para `1.0.4` (`package.json`, telemetria e README).

### Segurança
- Tenant sempre derivado da sessão; `tenant_id`/`X-Tenant-ID` de query/body/header são ignorados.
- Respostas de autenticação com `Cache-Control: no-store`; erros genéricos sem detalhes internos; `PasswordHash` nunca serializado; logs apenas com IDs/tenant/papel.
- `POST /api/v1/users` ignora `tenant_id` do payload e exige papel `admin`; consultas cross-tenant retornam `404` sem revelar existência.
- Credenciais de teste (`TEST_DATABASE_URL`/`TEST_REDIS_URL`) mantidas apenas em arquivo local fora do Git (`~/.config/deskmax/test.env`, chmod 600), com role `deskmax_test` no banco `deskmax_crm_test`.

### Corrigido
- `httpapi` passou a exigir `AUTH_PEPPER` e responde `WWW-Authenticate: Bearer` em `401` de rotas autenticadas.

### 📊 Métricas de Código
- **Total**: **12.584 linhas** de código em **83 arquivos-fonte** (`53` `.ts` · `1` `.vue` · `27` `.go` · `1` `.js` · `1` `.css`).

---

## [v1.0.3] - 24/12/2026

### Adicionado
- **Backend Go — fundação de dados (E3-02)**:
  - `internal/database`: `NewPostgresPool` com `pgxpool` (limites configuráveis, timeouts, ping obrigatório) e `NewRedisClient` com `go-redis` (timeouts, pool, retries, ping obrigatório).
  - `internal/migrations`: runner de migrations com SQL embutido via `go:embed` (espelho das migrations Drizzle), tabela `schema_migrations`, checksum SHA-256, advisory lock PostgreSQL, transação por migration e execução idempotente.
  - `cmd/migrate`: binário para aplicar migrations e encerrar.
  - `/readyz` real: verifica PostgreSQL e Redis em paralelo (timeout 2s) e retorna `503 not_ready` quando algum falha, sem expor detalhes internos.
  - `internal/logging`: logger JSON compartilhado entre `api` e `migrate`.
- Novas variáveis de ambiente do backend: `DB_MAX_CONNS`, `DB_MIN_CONNS`, `MIGRATE_ON_START` (validadas).
- Testes Go unitários (config, database, httpapi, migrations) e de integração contra PostgreSQL/Redis reais no `srv01br` (`deskmax_crm_test`, Redis DB 15).
- Banco de teste dedicado `deskmax_crm_test` com role `deskmax_test` no PostgreSQL central do `srv01br`.

### Alterado
- `cmd/api` conecta PostgreSQL e Redis no boot (falha segura se indisponíveis), opcionalmente aplica migrations (`MIGRATE_ON_START=true`) e fecha recursos no shutdown gracioso.
- `backend/README.md` e `docs/ENV_VARS.md` documentam migrations, readiness, variáveis Go, credencial ACL dedicada do Redis (`deskmax_app`, namespace `deskmax:*`) e a distinção entre endpoints públicos (TLS no Redis) e comunicação interna via DNS de serviço na `dokploy-network` do `srv01br`.
- `packageManager` atualizado para `bun@1.5.0` (ambiente atualizado para Bun 1.5.0).
- Dependências Go adicionadas: `github.com/jackc/pgx/v5` v5.13.0 e `github.com/redis/go-redis/v9` v9.24.1.

### Segurança
- Erros de parsing de `DATABASE_URL`/`REDIS_URL` não ecoam URL/credenciais; `/readyz` apenas registra detalhes no log do servidor.
- Credenciais da infraestrutura de teste mantidas somente em arquivo local fora do repositório.
- Redis central: criado usuário ACL dedicado `deskmax_app` restrito a `~deskmax:*` / `&deskmax:*` com `+@all -@dangerous -acl` (bloqueia `FLUSHALL`, `CONFIG`, `KEYS`, `ACL`, etc.), sem reutilizar a credencial `default` do CDN Proxy. ACL persistido em `/data/users.acl`; `PING` sem autenticação retorna `NOAUTH`. Validado via `rediss://` público (TLS) e interno via `redis://redis-central-faqd0p:6379`.

### 📊 Métricas de Código
- **Total**: **9.702 linhas** de código em **70 arquivos-fonte** (`53` `.ts` · `1` `.vue` · `14` `.go` · `1` `.js` · `1` `.css`).

---

## [v1.0.2] - 24/12/2026

### Segurança
- Removidos todos os fallbacks de segredos/credenciais hardcoded de `nuxt.config.ts`, `drizzle.config.ts`, `server/db/index.ts`, `server/utils/redis.ts`, `server/utils/evolution.ts`, `server/utils/telemetry.ts` e `app/utils/telemetry.ts`; variáveis obrigatórias agora falham com mensagem clara.
- `docs/reverse-engineering/auth_data.json` e `infra/evolution/.env.example` removidos do índice Git; `.gitignore` reforçado para arquivos sensíveis (`.env*`, `auth_data.json`, chaves/keystores).
- UI de configuração de banco em `app/app.vue` deixou de exibir credencial real, usando placeholder genérico.
- Telemetria Aptabase passa a ficar desabilitada quando a chave não está configurada; chave pública do cliente via `NUXT_PUBLIC_APTABASE_APP_KEY`.
- Removido `preinstall` baseado em Node; documentadas variáveis em `docs/ENV_VARS.md`.

### Adicionado
- **Backend Go (E3-01)** em `backend/`: `cmd/api`, `internal/config` (validação de `APP_ENV`, `HTTP_ADDR`, `LOG_LEVEL`, `DATABASE_URL`, `REDIS_URL`, `SHUTDOWN_TIMEOUT`), `internal/httpapi` (`GET /healthz`, `GET /readyz`, headers de segurança, log estruturado `slog`, timeouts e shutdown gracioso). Binário estático com `CGO_ENABLED=0`.
- Testes Go (`go test -race ./...`) para configuração e healthchecks.
- `DOCUMENTACAO_COMPLETA.md` com arquitetura, módulos, contratos, banco, segurança, fluxos e dívidas técnicas.
- `docs/PLANO_MIGRACAO_GO_DESKMAX.md` com plano de migração para Go, DeskTypeBot/Typebot, dependências, issues e cronograma.
- Scripts `bun run audit` e `bun run check` para verificação local manual (sem CI hospedada).

### Alterado
- Dependências atualizadas para Latest: Nuxt 4.6.4 → 4.7.1, Vue 3.5.45 → 3.5.48, Vue Router 5.5.0 → 5.7.6, Pinia 4.1.0 → 4.1.1, `@pinia/nuxt` 1.0.3 → 1.0.4, `@vueuse/core` 15.0.0 → 15.1.0, `@lucide/vue` 1.72.0 → 1.96.0, `ioredis` 6.0.0 → 6.2.0, `postgres` 4.1.1 → 4.3.0, `ua-parser-js` 2.0.10 → 2.0.11.
- Removido override `rolldown@1.2.16` incompatível com Vite 8.4.5 (Rolldown resolvido para 1.5.1).
- `README.md` atualizado para Bun, variáveis de ambiente e backend Go.

### Corrigido
- `bun audit fix` atualizado `node-forge` 1.4.3 → 1.4.4 e `terser` 5.51.2 → 5.51.3.
- Build de produção do Nuxt restaurado e validado após atualização de dependências.
- `gofmt` aplicado nos arquivos Go.

### Removido
- Workflow `.github/workflows/ci.yml` e pasta `.github/` (projeto não utiliza CI hospedada; verificações são manuais via scripts Bun).

### 📊 Métricas de Código
- **Total**: **8.594 linhas** de código em **61 arquivos-fonte** (`53` `.ts` · `1` `.vue` · `5` `.go` · `1` `.js` · `1` `.css`).

---

## [v1.0.1] - 06/12/2026

### Adicionado
- **Telemetria Web com `Referrer` e `Página` (`app/plugins/aptabase.client.ts`):** Registro automático do evento `Acesso ao DeskMax CRM` com `Página` (`window.location.pathname`) e `Referrer` (`document.referrer || ''`) para alimentar o card **Fontes de tráfego** no Aptabase.

### 📊 Métricas de Código
- **Total**: **8.064 linhas** de código em **56 arquivos-fonte** (`53` `.ts` · `1` `.vue` · `1` `.js` · `1` `.css`).
