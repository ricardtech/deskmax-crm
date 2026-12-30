# Documentação Técnica Completa — DeskMax CRM

**Versão do documento:** 2.0.0  
**Última atualização:** 29/12/2026  
**Imagem Docker Oficial:** `alaxricard/deskmax-crm:v2.0.0` (`alaxricard/deskmax-crm:latest` via `Dockerfile.go-vue`)  
**Repositório:** `/home/alaxricard/Documentos/Projetos/DeskMax-CRM`  
**Stack Oficial (`v2.0.0`):** Backend nativo **Go 1.27.1** (`net/http`, `pgx/v5.14`, `go-redis/v9.24`, Argon2id multi-tenant) + Frontend SPA estático **Vue 3 + Vite 8 + Tailwind CSS v4** (compilado com **Bun**).

> Este documento é o coração técnico oficial do projeto. Ele descreve tudo o que existe no repositório — arquitetura, módulos, contratos, banco, fluxos de negócio, segurança, toolchain e métricas. Deve ser atualizado a cada alteração relevante junto com o `CHANGELOG.md`.

---

## 0. Arquitetura Unificada `v2.0.0` (`backend/` + `frontend_vue/` + `Dockerfile.go-vue`)

- **Backend Go (`backend/`):**
  - `internal/crm/types.go`, `internal/crm/hub.go`, `internal/crm/evolution.go`: Modelos CRM, `EventHub` SSE isolado por `tenant_id`, cliente Evolution API v2 e detector de opt-out LGPD.
  - `internal/httpapi/crm.go`: Todos os 21 endpoints de negócio (`/api/tickets/*`, `/api/kanban/*`, `/api/contacts/{id}/details`, `/api/queues`, `/api/users`, `/api/quick-replies`, `/api/antiban/status`, `/api/flows*`, `/api/knowledge`, `/api/ai/ask`, `/api/utils/cep/{cep}`, `/api/utils/cnpj/{cnpj}`) protegidos por `requireAuth` com isolamento estrito por `principalFromContext`.
  - `internal/httpapi/crm_realtime.go`: Streaming SSE `GET /api/events/sse`, webhook `POST /api/webhook/evolution` e `handleServeSPA` servindo `PUBLIC_DIR` (`./public`) com `Cache-Control: no-store` no `index.html`.
- **Frontend SPA (`frontend_vue/`):**
  - `src/App.vue` (checagem `/api/v1/auth/me` + tela de login multi-tenant `/api/v1/auth/login`), `src/DeskMaxWorkspace.vue`, `src/api/client.ts` (wrapper fetch com auto-refresh `/api/v1/auth/refresh` em `401`), `src/composables/` (`useChat.ts`, `useKanban.ts`, `useFlowbuilder.ts`), `src/utils/` (`deviceDetector.ts`, `telemetry.ts`) e `public/branding/`.
- **Métricas de Código (`backend/` + `frontend_vue/`):** **11.159 linhas** de código em **47 arquivos-fonte** (`32` `.go` · `2` `.vue` · `8` `.ts` · `1` `.css` · `1` `.html` · `3` `.sql`).
- *Legado (`app/`, `server/`, `Dockerfile`)* preservado para rollback seguro.

---

## 1. Visão geral

O DeskMax CRM é uma plataforma de CRM omnichannel com foco em atendimento via WhatsApp (Evolution API v2.3.7), gestão de tickets, Kanban comercial, fluxos de automação, base de conhecimento com RAG, respostas rápidas, guardrails anti-ban/LGPD e IA (`Brain.IA`).

O repositório contém hoje **duas bases de backend**:

1. **Legado em Nuxt/Nitro (TypeScript)** — em `server/`, ainda totalmente funcional e responsável pelas rotas `/api/*`, schema Drizzle, helpers de IA, antiban, telemetria e Evolution.
2. **Novo backend Go (em construção)** — em `backend/`, com configuração validada, healthchecks, persistência PostgreSQL/Redis + migrations versionadas (**E3-01/E3-02**) e autenticação/sessão/RBAC multi-tenant com Argon2id e tokens opacos (**E1-03**). Assumirá os domínios gradualmente (Strangler Fig); RLS e isolamento no banco entram na **E1-04**.

O frontend em `app/` é um SPA/SSR Nuxt 4 com um monólito `app/app.vue` (~3.711 linhas) que ainda usa dados simulados em grande parte das telas, enquanto os composables (`useChat`, `useKanban`, `useFlowbuilder`) já conversam com as APIs reais.

---

## 2. Arquitetura atual e alvo

```text
┌──────────────────────────────────────────────────────────────┐
│                 Nuxt 4 / Vue 3 (app/)                        │
│  app.vue (monólito) + composables (chat/kanban/flows)        │
│  plugins/aptabase.client.ts  utils/telemetry.ts              │
└─────────────────────────────┬────────────────────────────────┘
                              │ HTTP / SSE
                              ▼
┌──────────────────────────────────────────────────────────────┐
│  BACKEND LEGADO — Nitro (server/)        BACKEND NOVO — Go   │
│  server/api/**                           backend/cmd/api     │
│  server/db (Drizzle)                     internal/config     │
│  server/utils (ai, antiban, etc.)        internal/httpapi    │
└───────────────┬──────────────────────────────┬───────────────┘
                ▼                              ▼
      PostgreSQL central (srv01br)     Redis central (srv01br)
                │
                ├──► Evolution API v2.3.7 ──► WhatsApp
                ├──► OpenRouter / Gemini (IA)
                ├──► ViaCEP / BrasilAPI
                └──► Aptabase (telemetria)
```

### Direção alvo (plano aprovado)

```text
Nuxt/Vue → Go core (auth, tenant, API, SSE, filas, webhooks, IA/RAG, Typebot)
         → PostgreSQL central + Redis + Typebot self-hosted → Evolution API
```

- Migração **Strangler Fig**: rotas migram por domínio, com contrato OpenAPI, testes e rollback.
- `FusiON` será renomeado para **DeskTypeBot** (editor visual simplificado em Vue/Nuxt, sem mocks).
- Typebot será a engine conversacional (sem fork), integrado via API e webhooks.
- Detalhes completos de cronograma/issues: `docs/PLANO_MIGRACAO_GO_DESKMAX.md`.

---

## 3. Estrutura de diretórios

```text
DeskMax-CRM/
├── app/                          # Frontend Nuxt
│   ├── app.vue                   # Monólito principal (8 abas)
│   ├── assets/css/main.css
│   ├── composables/              # useChat, useKanban, useFlowbuilder
│   ├── plugins/aptabase.client.ts
│   └── utils/                    # deviceDetector, telemetry
├── backend/                      # Novo backend Go (E3-01/E3-02/E1-03)
│   ├── cmd/api/main.go           # servidor HTTP + auth + shutdown gracioso
│   ├── cmd/migrate/main.go       # runner de migrations
│   ├── internal/auth/            # Argon2id+pepper, tokens opacos, sessões, RBAC
│   ├── internal/config/          # validação de env (inclui AUTH_*)
│   ├── internal/database/        # pgxpool (PostgreSQL) + go-redis
│   ├── internal/httpapi/         # /healthz, /readyz, auth HTTP, RBAC e middlewares
│   ├── internal/logging/         # logger JSON (slog)
│   ├── internal/migrations/      # runner + SQL embutido (0000, 0001, 0002_auth_sessions)
│   ├── go.mod / go.sum
│   └── README.md
├── server/                       # Backend legado Nitro
│   ├── api/                      # Rotas /api/*
│   ├── db/
│   │   ├── index.ts              # Conexão Drizzle/Postgres (lazy)
│   │   ├── schema/               # 10 arquivos de schema
│   │   └── migrations/           # 0000, 0001 + meta
│   └── utils/                    # ai, antiban, deviceDetector, eventHub,
│                                 # evolution, guardrails, rag, redis, telemetry
├── tests/invariants/             # Testes Bun (tenant/guardrails)
├── docs/
│   ├── ENV_VARS.md               # Variáveis de ambiente
│   ├── PLANO_MIGRACAO_GO_DESKMAX.md
│   └── reverse-engineering/      # Dumps de APIs legadas (não sensível fora auth_data)
├── dashboard/                    # Painel HTML/JS de acompanhamento
├── infra/evolution/              # Compose da Evolution API
├── public/                       # Branding, favicon, robots
├── .agents/skills/               # Skills operacionais (guardrails, IPTV, Evolution)
├── Dockerfile                    # Multi-stage Bun/Nuxt
├── nuxt.config.ts
├── drizzle.config.ts
├── package.json / bun.lock
├── tsconfig.json
├── README.md
├── CHANGELOG.md
└── DOCUMENTACAO_COMPLETA.md      # Este arquivo
```

---

## 4. Toolchain, dependências e comandos

### 4.1 Runtime e versões

- **Bun 1.5.0** (ambiente atual; `packageManager: bun@1.5.0`).
- **Go 1.27.1** (backend), com `github.com/jackc/pgx/v5` v5.13.0, `github.com/redis/go-redis/v9` v9.24.1 e `golang.org/x/crypto` v0.62.0 (Argon2id).
- **Nuxt 4.7.1** (Nitro 2.14.0, Vite 8.4.5, Rolldown 1.5.1).
- **Vue 3.5.48**, Vue Router 5.7.6, Pinia 4.1.1, `@pinia/nuxt` 1.0.4.
- Tailwind CSS 4.3.5 + `@tailwindcss/vite` 4.3.5.
- Drizzle ORM 0.45.4 / drizzle-kit 0.31.11, `postgres` 4.3.0, `ioredis` 6.2.0.
- `@lucide/vue` 1.96.0, `@vueuse/core` 15.1.0, `@vue-flow/core` 1.48.2, `ua-parser-js` 2.0.11, `@aptabase/web` 0.5.0.

### 4.2 Scripts do `package.json`

| Script | Comando | Finalidade |
|---|---|---|
| `dev` | `bun --bun nuxt dev` | Servidor de desenvolvimento |
| `build` | `bun --bun nuxt build` | Build de produção Nitro |
| `preview` | `bun --bun nuxt preview` | Pré-visualização |
| `postinstall` | `bun x nuxt prepare` | Geração de tipos |
| `test` | `bun test` | Testes Bun |
| `test:invariants` | `bun test tests/invariants/tenant-isolation.test.ts` | Invariantes de tenant/guardrails |
| `audit` | `bun audit --audit-level=critical` | Auditoria de dependências (bloqueia crítico) |
| `check` | `bun test && bun run build && bun run audit` | Verificação local completa |
| `db:generate` / `db:migrate` / `db:push` / `db:studio` | `bun x drizzle-kit ...` | Drizzle (proibido `db:push` em ambiente compartilhado) |

> Não há CI hospedada (GitHub Actions removido por decisão do projeto). Toda verificação é **manual e local**.

### 4.3 Comandos Go

```bash
cd backend
gofmt -l .
go vet ./...
go test -race ./...
CGO_ENABLED=0 go build -trimpath -o bin/deskmax-api ./cmd/api
CGO_ENABLED=0 go build -trimpath -o bin/deskmax-migrate ./cmd/migrate

# integração real (banco/Redis de teste no srv01br; carregar env seguro)
# -p 1 evita concorrência com o teste de migrations que recria o schema public
set -a; . /caminho/seguro/test.env; set +a
go test -race -p 1 ./internal/auth ./internal/httpapi ./internal/database ./internal/migrations -v
```

### 4.4 Dependências e auditoria

- Lockfile único: `bun.lock` (versionado).
- `bun outdated` atual: nenhum pacote pendente.
- `bun audit`: **0 vulnerabilidades críticas**; restam **26 transitivas (22 high, 4 moderate)** no toolchain de build (`node-tar` via `@vercel/nft` → `@mapbox/node-pre-gyp@2.0.3`, `minimatch`, `esbuild@0.18`), sem correção segura disponível sem override forçado. Acompanhadas na issue **E2-03**.
- `bun audit fix` já aplicou `node-forge` 1.4.3 → 1.4.4 e `terser` 5.51.2 → 5.51.3.
- Removido override antigo `rolldown@1.2.16` que quebrava o build com Vite 8.4.5.

---

## 5. Backend Go (`backend/`)

### 5.1 Módulo e layout

```
backend/
├── go.mod                              # module github.com/ricardtech/deskmax-crm/backend (go 1.27.1)
├── go.sum
├── cmd/
│   ├── api/main.go                     # entrypoint HTTP
│   └── migrate/main.go                 # aplica migrations e encerra
├── internal/
│   ├── auth/types.go                   # User, Tenant, Principal, Session, TokenPair
│   ├── auth/errors.go                  # erros sentinela + ValidationError
│   ├── auth/password.go                # Argon2id + pepper HMAC-SHA256 + HashToken
│   ├── auth/token.go                   # tokens opacos (dma_/dmr_)
│   ├── auth/repository.go              # PostgresRepository (pgxpool)
│   ├── auth/service.go                 # Login, Refresh, Logout, Authenticate, users
│   ├── auth/*_test.go                  # unitários + integração real PostgreSQL
│   ├── config/config.go (+ test)       # configuração + validação
│   ├── database/postgres.go            # pgxpool
│   ├── database/redis.go               # go-redis
│   ├── database/database_test.go       # unitários (sanitização de URL)
│   ├── database/integration_test.go    # integração PostgreSQL+Redis
│   ├── httpapi/server.go (+ test)      # HTTP, /healthz, /readyz, middlewares
│   ├── httpapi/auth.go                 # handlers/middlewares de auth, sessão e RBAC
│   ├── httpapi/auth_test.go            # testes unitários dos endpoints/middlewares
│   ├── httpapi/auth_integration_test.go# E2E HTTP + PostgreSQL real (401/403/IDOR)
│   ├── logging/logging.go              # slog JSON por nível
│   ├── migrations/migrations.go (+ tests)
│   ├── migrations/integration_test.go
│   └── migrations/migrations/*.sql     # 0000_common_masque.sql, 0001_demonic_prowler.sql, 0002_auth_sessions.sql
└── README.md
```

Dependências Go: `pgx/v5` (pool PostgreSQL), `go-redis/v9` (Redis) e `golang.org/x/crypto` v0.62.0 (Argon2id); o restante usa biblioteca padrão. Binários compilam com `CGO_ENABLED=0`.

### 5.2 `internal/config`

**Tipos**
- `Environment string` — constantes `EnvDevelopment`, `EnvStaging`, `EnvProduction`.
- `Config` — `Env`, `HTTPAddr`, `LogLevel`, `DatabaseURL`, `RedisURL`, `ShutdownTimeout`, `DBMaxConns`, `DBMinConns`, `AutoMigrate`, `AuthPepper`, `AuthAccessTTL`, `AuthRefreshTTL`, `AuthCookieSecure`.

**Funções**
- `Load() (Config, error)` — lê de `os.Getenv` e delega para `LoadFrom`.
- `LoadFrom(getenv func(string) string) (Config, error)` — monta config com defaults seguros, parseia `SHUTDOWN_TIMEOUT`, `DB_MAX_CONNS`, `DB_MIN_CONNS`, `MIGRATE_ON_START`, `AUTH_ACCESS_TTL`, `AUTH_REFRESH_TTL`, `AUTH_COOKIE_SECURE` e valida.
- `(Config) Validate() error` — valida ambiente, log level, `HTTP_ADDR`, `DATABASE_URL` (`postgres`/`postgresql`), `REDIS_URL` (`redis`/`rediss`), `SHUTDOWN_TIMEOUT > 0`, `DB_MAX_CONNS` (1–50), `DB_MIN_CONNS` (≥0 e ≤ máximo), `AUTH_PEPPER` obrigatória com ≥32 bytes, `AUTH_ACCESS_TTL > 0`, `AUTH_REFRESH_TTL > 0` e maior que o access TTL. Agrega erros com `errors.Join`.
- `validateURLScheme(name, raw, allowed...)` — exige esquema permitido e host presente; erro de parse é genérico (não ecoa a URL/segredo).
- `defaultString(value, fallback)` — helper de default.

**Variáveis de ambiente**

| Variável | Obrigatória | Default | Regra |
|---|---|---|---|
| `APP_ENV` | não | `development` | `development`/`staging`/`production` |
| `HTTP_ADDR` | não | `:8080` | não vazio |
| `LOG_LEVEL` | não | `info` | `debug`/`info`/`warn`/`error` |
| `DATABASE_URL` | **sim** | — | `postgres://` ou `postgresql://` com host |
| `REDIS_URL` | **sim** | — | `redis://` ou `rediss://` com host |
| `SHUTDOWN_TIMEOUT` | não | `10s` | duração Go > 0 |
| `DB_MAX_CONNS` | não | `10` | inteiro 1–50 |
| `DB_MIN_CONNS` | não | `1` | inteiro ≥0 e ≤ `DB_MAX_CONNS` |
| `MIGRATE_ON_START` | não | `false` | booleano (`strconv.ParseBool`) |
| `AUTH_PEPPER` | **sim** | — | segredo com ≥32 bytes (pepper HMAC de senhas e tokens); nunca logado/versionado |
| `AUTH_ACCESS_TTL` | não | `15m` | duração Go > 0 |
| `AUTH_REFRESH_TTL` | não | `720h` | duração Go > `AUTH_ACCESS_TTL` |
| `AUTH_COOKIE_SECURE` | não | `true` | booleano; `false` só em dev HTTP local |

Nenhum segredo tem valor padrão. Ausência/invalidez interrompe o boot com erro descritivo.

### 5.3 `internal/database`

**`postgres.go`**
- `PostgresOptions{MaxConns, MinConns, ConnectTimeout, PingTimeout}` com defaults (`10`, `0`, `5s`, `5s`).
- `NewPostgresPool(ctx, databaseURL, opts) (*pgxpool.Pool, error)` — valida URL vazia, faz `pgxpool.ParseConfig` (erro de parse genérico, sem ecoar credenciais), aplica `MaxConnLifetime=30m`, `MaxConnIdleTime=5m`, `HealthCheckPeriod=30s`, `ConnectTimeout=5s` se ausente, cria pool e executa `Ping` com timeout (5s). Fecha o pool em falha de ping.

**`redis.go`**
- `RedisOptions{DialTimeout, ReadTimeout, WriteTimeout, PingTimeout, PoolSize, MaxRetries}` com defaults (`3s`, `2s`, `2s`, `5s`, `10`, `2`).
- `NewRedisClient(ctx, redisURL, opts) (*redis.Client, error)` — valida URL vazia, `redis.ParseURL` (erro genérico sem ecoar credenciais), aplica timeouts/pool/retries, cria cliente e executa `Ping` com timeout (5s). Fecha o cliente em falha.

### 5.4 `internal/migrations`

**Embarcadas** — `migrations/0000_common_masque.sql`, `0001_demonic_prowler.sql` (espelho do legado Drizzle) e `0002_auth_sessions.sql` (auth Go) via `//go:embed`.

**Tipos**
- `Migration{Version, Name, SQL, Checksum, Statements}`.
- `Result{Version, Name, Checksum, Applied}`.

**Funções**
- `List() ([]Migration, error)` — valida nome (`^(\d{4})_([a-z0-9_]+)\.sql$`), rejeita versão duplicada, calcula SHA-256 do SQL, divide statements por `--> statement-breakpoint` e ordena por versão.
- `Apply(ctx, pool, logger) ([]Result, error)`:
  1. adquire conexão dedicada do pool;
  2. `SELECT pg_advisory_lock($1)` (chave exclusiva DeskMax) antes de qualquer DDL — serializa execuções concorrentes;
  3. `CREATE TABLE IF NOT EXISTS schema_migrations (version PK, name, checksum char(64), applied_at timestamptz)`;
  4. carrega migrations registradas e compara checksum: divergência retorna erro `checksum divergente`;
  5. cada migration pendente executa statements em transação própria e registra versão/nome/checksum;
  6. libera o advisory lock (`pg_advisory_unlock`) com timeout próprio.
- `splitStatements`, `applyOne`, `loadApplied` — helpers internos.

### 5.5 `internal/httpapi`

**Tipos**
- `Dependency{Name, Ping func(context.Context) error}`.
- `AuthService` — interface HTTP do serviço de auth (`Login`, `Refresh`, `Logout`, `Authenticate`, `ListUsers`, `GetUser`, `CreateUser`), permitindo fakes nos testes unitários.
- `Option func(*Server)` com `WithDependency(name, ping)`, `WithReadinessTimeout(d)`, `WithAuth(svc AuthService)` e `WithCookieSecure(bool)`.
- `Server{mux, logger, deps, readinessTimeout, authSvc, cookieSecure}` (timeout default 2s; `cookieSecure` default `true`).

**Funções/métodos**
- `NewServer(logger *slog.Logger, opts ...Option) *Server` — registra rotas e aplica opções.
- `(Server) Handler() http.Handler` — aplica `securityHeaders` e `requestLog`.
- `routes()` — sempre `GET /healthz` e `GET /readyz` (outros métodos → 405); se `authSvc != nil`: `POST /api/v1/auth/login`, `POST /api/v1/auth/refresh`, `POST /api/v1/auth/logout`, `GET /api/v1/auth/me` (autenticado), `GET /api/v1/users` (autenticado), `POST /api/v1/users` (autenticado + `admin`), `GET /api/v1/users/{id}` (autenticado).
- `handleHealthz` → `200 {"status":"ok"}`.
- `handleReadyz` — executa todos os `Ping` em paralelo com contexto limitado; retorna `200 {"status":"ready","checks":{"postgres":"ok","redis":"ok"}}` ou `503 {"status":"not_ready","checks":{...}}`. Detalhes de erro vão apenas para o log (`Warn`), sem expor segredos/stack na resposta.
- `writeJSON`, `securityHeaders` (`nosniff`, `DENY`, `no-referrer`), `requestLog`, `statusRecorder`.

**`auth.go` — rotas de autenticação, sessão e usuários**
- `handleLogin` — corpo JSON estrito (`email`, `password`; máx. 4 KiB, campos desconhecidos rejeitados, objeto único); chama `Login`; em sucesso define cookies e responde `200` com `token_type`, `access_token`, `refresh_token`, expirações, `expires_in`, `refresh_expires_in`, `user` e `tenant`, com `Cache-Control: no-store`. Falha sempre genérica `401 invalid_credentials`.
- `handleRefresh` — aceita `refresh_token` no body JSON ou cookie `deskmax_refresh` (body tem precedência); em sucesso rotaciona e regrava os cookies; em erro limpa cookies e retorna `401 invalid_refresh_token`; reuso de refresh rotacionado é logado como `Warn` (a revogação da família ocorre no serviço).
- `handleLogout` — coleta access token do header/cookie e refresh do cookie/body; revoga a família; falha de repositório é logada (`Warn`) e o logout segue idempotente; limpa cookies e retorna `204`.
- `handleMe` — devolve `{user, tenant}` do `Principal` injetado na sessão, com `no-store`.
- `handleListUsers` — lista usuários usando exclusivamente `p.Tenant.ID` (query/header ignorados).
- `handleGetUser` — busca `{id}` dentro de `p.Tenant.ID`; outro tenant retorna `404` sem revelar existência (IDOR/BOLA).
- `handleCreateUser` — exige `admin` via `requireRole`; valida `name`, `email`, `password`, `role`; `tenant_id` enviado no body é aceito no JSON e explicitamente ignorado — o usuário é criado no tenant da sessão; retorna `201` sem senha/hash.
- `requireAuth` — extrai token via `Authorization: Bearer` (precedência) ou cookie `deskmax_access`; `Authorization` presente e malformado não faz fallback para cookie; chama `Authenticate`; falha retorna `401` com `WWW-Authenticate: Bearer`; sucesso injeta `Principal` no contexto.
- `requireRole` — compara `p.User.Role` com o papel exigido; divergência retorna `403`.
- `setAuthCookies`/`clearAuthCookies` — cookies `deskmax_access` (`Path=/`) e `deskmax_refresh` (`Path=/api/v1/auth`), ambos `HttpOnly`, `Secure` conforme `WithCookieSecure`, `SameSite=Lax`, `Expires`/`MaxAge`; limpeza usa valor vazio, `Expires` epoch e `MaxAge=-1`.
- `writeAuthError` — mapeia erros: `ValidationError` → `400 invalid_request`; `ErrInvalidCredentials` → `401 invalid_credentials`; `ErrRefreshReuse`/`ErrInvalidRefresh` → `401 invalid_refresh_token`; `ErrUnauthorized` → `401 unauthorized`; `ErrForbidden` → `403 forbidden`; `ErrNotFound` → `404 not_found`; `ErrEmailInUse` → `409 email_in_use`; demais → `500 internal_error` (detalhes apenas no log). Formato: `{"error":{"code":"...","message":"..."}}`.
- `decodeJSONBody` — `http.MaxBytesReader`, `DisallowUnknownFields`, garante um único valor JSON e aceita corpo vazio apenas quando permitido (refresh/logout).

### 5.6 `internal/auth`

**Tipos (`types.go`)**
- Papéis: `RoleAdmin = "admin"`, `RoleSupervisor = "supervisor"`, `RoleAgent = "agent"`.
- `User{ID, TenantID, Name, Email, PasswordHash json:"-", Role, Active, Online, CreatedAt}` — o hash nunca é serializado em JSON.
- `Tenant{ID, Name, Plan, Active}`; `Principal{SessionID, FamilyID, User, Tenant}`.
- `Session{ID, TenantID, UserID, FamilyID, RefreshTokenHash, AccessTokenHash, AccessExpiresAt, RefreshExpiresAt, RevokedAt, ReplacedByID, UserAgent, IPAddress, CreatedAt}`; `SessionContext{Session, User, Tenant}`.
- `TokenPair{TokenType, AccessToken, RefreshToken, AccessExpiresAt, RefreshExpiresAt, ExpiresIn, RefreshExpiresIn}`.
- `Options{Pepper, AccessTTL, RefreshTTL, Logger}`.

**Erros (`errors.go`)**
- Sentinela: `ErrInvalidCredentials`, `ErrUnauthorized`, `ErrInvalidRefresh`, `ErrRefreshReuse`, `ErrForbidden`, `ErrNotFound`, `ErrEmailInUse`.
- `ValidationError{Message}` para entradas inválidas com mensagem segura; helpers `validationErrorf`, `isValidationError`, `normalizeEmail` (trim + lowercase) e `truncate` (limite de bytes para user-agent/IP).

**Senhas (`password.go`)**
- `HMAC-SHA256(AUTH_PEPPER, senha)` deriva um segredo de 32 bytes antes do `argon2.IDKey` (Argon2id `v=19`, `m=19456 KiB` = 19 MiB, `t=2`, `p=1`, salt aleatório de 16 bytes via `crypto/rand`, chave de 32 bytes) — parâmetros mínimos recomendados OWASP.
- `HashPassword(password, pepper)` gera o hash PHC `$argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>` e exige pepper com ≥32 bytes.
- `VerifyPassword(password, encoded, pepper)` faz parse PHC com limites anti-abuso (memória 8 MiB–256 MiB, iterações 1–10, paralelismo 1–16, salt 8–64 bytes, chave 16–64 bytes), recalcula o hash com os parâmetros armazenados e compara em tempo constante (`hmac.Equal`); hashes malformados/legados/dummy retornam `false` sem panic.
- `HashToken(token, pepper)` gera `HMAC-SHA256` em hex de 64 caracteres — apenas esse hash é persistido em `auth_sessions`.

**Tokens opacos (`token.go`)**
- `AccessTokenPrefix = "dma_"`, `RefreshTokenPrefix = "dmr_"`, 32 bytes aleatórios (`crypto/rand`) em base64url sem padding.
- `generateOpaqueToken(prefix, reader)` (reader injetável nos testes) e `looksLikeToken(raw, prefix)` (tamanho e prefixo esperados).

**Repositório (`repository.go`)**
- `Repository` — interface de persistência com queries sempre filtradas por tenant: `FindUserByEmail`, `FindTenant`, `CreateSession`, `RotateSession`, `RevokeFamiliesByTokens`, `FindSessionContextByAccessHash`, `ListUsers`, `FindUserByID`, `CreateUser`.
- `PostgresRepository` sobre `pgxpool.Pool` (`NewPostgresRepository` valida pool).
- `RotateSession` executa em transação: `SELECT ... FOR UPDATE` pelo hash do refresh antigo; se já foi rotacionado (`replaced_by_id != NULL`) revoga toda a família (`revoked_at`) e retorna `ErrRefreshReuse`; se revogado/expirado retorna `ErrInvalidRefresh`; valida usuário e tenant ativos dentro da transação; cria a nova sessão na mesma família e marca a antiga com `revoked_at`, `replaced_by_id` e `last_used_at`.
- Tratamento de erros PostgreSQL: violação única (`23505`) em `users` → `ErrEmailInUse`; UUID inválido (`22P02`) e ausência de linha → `ErrNotFound`.
- `FindSessionContextByAccessHash` só retorna sessão não revogada e com `access_expires_at > now()`; `CreateSession` gera `family_id` via `gen_random_uuid()`.

**Serviço (`service.go`)**
- `NewService(repo, Options)` valida repositório, pepper ≥32 bytes e `RefreshTTL > AccessTTL`; gera um hash dummy Argon2id para equalizar o custo de verificação quando o e-mail não existe (mitigação de enumeração por timing).
- `Login` — normaliza e-mail, rejeita entradas vazias/longas, busca usuário por e-mail (case-insensitive via índice `lower(email)`), verifica Argon2id + pepper, exige usuário e tenant ativos e cria sessão com hashes HMAC dos tokens; falhas sempre retornam `ErrInvalidCredentials`.
- `Refresh` — valida formato do token (`dmr_`), emite novo par, rotaciona a sessão na mesma família via repositório e retorna `ErrRefreshReuse` quando detecta reutilização.
- `Logout` — revoga todas as sessões da família localizada pelo hash do access e/ou refresh token; sem tokens é no-op idempotente.
- `Authenticate` — valida formato `dma_`, consulta sessão pelo hash com validade, exige usuário e tenant ativos e retorna `Principal`; token inválido/expirado/revogado → `ErrUnauthorized`.
- `ListUsers`/`GetUser` — sempre recebem o `tenantID` do `Principal`; `GetUser` de outro tenant retorna `ErrNotFound`; IDs vazios falham.
- `CreateUser` — valida nome (1–255 runas), e-mail (`mail.ParseAddress`, sem espaços, máx. 255 bytes), senha (8–128 bytes), papel (`admin`/`supervisor`/`agent`), gera hash Argon2id+pepper e cria no tenant recebido (nunca do payload); retorna sem `PasswordHash` e loga apenas IDs/tenant/papel.

**Tabela e migration (`0002_auth_sessions.sql`)**
- Cria índice único `users_email_lower_unique_idx` em `users (lower(email))`.
- Cria `auth_sessions` (`id` uuid PK, `tenant_id`/`user_id` FKs com `ON DELETE CASCADE`, `family_id` uuid, `refresh_token_hash`/`access_token_hash` varchar(64) únicos, `access_expires_at`, `refresh_expires_at`, `replaced_by_id` uuid, `revoked_at`, `last_used_at`, `user_agent` varchar(512), `ip_address` varchar(64), `created_at`) e índices em `family_id`, `user_id` e `tenant_id`.
- O total de migrations embutidas passa a 3 e o schema completo a 14 tabelas (incluindo `schema_migrations`).

### 5.7 `cmd/api` e `cmd/migrate` e `internal/logging`

- `logging.New(level)` — `slog.NewJSONHandler` em stdout.
- `cmd/api/main.go`:
  - carrega config, cria logger JSON;
  - abre `pgxpool` (limites da config) e Redis com contexto de boot de 15s — falha encerra o processo;
  - se `MIGRATE_ON_START=true`, executa `migrations.Apply` antes de subir HTTP;
  - cria `auth.PostgresRepository`, `auth.Service` (pepper/TTLs da config) e injeta no HTTP via `httpapi.WithAuth` e `httpapi.WithCookieSecure`;
  - registra `postgres` e `redis` como dependências do `/readyz`;
  - `http.Server` com `ReadHeaderTimeout=5s`, `ReadTimeout=15s`, `WriteTimeout=30s`, `IdleTimeout=60s`, `MaxHeaderBytes=1MiB`;
  - shutdown gracioso em `SIGINT`/`SIGTERM`, fechando pool e cliente Redis nos `defer`.
- `cmd/migrate/main.go` — carrega config/logger, abre pool, executa `migrations.Apply` com timeout de 2 minutos, loga total/aplicadas/já aplicadas e encerra.

### 5.8 Testes Go

- `config_test.go`: válido, defaults (incluindo `AUTH_ACCESS_TTL=15m`, `AUTH_REFRESH_TTL=720h`, `AUTH_COOKIE_SECURE=true`), overrides de pool/migrate/auth, erros (envs obrigatórias, ambiente/log, esquemas, shutdown, `DB_MAX_CONNS`, `DB_MIN_CONNS`, `MIGRATE_ON_START`, `AUTH_PEPPER` ausente/curto, `AUTH_ACCESS_TTL`/`AUTH_REFRESH_TTL` inválidos, `AUTH_COOKIE_SECURE` inválido, refresh ≤ access, TTL zero), `Config` zero.
- `auth/password_test.go`: formato PHC Argon2id, verificação correta/errada/pepper diferente, salt único por hash, rejeição de hashes inválidos/legados/dummy sem panic, `HashToken` determinístico.
- `auth/token_test.go`: geração de tokens `dma_`/`dmr_`, prefixo e formato, propagação de erro de entropia, rejeição de formatos inválidos.
- `auth/service_test.go`: validação de options, credenciais inválidas genéricas, usuário inativo, refresh/access malformados, logout vazio, tenant da sessão em `GetUser`, validações e hash Argon2id em `CreateUser` (sem senha em claro).
- `auth/integration_test.go` — com `TEST_DATABASE_URL`: login/`Authenticate` com sucesso e falhas genéricas, refresh com rotação e detecção de reuso revogando a família, logout idempotente, expiração de access/refresh, isolamento multi-tenant (`ListUsers`/`GetUser`/IDOR → `NotFound`), e-mail duplicado global → `ErrEmailInUse`, criação de usuário, usuário e tenant inativos invalidando sessão.
- `httpapi/server_test.go`: healthz, readyz sem dependências, dependências OK, dependência falhando (503 sem vazar erro), timeout de readiness, 405, 404, headers.
- `httpapi/auth_test.go`: cookies `HttpOnly`/`Secure`/`SameSite=Lax` e paths/max-age, `401` genérico sem detalhes no login, JSON inválido/duplicado para 400, `401` sem token com `WWW-Authenticate: Bearer`, `Bearer` e cookie no `/me` sem `password`, header `Authorization` malformado não cai no cookie, tenant sempre derivado da sessão mesmo com `tenant_id` em query/header, `GetUser` cross-tenant → `404`, `POST /users` exige admin (`403` para agente) e ignora `tenant_id` do body, conflito de e-mail → `409`, refresh via body/cookie rotaciona cookies, refresh inválido limpa cookies, logout revoga e limpa cookies.
- `httpapi/auth_integration_test.go` — E2E HTTP real com PostgreSQL (`TEST_DATABASE_URL`): login/cookies, `/me` com spoof de `X-Tenant-ID`, `/me` sem sessão/token inválido → `401`, listagem isolada, IDOR `404`, agente `403` em `POST /users`, admin cria mesmo com `tenant_id` do outro tenant, refresh rotaciona cookies e reuso revoga a família (`401`), logout limpa cookies/revoga.
- `database/database_test.go`: URL vazia e sanitização de URL inválida sem vazar segredo; defaults de opções.
- `migrations/migrations_test.go`: lista embutida (3 migrations, ordem, checksum SHA-256, markers), split de statements, regex de nome.
- `database/integration_test.go` — roda só com `TEST_DATABASE_URL`/`TEST_REDIS_URL`: conecta no PostgreSQL, ping e SET/GET/DEL no Redis (DB 15).
- `migrations/integration_test.go` — roda só com `TEST_DATABASE_URL` contra `deskmax_crm_test` no `srv01br`: reset do schema, aplica do zero (14 tabelas + 3 registros + FK de `flows`), idempotência, checksum divergente bloqueia, execução concorrente com advisory lock aplica exatamente 3 migrations.

**Validação executada:** `gofmt`, `go vet ./...`, `go test -race ./...` unitário e `go test -race -p 1 ./...` com as integrações contra PostgreSQL/Redis central no `srv01br` (todos os pacotes ok, incluindo `auth`, `httpapi` e `migrations`), além de builds estáticos `CGO_ENABLED=0` de `cmd/api` e `cmd/migrate`.

---

## 6. Backend legado Nitro (`server/`)

### 6.1 Configuração (`nuxt.config.ts`)

- `compatibilityDate: '2025-07-15'`, `telemetry: false`, `devtools: false`.
- Título da aplicação e favicon em `app.head`.
- Vite com plugin Tailwind; CSS global `~/assets/css/main.css`.
- `runtimeConfig`:
  - servidor: `databaseUrl`, `redisUrl`, `evolutionApiUrl` (default `https://evolution.ricardtech.top`), `evolutionApiKey`, `aptabaseAppKey`, `aptabaseHost` (default `https://telemetry.ricardtech.top`).
  - público: `aptabaseAppKey` (`NUXT_PUBLIC_APTABASE_APP_KEY`), `aptabaseHost` (`NUXT_PUBLIC_APTABASE_HOST`).
- **Sem fallbacks de segredos** — removidos nesta rodada.

### 6.2 Banco de dados (`server/db/`)

**`server/db/index.ts`**
- `createDb()` — exige `DATABASE_URL` (erro claro se ausente); cria cliente `postgres` com `max: 15`, `idle_timeout: 30s`, `connect_timeout: 10s`; retorna `drizzle(client, { schema })`.
- `db` — `Proxy` com inicialização preguiçosa (permite build sem banco; falha em runtime com mensagem clara).
- Exporta `schema`.

**`drizzle.config.ts`** — exige `DATABASE_URL`; schema em `./server/db/schema/index.ts`; migrations em `./server/db/migrations`; dialeto PostgreSQL.

**Schema Drizzle (12 tabelas)**

| Tabela | Campos principais | Relações/notas |
|---|---|---|
| `tenants` | `id`, `name`, `document`, `email`, `phone`, `plan` (default `pro`), `max_connections`, `max_users`, `active`, `settings` (jsonb: `antiBan`, `aiSettings`), timestamps | Raiz do multi-tenant |
| `users` | `id`, `tenant_id`, `name`, `email`, `password_hash`, `role` (default `agent`: admin/supervisor/agent), `avatar_url`, `online`, `active`, `last_seen_at`, timestamps | FK tenant cascade |
| `whatsapp_instances` | `id`, `tenant_id`, `name`, `instance_key` (único), `token`, `phone`, `status` (open/connecting/close), `qrcode`, `profile_picture_url`, `is_default`, `is_ai_enabled`, `webhook_config`, `last_connected_at`, timestamps | FK tenant cascade |
| `queues` | `id`, `tenant_id`, `name`, `color`, `greeting_message`, `out_of_hours_message`, `schedules` (jsonb dia/start/end), `order`, timestamps | FK tenant cascade |
| `contacts` | `id`, `tenant_id`, `wallet_user_id`, `name`, `number`, `email`, `document`, `profile_pic_url`, `is_group`, `opt_out`, `opt_out_at`, `tags` (jsonb string[]), `extra_info` (jsonb), timestamps | FK tenant cascade; `wallet_user_id` → users set null |
| `tickets` | `id`, `tenant_id`, `contact_id`, `user_id`, `queue_id`, `whatsapp_id`, `protocol`, `status` (pending/open/closed), `unread_messages`, `last_message`, `last_message_at`, `is_ai_handled`, `closed_at`, timestamps | FKs cascade/set null conforme schema |
| `messages` | `id`, `tenant_id`, `ticket_id`, `contact_id`, `message_id`, `from_me`, `body`, `media_type` (chat/image/audio/video/document), `media_url`, `status`, `ack`, `is_ai_generated`, `ai_metadata` (provider/model/tokens/responseTimeMs), timestamps | FK ticket/contact cascade |
| `kanban_lanes` | `id`, `tenant_id`, `title`, `color`, `position`, timestamps | FK tenant cascade |
| `kanban_cards` | `id`, `tenant_id`, `lane_id`, `ticket_id`, `contact_id`, `user_id`, `title`, `value` (numeric 12,2), `position`, `tags`, `expected_close_at`, timestamps | FKs cascade/set null |
| `knowledge_documents` | `id`, `tenant_id`, `title`, `category` (default `geral`), `content`, `search_vector`, `is_active`, `hit_count`, `metadata`, timestamps | FK tenant cascade |
| `campaigns` | `id`, `tenant_id`, `whatsapp_id`, `name`, `message_template`, `status` (draft/scheduled/running/paused/completed/cancelled), `scheduled_for`, `total_contacts`, `sent_contacts`, `failed_contacts`, `anti_ban_config`, timestamps | FKs tenant/whatsapp cascade |
| `flows` | `id`, `tenant_id`, `name`, `description`, `trigger_type` (new_conversation/keyword/manual/follow_up), `trigger_keywords`, `nodes` (jsonb FlowNode[]), `edges` (jsonb FlowEdge[]), `active`, timestamps | Types `FlowNode`, `FlowEdge` |

**Tipos de fluxo** (`server/db/schema/flows.ts`):
- `FlowNode`: `id`, `type` (`start|message|menu|condition|transfer|followup|media`), `position {x,y}`, `data` (label, text, options, conditionType, queueId, userId, delayMinutes, mediaUrl, mediaType).
- `FlowEdge`: `id`, `source`, `target`, `sourceHandle?`, `targetHandle?`, `label?`.

**Migrations**
- `0000_common_masque.sql` — cria as 11 tabelas iniciais e FKs.
- `0001_demonic_prowler.sql` — cria `flows` e FK para `tenants`.
- **Não há RLS habilitado**; isolamento hoje depende do filtro manual nas queries (e várias rotas usam tenant fixo `00000000-0000-0000-0000-000000000001`).

### 6.3 APIs HTTP (`server/api/`)

Todas usam `defineEventHandler` do H3. Não há middleware global de autenticação/autorização nesta versão legada.

| Método | Rota | Comportamento atual |
|---|---|---|
| `POST` | `/api/ai/ask` | Body `{ message, contactName?, history? }`. Valida mensagem não vazia (400). Chama `generateAIResponse` e retorna `{ success, response }`. |
| `GET` | `/api/antiban/status` | Conta contatos com `opt_out` e total de tickets; `healthScore = max(85, 100 - optOut*3)`; retorna estatísticas anti-ban, faixa de horário, palavras de opt-out e features (alguns valores estáticos). |
| `GET` | `/api/contacts/:id/details` | Retorna contato + `walletUser`, últimos 20 tickets e deals do Kanban com lane; `totalDealsValue` somado. 400 sem id, 404 não encontrado. |
| `GET` | `/api/events/sse` | Streaming SSE; headers `text/event-stream`, `no-cache`, `keep-alive`, `X-Accel-Buffering: no`. Envia evento `connected`; assina `eventHub`; filtra por `tenantId` **opcional** da query (sem tenant, recebe tudo); heartbeat `: heartbeat` a cada 20s; limpa timer/unsubscribe no `close`. |
| `PUT` | `/api/flows/:id` | Atualiza parcialmente `name`, `description`, `triggerType`, `triggerKeywords`, `nodes`, `edges`, `active`; `updatedAt=now`; 404 se não existir; telemetria `Fluxo Executado`. |
| `GET` | `/api/flows` | Tenant fixo `...0001`; lista fluxos por `createdAt desc`; se vazio, cria “Fluxo Padrão de Boas-Vindas e Triagem” com 6 nós e 5 arestas. |
| `PUT` | `/api/kanban/cards/:id/move` | Body `{ targetLaneId, position? }` (default 0). Valida card e coluna destino; atualiza `laneId`, `position`, `updatedAt`; telemetria `Movimentação no Kanban`. |
| `POST` | `/api/kanban/cards` | Body `{ title, value?, laneId, contactId, userId?, tags?, expectedCloseAt? }`. Exige título/lane/contato; valida lane; herda `tenantId` da lane; cria card e telemetria. |
| `GET` | `/api/kanban/lanes` | Query `tenantId` opcional; fallback primeiro tenant; se sem lane, cria 6 padrões (Novo Lead, Contato Feito, Proposta Enviada, Negociação, Fechado Ganho, Perdido); retorna lanes com cards (contato/usuário) e totais. |
| `GET`/`POST` | `/api/knowledge` | Tenant fixo `...0001`. Garante seed chamando `searchKnowledgeBase('teste',1)`. GET lista documentos; POST cria com `{ title, category?, content }`. |
| `GET` | `/api/queues` | Tenant fixo `...0001`; se vazio cria 3 filas padrão (Comercial & Vendas, Suporte Técnico, Financeiro & Cobrança) e retorna ordenadas por `order`. |
| `GET` | `/api/quick-replies` | Lista hardcoded de 5 respostas (`/ola`, `/pix`, `/horario`, `/suporte`, `/encerrar`). |
| `POST` | `/api/tickets/:id/close` | Marca ticket como `closed`, `closedAt=now`; emite `ticket:update`; retorna ticket atualizado. |
| `GET` | `/api/tickets/:id/messages` | Zera `unreadMessages` do ticket; retorna últimas 100 mensagens em ordem crescente de `createdAt`. |
| `POST` | `/api/tickets/:id/send` | Body `{ text }`. Carrega ticket/contato/instância; valida via `checkAntiBanSafety`; envia texto via Evolution com presença `composing` de 1s; salva mensagem (`fromMe`, status `sent`, ack `1`); atualiza ticket (`lastMessage`, status `open`); emite `message:new`; telemetria de erro e 500 em falha. |
| `POST` | `/api/tickets/:id/toggle-ai` | Alterna `isAiHandled`; emite `ticket:update`; retorna `{ success, isAiHandled }`. |
| `POST` | `/api/tickets/:id/transfer` | Body `{ userId?, queueId? }`; atualiza responsável/fila; emite `ticket:update`. |
| `GET` | `/api/tickets` | Query `status` (default `open`; `all` remove filtro), `tenantId` opcional, `search` (declarado, não usado); joins com contato, usuário, fila, WhatsApp; ordena `lastMessageAt desc`; limite 50. |
| `GET` | `/api/users` | Tenant fixo `...0001`; lista usuários; se vazio cria admin padrão com `passwordHash: 'argon2_dummy_hash_for_dev'` (placeholder de desenvolvimento). |
| `GET` | `/api/utils/cep/:cep` | Sanitiza para 8 dígitos; consulta ViaCEP; 400 inválido, 404 não encontrado, 502 falha. |
| `GET` | `/api/utils/cnpj/:cnpj` | Sanitiza para 14 dígitos; consulta BrasilAPI; mapeia razão social, fantasia, situação, CNAE, endereço, telefone; 400/502. |
| `POST` | `/api/webhook/evolution` | Recebe eventos Evolution. Sem validação de assinatura/segredo. Eventos: `CONNECTION_UPDATE` (atualiza status/`lastConnectedAt`, telemetria, emite `instance:status`); `QRCODE_UPDATED` (salva base64, status `connecting`); `MESSAGES_UPSERT` (ignora grupos/status; extrai texto/caption/mídia; localiza/cria contato; detecta opt-out; localiza ticket `open`/`pending` ou cria novo com protocolo `YYYY` + últimos 6 dígitos de timestamp; atualiza último msg/unread; salva mensagem; emite `ticket:new`/`ticket:update`/`message:new`; se ticket `isAiHandled` e contato não opt-out, dispara resposta IA assíncrona; em handoff desliga IA, marca `pending` e envia aviso; senão envia resposta IA, salva mensagem e atualiza ticket). |

### 6.4 Utilitários do servidor (`server/utils/`)

#### `ai.ts`
- `HANDOFF_TRIGGERS`: regex para pedidos explícitos de humano (`falar com humano/atendente`, `quero humano`, `procon`, `processar`, `advogado`, etc.).
- `AIResponse`: `{ text, model, latencyMs, shouldHandoff, handoffReason?, tokensUsed? }`.
- `generateAIResponse({ userMessage, contactName?, conversationHistory? })`:
  1. Checa handoff direto → resposta padrão de transferência (`Brain.IA-RuleEngine`).
  2. Busca top 3 documentos no RAG (`searchKnowledgeBase`).
  3. Monta prompt de sistema (Brain.IA, pt-BR, base de conhecimento, regras, tag `[HANDOFF: motivo]`).
  4. Tenta OpenRouter (`meta-llama/llama-3.3-70b-instruct:free`, temperature 0.5, max_tokens 300) se `OPENROUTER_API_KEY`.
  5. Fallback Gemini `gemini-1.5-flash` (chave via env `GEMINI_API_KEY`; hoje enviada em query string — ponto a corrigir na migração).
  6. Fallback heurístico local (preços, PIX/pagamento, horário, genérico) com `Brain.IA-LocalEngine`.
  7. Detecta e remove `[HANDOFF: ...]`.
  8. Telemetria `Resposta da IA` (modelo, latência, handoff, tokens).

#### `antiban.ts`
- `OPT_OUT_PATTERNS` e `isOptOutMessage(text)`: reconhece `stop`, `parar`, `sair`, `cancelar`, `descadastrar`, `não quero`, `bloquear`, `chega`, `fim`.
- `isWithinBusinessHours(start='08:00', end='20:00')`: compara minutos do dia.
- `calculateHumanJitter(min=8, max=25)`: inteiro aleatório inclusivo.
- `checkAntiBanSafety({ instanceKey, recipientNumber, isOptOutContact?, respectBusinessHours? })`:
  1. bloqueia opt-out;
  2. bloqueia fora do horário se solicitado;
  3. Redis `antiban:recipient:<number>`: se existir retorna bloqueio com jitter 10–30s; senão grava `1` com TTL 5s; **fail-open** se Redis falhar.
- `getAntiBanStats()`: `{ jitterMinSeconds: 8, jitterMaxSeconds: 25, maxMessagesPerMinute: 20, businessHoursOnly: true }`.

#### `guardrails.ts` (não usado pela rota de envio atual)
- Tipos `GuardrailStage`, `GuardrailCheckItem`, `GuardrailEvaluation`, `BeforeSendContext`.
- `evaluateBeforeSendGuardrails(context)` executa 7 verificações em ordem:
  1. `1_OPT_OUT_LGPD` — mensagem STOP/SAIR etc.;
  2. `2_BUSINESS_HOURS` — se `respectBusinessHours` e fora de 08:00–20:00;
  3. `3_HUMAN_HANDOFF` — bloqueia IA se `isAiAutonomous && isAssignedToHuman`;
  4. `4_RATE_LIMIT_THROTTLE` — bloqueia se `recentMessagesCountLastMinute >= 25` (delay 15s);
  5. `5_HUMAN_JITTER` — calcula atraso 8–22s (sempre passa, registra delay);
  6. `6_BLACKLIST` — bloqueia `isBlacklisted`;
  7. `7_INSTANCE_HEALTH` — exige `instanceStatus === 'open'`.
- Retorna `{ allowed, blockedAt?, reason?, evaluatedAt, delaySeconds, checks }`; emite telemetria em bloqueios LGPD.

#### `rag.ts`
- `KnowledgeMatch`: `{ title, category, content }`.
- `searchKnowledgeBase(query, limit=3)`: tenant fixo `...0001`; se zero documentos, executa `seedDefaultKnowledgeBase` com 4 documentos (planos/preços, horário, PIX/financeiro, garantia/cancelamento); busca até 10 docs e pontua por ocorrência de palavras (>2 chars) em título+conteúdo; retorna top `limit`. **Não usa `tsvector`/`search_vector` ainda** (busca em memória).

#### `eventHub.ts`
- `ChatEventType`: `ticket:new | ticket:update | message:new | message:ack | instance:status`.
- `ChatServerEvent`: `{ type, tenantId, data, timestamp }`.
- Classe `ChatEventHub`: `subscribe(listener) => unsubscribe`, `emit(type, tenantId, data)`, `getSubscriberCount()`. Pub/sub **em memória** (só funciona em instância única; não há fan-out Redis).

#### `evolution.ts`
- `EVOLUTION_URL` (env ou default `https://evolution.ricardtech.top`); `getEvolutionApiKey()` exige `EVOLUTION_API_KEY`.
- `evolutionFetch<T>(endpoint, { method?, body? })`: `fetch` com header `apikey` e `Content-Type`; lança erro em `!res.ok`; telemetria de erro.
- `sendEvolutionTextMessage({ instanceKey, recipientNumber, text, simulateTypingSeconds? })`: normaliza dígitos; opcional `POST /chat/sendPresence/<key>` com `presence: composing` e espera o delay; `POST /message/sendText/<key>` com `linkPreview: true`; retorna `{ messageId, status }`.
- `sendEvolutionMediaMessage({ instanceKey, recipientNumber, mediaUrl, mediaType, caption?, fileName? })` → `POST /message/sendMedia/<key>`.
- `getEvolutionInstanceStatus(key)` → `GET /instance/connectionState/<key>`; default `close` em erro.
- `connectEvolutionInstance(key)` → `GET /instance/connect/<key>` (pairing/code/base64/count).
- `setEvolutionInstanceWebhook(key, url)` → `POST /webhook/set/<key>` com eventos `MESSAGES_UPSERT`, `MESSAGES_UPDATE`, `MESSAGES_DELETE`, `CONNECTION_UPDATE`, `QRCODE_UPDATED`; telemetria; retorna boolean.

#### `redis.ts`
- Singleton preguiçoso `ioredis`; `getRedisUrl()` exige `REDIS_URL`; opções `maxRetriesPerRequest: 3`, `enableReadyCheck: false`, retry até 2s (`times*200`), `lazyConnect: true`; handler de erro apenas `console.warn`.

#### `deviceDetector.ts`
- `ServerDeviceInfo` e `parseUserAgentHeaders(userAgentHeader?)`: usa `UAParser`; detecta distro Linux (BigLinux, Ubuntu, Debian, Manjaro, Arch, Fedora, Mint; fallback `/etc/os-release`); classifica `Celular | Tablet | Notebook | Computador`; preenche marca/modelo/navegador.

#### `telemetry.ts`
- `trackServerEvent(nomeEvento, propriedades, options?)`: se `APTABASE_APP_KEY` ausente retorna `false` (desabilitado); envia `POST <APTABASE_HOST>/api/v0/event` com `App-Key`, sessionId do servidor, props de dispositivo/SO e propriedades; falhas apenas `console.warn`.
- `trackServerError(erro, contexto?)`: envia `POST /api/v0/error` (mensagem, tipo, stack, severidade/kind, SO) e também dispara evento `Erro no Aplicativo`; desabilitado sem chave.

---

## 7. Frontend Nuxt/Vue (`app/`)

### 7.1 `app/app.vue` (~3.711 linhas)

Monólito com `<script setup lang="ts">` e 8 abas controladas por `currentTab`:

- **dashboard** — KPIs, gráfico semanal, período, refresh simulado, cards de status.
- **chat** — lista de tickets (`sampleTickets`), conversa atual (`ticketMessagesMap`), envio de mensagem, sugestão IA, toggle IA, transferência, fechamento, side panel CRM (tags, notas, coaching, CEP/CNPJ, teste IPTV, Omni Gestor, Pay Hub PIX, tutorial Play Max) — em grande parte **simulado/local**.
- **kanban** — presets por negócio (`iptv`/`agency`/`retail`), drag-and-drop em memória (`presetKanbanData`), total de pipeline.
- **contacts** — lista de contatos local, busca, Customer 360 modal com validação CPF/CNPJ e consultas **diretas do browser** ao ViaCEP (`$fetch('https://viacep.com.br/...')`) e BrasilAPI.
- **flows** — canvas de nós em memória (`canvasNodes`, `dynamicFlowEdges`), paleta de nós, arrastar/adicionar/remover, salvar apenas notificação local.
- **connections** — lista de conexões simuladas (whatsapp/telegram/meta/fb), modal de criação local; campos de tokens/API keys apenas em memória.
- **ai** — estúdio com 3 agentes (`sales`, `support`, `billing`), modelos, campos de chaves Gemini/OpenRouter/OpenAI (valores **placeholder fixos no código**, a remover), playground local, documentos RAG locais, configurações de prompt/temperatura.
- **settings** — abas internas `company | queues | users | quick | tags | integrations`; CRUDs locais de filas e atendentes em memória.

**Dívidas conhecidas:** ausência de autenticação/tela de login; dados mockados; campos `any`; chaves/segredos placeholder; chamadas externas diretas do browser; lógica de negócio duplicada fora dos composables.

### 7.2 Composables

**`app/composables/useChat.ts`**
- Interfaces: `Ticket`, `Message`, `QueueItem`, `UserItem`, `QuickReplyItem`, `AntiBanInfo`.
- Estado reativo: `tickets`, `currentTicket`, `messages`, `currentStatusTab`, `selectedQueueFilter`, loading/error, `queues`, `users`, `quickReplies`, `antiBanStatus`, `eventSource`.
- Computed `filteredTickets`.
- Métodos: `fetchTickets` (`GET /api/tickets?status=...`), `fetchQueues` (`GET /api/queues`), `fetchUsers` (`GET /api/users`), `fetchQuickReplies`, `fetchAntiBanStatus`, `selectTicket` (`GET /api/tickets/:id/messages`), `sendMessage` (`POST /api/tickets/:id/send`), `transferTicket` (`POST /api/tickets/:id/transfer`), `toggleAiHandling` (`POST /api/tickets/:id/toggle-ai`), `suggestAiResponse` (`POST /api/ai/ask`), `closeTicket` (`POST /api/tickets/:id/close`), `initSSE` (`EventSource('/api/events/sse')`).
- Ciclo de vida: inicialização no `onMounted` e limpeza no `onUnmounted` (fecha EventSource).

**`app/composables/useKanban.ts`**
- Interfaces `KanbanCard`, `KanbanLane`.
- Estado: `lanes`, `isLoading`, `totalPipelineValue`, `totalDealsCount`.
- `fetchKanban` (`GET /api/kanban/lanes`), `moveCard(cardId, targetLaneId)` (`PUT /api/kanban/cards/:id/move` e refetch), `onMounted(fetchKanban)`.

**`app/composables/useFlowbuilder.ts`**
- Interfaces `FlowNode`, `FlowEdge`, `Flow`.
- Estado: `flows`, `currentFlow`, `selectedNode`, loading/saving/saveSuccess.
- `fetchFlows` (`GET /api/flows`), `selectFlow`, `addNode(type)` com defaults por tipo, `removeNode`, `connectNodes(sourceId, targetId, label?)`, `saveFlow` (`PUT /api/flows/:id` com nós/arestas/ativos).

### 7.3 Plugin e utilitários do cliente

**`app/plugins/aptabase.client.ts`**
- Obtém `useRuntimeConfig().public`; chama `inicializarTelemetria(appKey, host)`.
- Registra evento `Acesso ao DeskMax CRM` com `Página` e `Referrer`.
- Instala `vueApp.config.errorHandler` e listeners `window.error`/`unhandledrejection` enviando para `registrarErroAplicativo`.
- Telemetria é no-op se a app key pública não estiver configurada.

**`app/utils/telemetry.ts`**
- `APP_VERSION = '1.0.2'`.
- `UsuarioAutenticado`, `definirUsuarioAutenticado`, `inicializarTelemetria(appKey, host)`.
- `registrarEvento(nome, props)` enriquece com usuário autenticado e dados do dispositivo.
- Helpers: `registrarStatusWhatsapp`, `registrarRespostaIA`, `registrarProtecaoAntiBan`, `registrarFluxoExecutado`, `registrarMovimentacaoKanban`, `registrarCampanhaIniciada`, `registrarErroAplicativo`.

**`app/utils/deviceDetector.ts`**
- `DeviceInfo` e `detectClientDevice()`: UAParser, lista de distros Linux, classificação Celular/Tablet/Notebook/Computador, resolução/orientação de tela, fallback SSR.

---

## 8. Fluxos de negócio

### 8.1 Recebimento de mensagem WhatsApp → ticket

1. Evolution API envia `POST /api/webhook/evolution` com `event: MESSAGES_UPSERT`.
2. Backend identifica instância por `instance_key` (sem validação criptográfica hoje).
3. Extrai contato (remoteJid), texto/caption/tipo de mídia; ignora grupos/status.
4. Localiza contato do tenant ou cria; se mensagem é STOP/SAIR/etc., marca `opt_out` e `opt_out_at`.
5. Localiza ticket `open`/`pending` do contato ou cria novo com protocolo e último texto.
6. Salva mensagem (status `delivered` para inbound; `sent` para outbound) e emite eventos SSE (`ticket:new`, `ticket:update`, `message:new`).
7. Se ticket tem `is_ai_handled` e contato não está em opt-out, gera resposta IA assíncrona; em handoff desliga IA e marca ticket `pending`; senão envia resposta via Evolution e persiste mensagem + atualiza ticket.

### 8.2 Envio manual de mensagem

`POST /api/tickets/:id/send` → carrega ticket/contato/instância → `checkAntiBanSafety` (opt-out/horário/Redis) → `sendEvolutionTextMessage` → persiste mensagem → atualiza ticket para `open` → `eventHub.emit('message:new')`.

### 8.3 IA / RAG / Handoff

`generateAIResponse` usa base de conhecimento (RAG) para compor prompt, tenta OpenRouter → Gemini → fallback local; gatilhos explícitos e tag `[HANDOFF: ...]` transferem para atendimento humano.

### 8.4 Kanban

Lanes por tenant (seed de 6 colunas); cards com valor, contato, responsável, tags e data prevista; movimentação atualiza lane/posição. `GET /api/kanban/lanes` retorna totais por coluna e pipeline.

### 8.5 Fluxos

`flows` armazena nós/arestas em JSONB; `GET /api/flows` cria fluxo padrão de triagem se vazio; `PUT /api/flows/:id` persiste alterações. A execução do runtime de fluxos ainda não existe no backend; o editor do frontend é local.

---

## 9. Segurança e LGPD

### 9.1 Controles já aplicados nesta rodada

- Remoção de segredos hardcoded de `nuxt.config.ts`, `drizzle.config.ts`, `server/db/index.ts`, `server/utils/redis.ts`, `server/utils/evolution.ts`, `server/utils/telemetry.ts` e `app/utils/telemetry.ts`.
- Telemetria desabilitada quando chaves não estão configuradas; app key pública via `NUXT_PUBLIC_APTABASE_APP_KEY`.
- `docs/reverse-engineering/auth_data.json` e `infra/evolution/.env.example` removidos do índice Git; `.gitignore` atualizado para sensíveis (`.env*`, `auth_data.json`, `*.pem`, `*.key`, keystores).
- UI de exemplo de conexão em `app/app.vue` não exibe mais credencial real (usa placeholder `USUARIO:SENHA@HOST`).
- Variáveis documentadas em `docs/ENV_VARS.md`; boot falha sem env obrigatória.
- Backend Go nasce com validação estrita de env, headers de segurança e logs estruturados sem segredos.
- Backend Go E3-02: erros de parsing de `DATABASE_URL`/`REDIS_URL` são genéricos (não ecoam usuário/senha), `/readyz` não expõe detalhes internos de erro na resposta HTTP (apenas log `Warn`) e as credenciais de teste ficam em arquivo local fora do repositório.
- Redis central (E3-02): criado usuário ACL dedicado `deskmax_app` com namespace `~deskmax:*`/`&deskmax:*` e `+@all -@dangerous -acl` (bloqueia `FLUSHALL`, `CONFIG`, `KEYS`, comandos `ACL`, etc.); a senha `default` permanece inalterada para o CDN Proxy que a utiliza. ACL persistido em `/data/users.acl` no volume central e credencial do `deskmax_app` mantida apenas fora do Git (`~/.config/deskmax/redis.env`, chmod 600). Validado acesso externo via `rediss://` (TLS obrigatório no Traefik, SNI `redis.ricardtech.top`) e interno via `redis://redis-central-faqd0p:6379` na `dokploy-network`.
- Autenticação/sessão Go (E1-03):
  - Senhas com Argon2id (`19 MiB`, `t=2`, `p=1`), salt único de 16 bytes e derivação prévia por `HMAC-SHA256(AUTH_PEPPER, senha)`; o pepper é obrigatório (≥32 bytes), sem default, nunca persistido nem logado.
  - Tokens opacos aleatórios de 32 bytes (`dma_` access, `dmr_` refresh); apenas o HMAC-SHA256 (com pepper) é armazenado em `auth_sessions`.
  - Cookies `deskmax_access` (`Path=/`) e `deskmax_refresh` (`Path=/api/v1/auth`) com `HttpOnly`, `Secure` (configurável) e `SameSite=Lax`; `Authorization: Bearer` tem precedência e header malformado não cai para cookie.
  - Rotação obrigatória de refresh em transação (`SELECT ... FOR UPDATE`), marcação de sessão substituída e detecção de reuso revogando toda a família; logout revoga a família e é idempotente.
  - Tenant derivado exclusivamente da sessão (`Principal` no contexto); `ListUsers`/`GetUser` filtram por tenant e retornam `404` cross-tenant (IDOR/BOLA); `POST /api/v1/users` exige papel `admin` (`403` caso contrário), ignora `tenant_id` do body e nunca retorna senha/hash.
  - Usuário ou tenant inativos invalidam imediatamente sessões existentes e novos logins; respostas de auth usam `Cache-Control: no-store`, erros genéricos e logs apenas com IDs/tenant/papel.
  - Testes reais de `401`/`403`/IDOR e rotação/reuso de refresh contra PostgreSQL central.
- Guardrails before-send e detecção de opt-out (LGPD) implementados em `server/utils/guardrails.ts` / `antiban.ts`.

### 9.2 Riscos e pendências de segurança (roadmap)

- **Rotacionar credenciais** que já estiveram expostas no histórico Git e sanear histórico (`git filter-repo`/secret scan) — issue E1-01/E1-02. *Observação operacional:* a senha `default` do Redis central é compartilhada com o CDN Proxy e não deve ser rotacionada isoladamente; o DeskMax usa o usuário ACL dedicado `deskmax_app`. Se houver necessidade futura de rotação da credencial `default`, coordenar simultaneamente Redis (`--requirepass`/ACL) e todos os serviços consumidores (ex.: CDN Proxy).
- **Rotas legadas do Nitro** ainda não usam a autenticação/sessão Go: continuam confiando em `tenantId` de query/body ou tenant fixo até a migração Strangler Fig (E4) e o frontend passar a consumir `/api/v1`; o backend Go já possui login/sessão/RBAC completos.
- **RLS no PostgreSQL** ainda não existe (E1-04): o isolamento atual no Go é garantido na camada de repositório/serviço por filtro explícito de `tenant_id` da sessão; RLS e testes de banco por role/tenant entram na próxima issue.
- **Provisionamento inicial**: não há signup público; o primeiro admin precisa ser inserido por seed/script administrativo antes de usar `POST /api/v1/users`.
- **Webhook Evolution sem assinatura/segredo** e sem idempotência; aceita eventos forjados.
- **SSE sem autenticação** e filtro de tenant opcional.
- **EventHub em memória** (não escala horizontalmente).
- **Chaves de IA**: centralizar no backend Go; corrigir envio de chave Gemini em query string; remover placeholders de chaves no `app.vue`; nunca logar chaves.
- **`passwordHash` dummy** no seed de usuários — substituir por hash Argon2id real.
- **Busca webhooks/CEP/CNPJ** sem rate limit; CORS/CSP a definir no Go.
- **Dados pessoais em telemetria** (nomes/e-mails/UA) — revisar minimização LGPD.

---

## 10. Testes

### 10.1 Invariantes (Bun)

`tests/invariants/tenant-isolation.test.ts` — 10 testes:
- Isolamento multi-tenant com armazenamento mock em memória (prova lógica, não integração real).
- 7 guardrails before-send: opt-out LGPD, handoff humano, rate limit >25/min, jitter 8–25s, blacklist, instância desconectada, aprovação total com 7 checks.

Execução: `bun test` (ou `bun run test:invariants`).

### 10.2 Backend Go

- Unitários: `config`, `database` (sanitização de URL e defaults), `httpapi` (healthchecks/readiness/timeout e handlers/middlewares de auth/RBAC), `auth` (Argon2id/pepper, tokens, serviço e validações), `migrations` (embed, checksum, statements, nome).
- Integração (somente com `TEST_DATABASE_URL`/`TEST_REDIS_URL`): conexão PostgreSQL/Redis de teste, SET/GET/DEL com TTL, aplicação das migrations do zero, idempotência, checksum divergente e concorrência com advisory lock; no domínio auth: login, sessão, refresh com rotação e detecção de reuso, logout, expiração, isolamento multi-tenant, IDOR e usuário/tenant inativos; E2E HTTP real cobrindo `401`/`403`/IDOR/cookies/rotação.
- Execução: `go test -race ./...` (os testes de integração são ignorados automaticamente sem as variáveis `TEST_*`); com as variáveis definidas, use `go test -race -p 1 ./...` porque o teste de migrations recria o schema `public` do banco de teste.
- Banco de teste: `deskmax_crm_test` no PostgreSQL central do `srv01br` (role dedicada `deskmax_test`); Redis DB 15 para chaves temporárias com TTL, utilizando o usuário ACL dedicado `deskmax_app` via TLS público (`rediss://deskmax_app:<senha>@redis.ricardtech.top:6379/15`). Nenhum banco é instalado localmente.
- Credenciais de teste (`TEST_DATABASE_URL`, `TEST_REDIS_URL`) ficam apenas em `~/.config/deskmax/test.env` (chmod 600, fora do Git).

---

## 11. Infraestrutura e operação

### 11.1 Dockerfile

- Multi-stage `oven/bun:latest`: builder copia `package.json bun.lock`, roda `bun install --frozen-lockfile`, copia código, `NODE_ENV=production`, `bun run build`.
- Runtime: `oven/bun:latest`, copia `.output` e `package.json`, expõe porta 3000, executa `bun run .output/server/index.mjs`.

### 11.2 Evolution API (`infra/evolution/docker-compose.yml`)

- Imagem `evoapicloud/evolution-api:v2.3.7`, `restart: unless-stopped`, `env_file: .env`.
- Volume `evolution_instances`; rede externa `dokploy-network`.
- Traefik com host `${EVOLUTION_DOMAIN:-evolution.ricardtech.top}`, entrypoint `web`, serviço na porta 8080.
- `.env` local não é versionado; `infra/evolution/.env*` ignorado no Git.

### 11.3 Dashboard

`dashboard/index.html` + `dashboard/status.js` — painel estático de acompanhamento de fases/KPIs, lido por navegador (`window.PROJECT_STATUS`), sem backend próprio.

### 11.4 Servidor `srv01br` (referência)

RAM 11 GiB (~8 GiB disponível), swap 4 GiB histórico sem pressão ativa (PSI 0), 8 vCPUs, ~60 GiB livres, ~40 containers. Orçamento e regras de memória em `docs/PLANO_MIGRACAO_GO_DESKMAX.md` (Go ~256 MiB, Typebot 1,5–2 GiB com folga).

**PostgreSQL e Redis centrais (usados pelo DeskMax a partir da E3-02):**
- PostgreSQL `postgres-central-lgpp8b` (imagem `postgres:18`) na rede `dokploy-network`, DNS interno `postgres-central-lgpp8b:5432` (IP atual `10.0.1.21`, pode mudar em redeploy), exposto externamente em `pg.ricardtech.top:5432` (roteado pelo Traefik, entrada `postgres`).
- Redis `redis-central-faqd0p` (imagem `redis:8`, autenticado por senha) na rede `dokploy-network`, DNS interno `redis-central-faqd0p:6379` (IP atual `10.0.1.117`, pode mudar em redeploy), exposto externamente em `redis.ricardtech.top:6379` via Traefik com **TLS obrigatório** (`rediss://` com SNI `redis.ricardtech.top`; conexão `redis://` sem TLS retorna HTTP 400).
- Fora do servidor (dev local): usar `pg.ricardtech.top` e `rediss://deskmax_app:<senha>@redis.ricardtech.top:6379`. Em containers no `srv01br`: usar o DNS de serviço da `dokploy-network` (PostgreSQL `postgresql://...@postgres-central-lgpp8b:5432` e Redis `redis://deskmax_app:<senha>@redis-central-faqd0p:6379`) para menor latência e sem overhead de TLS; preferir sempre DNS de serviço a IP de overlay.
- **Credencial Redis dedicada:** usuário ACL `deskmax_app` (`~deskmax:*`, `&deskmax:*`, `+@all -@dangerous -acl`), ACL persistido em `/data/users.acl` no volume do Redis central e senha armazenada apenas fora do Git (`~/.config/deskmax/redis.env`, chmod 600). O usuário `default` do Redis central foi mantido com a senha original (usada pelo CDN Proxy) — não reutilizar no DeskMax; `PING` sem autenticação retorna `NOAUTH`.
- Banco de teste criado para o DeskMax: `deskmax_crm_test`, owner/role `deskmax_test` (senha gerada aleatoriamente e armazenada apenas em arquivo local/cofre, nunca versionada).
- Não há instalação local de PostgreSQL/Redis para testes: os testes de integração apontam para essa infraestrutura central.

---

## 12. Alterações por versão

### v1.0.4 — 24/12/2026 (E1-03 — autenticação, sessão e autorização multi-tenant no backend Go)

**Causa raiz**
- O backend Go (E3-01/E3-02) possuía apenas healthchecks, pool PostgreSQL/Redis e migrations; não havia login real, sessão persistida, rotação de tokens nem autorização/criação de usuários isolada por tenant. As rotas legadas do Nitro continuavam sem autenticação. Era necessário criar a base de auth do Go com senhas fortes, tokens opacos, cookies seguros, RBAC e isolamento multi-tenant.

**Arquivos, classes e métodos**
- `backend/internal/config/config.go` (+ `config_test.go`): campos `AuthPepper`, `AuthAccessTTL`, `AuthRefreshTTL`, `AuthCookieSecure`; envs `AUTH_PEPPER` (obrigatória, ≥32 bytes), `AUTH_ACCESS_TTL` (default `15m`), `AUTH_REFRESH_TTL` (default `720h`, deve ser > access), `AUTH_COOKIE_SECURE` (default `true`); validações em `Validate()`.
- `backend/internal/auth/types.go`: `User`, `Tenant`, `Principal`, `Session`, `SessionContext`, `TokenPair`, papéis `admin`/`supervisor`/`agent`.
- `backend/internal/auth/errors.go`: erros sentinela e `ValidationError`.
- `backend/internal/auth/password.go`: `HashPassword`/`VerifyPassword` (Argon2id `m=19456 KiB,t=2,p=1`, salt 16 bytes, HMAC-SHA256 do pepper sobre a senha, parser PHC com limites e comparação `hmac.Equal`) e `HashToken` (HMAC-SHA256 hex para tokens).
- `backend/internal/auth/token.go`: `generateOpaqueToken` (32 bytes aleatórios, prefixos `dma_`/`dmr_`, base64url) e `looksLikeToken`.
- `backend/internal/auth/repository.go`: interface `Repository` e `PostgresRepository` com queries de usuário/tenant/sessão; `RotateSession` transacional com `SELECT ... FOR UPDATE`, revogação da família em reuso (`ErrRefreshReuse`), marcação `replaced_by_id`/`revoked_at`/`last_used_at`; mapeamento de `23505` → `ErrEmailInUse` e `22P02`/no rows → `ErrNotFound`.
- `backend/internal/auth/service.go`: `NewService`, `Login`, `Refresh`, `Logout`, `Authenticate`, `ListUsers`, `GetUser`, `CreateUser`, `issueTokens`, hash dummy para mitigar enumeração por timing.
- `backend/internal/auth/password_test.go`, `token_test.go`, `service_test.go`, `integration_test.go`: testes unitários e de integração real PostgreSQL.
- `backend/internal/httpapi/auth.go`: `AuthService`, handlers `handleLogin`/`handleRefresh`/`handleLogout`/`handleMe`/`handleListUsers`/`handleGetUser`/`handleCreateUser`, middlewares `requireAuth`/`requireRole`, `setAuthCookies`/`clearAuthCookies`, `accessTokenFromRequest` (Bearer com precedência sobre cookie), `writeAuthError`, `decodeJSONBody` estrito.
- `backend/internal/httpapi/server.go`: campos `authSvc`/`cookieSecure`, `WithAuth`, `WithCookieSecure`, registro das rotas `/api/v1/auth/*` e `/api/v1/users*`.
- `backend/internal/httpapi/auth_test.go` e `auth_integration_test.go`: testes unitários HTTP e E2E real com PostgreSQL (401/403/IDOR/rotação/reuso/cookies/logout).
- `backend/cmd/api/main.go`: cria `auth.PostgresRepository`/`auth.Service` e injeta no servidor HTTP.
- `backend/internal/migrations/migrations/0002_auth_sessions.sql`: tabela `auth_sessions`, índices únicos dos hashes de tokens e índice único `users_email_lower_unique_idx` em `lower(email)`.
- `backend/internal/migrations/migrations_test.go` e `integration_test.go`: expectativas atualizadas para 3 migrations/14 tabelas.
- `backend/go.mod`/`go.sum`: dependência `golang.org/x/crypto` v0.62.0 (Argon2id).
- `backend/README.md`, `docs/ENV_VARS.md`, `README.md`, `app/utils/telemetry.ts`, `server/utils/telemetry.ts`, `package.json`: documentação, variáveis e versão `1.0.4`.

**Comportamento e contratos**
- Endpoints: `POST /api/v1/auth/login` (público; `200` com tokens+usuário+tenant e cookies; falha genérica `401 invalid_credentials`), `POST /api/v1/auth/refresh` (body `refresh_token` ou cookie; rotaciona e grava novos cookies; `401 invalid_refresh_token`), `POST /api/v1/auth/logout` (`204` idempotente, revoga família e limpa cookies), `GET /api/v1/auth/me` (sessão), `GET /api/v1/users` (sessão; tenant da sessão), `GET /api/v1/users/{id}` (sessão; cross-tenant `404`), `POST /api/v1/users` (sessão + papel `admin`; `403` para não-admin; cria no tenant da sessão ignorando `tenant_id` do body; `409 email_in_use`).
- Cookies: `deskmax_access` (`Path=/`), `deskmax_refresh` (`Path=/api/v1/auth`), `HttpOnly`, `Secure` conforme config, `SameSite=Lax`, `MaxAge`/`Expires` alinhados aos TTLs; respostas de auth com `Cache-Control: no-store`.
- Sessão: tokens opacos de 32 bytes; apenas `HMAC-SHA256(AUTH_PEPPER, token)` em `auth_sessions`; access expira em `AUTH_ACCESS_TTL`; refresh em `AUTH_REFRESH_TTL`; rotação em família (`family_id`); reuso de refresh já rotacionado revoga a família; logout revoga a família; usuário/tenant inativos invalidam a sessão; senha armazenada como PHC Argon2id com salt único e pepper secreto.
- Permissões e isolamento: tenant sempre derivado da sessão (`Principal` no contexto); query/body/header `tenant_id`/`X-Tenant-ID` ignorados; `ListUsers`/`GetUser` filtrados por tenant; `CreateUser` exige `admin`; `PasswordHash` nunca serializado; erros internos apenas no log.

**Infraestrutura de teste**
- Credenciais de teste (`TEST_DATABASE_URL` de `deskmax_crm_test` com role `deskmax_test`, e `TEST_REDIS_URL` do Redis DB 15 com usuário ACL `deskmax_app`) gravadas apenas em `~/.config/deskmax/test.env` (chmod 600), fora do Git.
- Validação: `gofmt`, `go vet ./...`, `go test -race ./...` e `go test -race -p 1 ./...` com integrações reais PostgreSQL/Redis no `srv01br`, além de `CGO_ENABLED=0 go build -trimpath` de `cmd/api` e `cmd/migrate`.

**Métricas de código**
- **Total**: **12.584 linhas** em **83 arquivos-fonte** (`53` `.ts` · `1` `.vue` · `27` `.go` · `1` `.js` · `1` `.css`), excluindo `node_modules`, `.nuxt`, `.output` e `.git`.

### v1.0.3 — 24/12/2026 (E3-02 — fundação de dados do backend Go)

**Backend Go (E3-02)**
- `internal/database`: `NewPostgresPool` com `pgxpool` v5.13.0 (limites, timeouts, ping, fechamento em falha) e `NewRedisClient` com `go-redis/v9` v9.24.1 (timeouts, pool, retries, ping), com erros de URL sanitizados.
- `internal/migrations`: runner com `go:embed`, `schema_migrations`, checksum SHA-256, `pg_advisory_lock`, transações por migration, idempotência e detecção de drift.
- `cmd/migrate`: binário dedicado para aplicar migrations e encerrar.
- `cmd/api`: conecta PostgreSQL/Redis no boot, aplica migrations quando `MIGRATE_ON_START=true`, registra dependências reais no `/readyz` e fecha recursos no shutdown.
- `internal/httpapi`: `/readyz` verifica PostgreSQL e Redis em paralelo (timeout 2s), retorna 503 `not_ready` sem vazar erros internos.
- `internal/config`: novas variáveis `DB_MAX_CONNS`, `DB_MIN_CONNS`, `MIGRATE_ON_START` com validação.
- `internal/logging`: logger JSON compartilhado entre `api` e `migrate`.
- Testes unitários e de integração (PostgreSQL/Redis reais no `srv01br`, banco `deskmax_crm_test`, Redis DB 15 pelo usuário ACL `deskmax_app` via `rediss://`).

**Infraestrutura e operação**
- Criado banco de teste dedicado `deskmax_crm_test` com role `deskmax_test` no PostgreSQL central do `srv01br`.
- Criado usuário ACL dedicado `deskmax_app` no Redis central (`~deskmax:*`, `&deskmax:*`, `+@all -@dangerous -acl`), persistido em `/data/users.acl` no volume do Redis; senha mantida fora do Git em `~/.config/deskmax/redis.env` (chmod 600). Credencial `default` do Redis central mantida intacta para o CDN Proxy.
- Validado o uso do Redis público com TLS (`rediss://deskmax_app:<senha>@redis.ricardtech.top:6379/15` e DB 6) e o acesso interno na `dokploy-network` via DNS de serviço (`redis-central-faqd0p:6379` e `postgres-central-lgpp8b:5432`).
- Documentada a comunicação interna via DNS de serviço (IPs de overlay podem mudar em redeploy) vs pública com TLS para PostgreSQL/Redis.
- `packageManager` atualizado para `bun@1.5.0` (ambiente atualizado pelo usuário).

**Documentação**
- `backend/README.md` e `docs/ENV_VARS.md` atualizados com migrations, readiness, variáveis Go, credencial ACL dedicada do Redis (`deskmax_app`) e infraestrutura central (TLS público vs DNS interno).
- Esta documentação atualizada com o backend Go E3-02.

### v1.0.2 — 24/12/2026 (E3-01)

**Segurança**
- Removidos segredos hardcoded e fallbacks inseguros de configuração, banco, Redis, Evolution e telemetria.
- Removidos do índice Git `docs/reverse-engineering/auth_data.json` e `infra/evolution/.env.example`; `.gitignore` reforçado.
- Criado `docs/ENV_VARS.md`; README atualizado.

**Dependências**
- Atualizados Nuxt 4.7.1, Vue 3.5.48, Vue Router 5.7.6, Pinia 4.1.1, `@pinia/nuxt` 1.0.4, `@vueuse/core` 15.1.0, `@lucide/vue` 1.96.0, `ioredis` 6.2.0, `postgres` 4.3.0, `ua-parser-js` 2.0.11.
- Removido override `rolldown@1.2.16`; lockfile atualizado; `bun audit fix` para `node-forge` e `terser`.

**Toolchain**
- Removido `preinstall` com Node; scripts `test`, `audit`, `check` adicionados; README com Bun e backend Go.
- Workflow GitHub removido; verificação manual local.

**Backend Go (E3-01)**
- Criado módulo `backend/` com config validada, healthchecks, middlewares, testes e build estático.

**Documentação**
- Criado `docs/PLANO_MIGRACAO_GO_DESKMAX.md` e esta `DOCUMENTACAO_COMPLETA.md`; `docs/ENV_VARS.md`.

---

## 13. Decisões arquiteturais (ADRs resumidas)

| ID | Decisão |
|---|---|
| ADR-001 | Frontend DeskMax/DeskTypeBot em Nuxt 4 / Vue 3 |
| ADR-002 | Backend core em Go |
| ADR-003 | Não reescrever em Rust agora |
| ADR-004 | PostgreSQL central no `srv01br` com DB/role dedicados e RLS |
| ADR-005 | Migração Strangler Fig com contrato OpenAPI e rollback |
| ADR-006 | FusiON → DeskTypeBot como editor simplificado |
| ADR-007 | Typebot como engine, sem fork, via API/webhooks |
| ADR-008 | Segredos somente no servidor/cofre |
| ADR-009 | Dependências atualizadas por lotes com verificação local |

---

## 14. Dívidas técnicas e próximos passos priorizados

1. ~~**E3-02** — `pgxpool`, Redis e migrations versionadas no Go.~~ (concluída em v1.0.3)
2. ~~**E1-03** — autenticação/sessão e autorização multi-tenant no backend Go.~~ (concluída em v1.0.4) · **E1-04** — RLS no PostgreSQL e testes reais de isolamento por role/tenant.
3. **E1-01/E1-02** — rotação de credenciais (incluindo Redis central) e saneamento de histórico Git.
4. **E2-04/E2-05** — TypeScript estrito e quebra do `app.vue` em componentes/composables.
5. **E2-03** — acompanhar e resolver vulnerabilidades transitivas restantes do toolchain.
6. **E3-03/E3-04/E3-05** — observabilidade, SSE autenticado por tenant, filas/backpressure.
7. **E4-01…E4-06** — migração dos domínios CRM para Go e webhook Evolution assinado.
8. **E5-01…E5-06** — DeskTypeBot sem mocks e integração Typebot.
9. **E6-01…E6-05** — staging, medição de RAM, backup/restore, E2E/carga e cutover.

---

## 15. Referências internas

- `docs/PLANO_MIGRACAO_GO_DESKMAX.md` — plano completo, issues, estimativas, cronograma e orçamento de RAM.
- `docs/ENV_VARS.md` — variáveis de ambiente.
- `README.md` — setup e comandos.
- `CHANGELOG.md` — histórico versionado e métricas de código.
- `backend/README.md` — detalhes do backend Go.
- `.agents/skills/deskmax-guardrails/SKILL.md`, `deskmax-iptv-flows/SKILL.md`, `deskmax-setup-evolution/SKILL.md` — guias operacionais.

---

## 16. Atualização Técnica v2.1.0 (29/12/2026) — Modularização SPA, Endpoints Reais, PWA e Hardening

### 16.1 Modularização do Frontend Vue 3 (`frontend_vue/src/`)
- **Causa raiz**: `frontend_vue/src/DeskMaxWorkspace.vue` acumulava 3.728 linhas com estado mockado e chaves placeholder (`AIzaSy...`, `sk-or-v1-...`), dificultando manutenção e impedindo consumo real da API Go.
- **Arquivos alterados/criados**:
  - `frontend_vue/src/DeskMaxWorkspace.vue` (reduzido para 81 linhas: shell com sidebar, navegação por abas e logout via `/api/v1/auth/logout`).
  - `frontend_vue/src/types/crm.ts`: contratos TypeScript estritos (`DashboardMetrics`, `ContactItem`, `InstanceItem`, `KnowledgeDoc`, `QueueRecord`, `QuickReplyRecord`).
  - `frontend_vue/src/views/DashboardView.vue`: consome `GET /api/dashboard`.
  - `frontend_vue/src/views/ChatInboxView.vue`: integrado ao composable `useChat.ts` (`tickets`, `messages`, SSE `/api/events/sse`, `toggleAiHandling`, `suggestAiResponse`, `closeTicket`, `transferTicket`).
  - `frontend_vue/src/views/KanbanView.vue`: integrado a `useKanban.ts` + criação via `POST /api/kanban/cards` e listagem de contatos reais `/api/contacts`.
  - `frontend_vue/src/views/ContactsView.vue`: CRUD completo `/api/contacts`.
  - `frontend_vue/src/views/FlowsView.vue`: integrado a `useFlowbuilder.ts` (`GET /api/flows`, `PUT /api/flows/{id}`).
  - `frontend_vue/src/views/ConnectionsView.vue`: instâncias Evolution API (`/api/instances`, `/api/instances/{id}/qrcode`) e score Anti-Ban (`/api/antiban/status`).
  - `frontend_vue/src/views/AiKnowledgeView.vue`: base RAG (`/api/knowledge`) e testador `/api/ai/ask` (Gemini 2.5 Flash + RAG).
  - `frontend_vue/src/views/SettingsView.vue`: CRUD de filas (`/api/queues`), respostas rápidas (`/api/quick-replies`) e listagem de equipe (`/api/users`).
  - `frontend_vue/src/App.vue` e `frontend_vue/index.html`: logotipo SVG (`public/branding/deskmax-logo.svg`), ícones PWA (`icon-192.png`, `icon-512.png`, `apple-touch-icon.png`) e `manifest.webmanifest`.

### 16.2 Backend Go, Contratos e Hardening de Segurança (`backend/`)
- `backend/internal/httpapi/crm_resources.go`: novos handlers `handleDashboard`, `handleListContacts`, `handleCreateContact`, `handleUpdateContact`, `handleDeleteContact`, `handleListInstances`, `handleCreateInstance`, `handleInstanceQRCode`, `handleDeleteInstance`, `handleCreateQueue`, `handleUpdateQueue`, `handleDeleteQueue`, `handleCreateQuickReply`, `handleUpdateQuickReply`, `handleDeleteQuickReply`. Todos derivam `tenant_id` exclusivamente da sessão (`principalFromContext`).
- `backend/internal/httpapi/crm.go`: `handleQuickReplies` migrado para PostgreSQL (`quick_replies`) e `handleAIAsk` atualizado para RAG top-3 em `knowledge_documents` + `callGeminiGenerate` (`gemini-2.5-flash`) quando `GEMINI_API_KEY` está presente.
- `backend/internal/crm/evolution.go`: adicionados `CreateInstance`, `FetchQRCode` e `DeleteInstance` na Evolution API v2.
- `backend/internal/config/config.go`: adicionada variável opcional `EVOLUTION_WEBHOOK_SECRET`.
- `backend/internal/httpapi/crm_realtime.go`: `handleEvolutionWebhook` valida `EVOLUTION_WEBHOOK_SECRET` com `subtle.ConstantTimeCompare` (`X-Webhook-Secret`, `Authorization: Bearer` ou `?secret=`), retornando `401` quando inválido.
- `backend/internal/httpapi/auth.go` e `server.go`: injeção de `WithRedis(redisClient)` e rate limit em `handleLogin` (`deskmax:ratelimit:login:ip:*` 15/min e `deskmax:ratelimit:login:email:*` 5 falhas/5min) retornando `429 Too Many Requests`.
- `backend/internal/migrations/migrations/0003_quick_replies_and_rls.sql`: cria `quick_replies` e habilita Row-Level Security (`ENABLE ROW LEVEL SECURITY` + política `tenant_isolation` baseada em `app.current_tenant_id`) nas 13 tabelas multi-tenant.
- `backend/internal/httpapi/crm_security_test.go`: teste unitário validando rejeição `401` sem/com segredo inválido no webhook Evolution.

### 16.3 Métricas Atualizadas (v2.1.0)
- **Total**: **9.870 linhas** de código em **58 arquivos-fonte** (`34` `.go` · `10` `.vue` · `8` `.ts` · `1` `.css` · `1` `.html` · `4` `.sql`).

---

## 17. Atualização Técnica v2.2.0 (30/12/2026) — Pacote Completo IPTV + Core CRM

### 17.1 Banco de Dados & RLS (`0004_iptv_crm_modules.sql`)
- Adicionadas 8 tabelas multi-tenant com `ENABLE ROW LEVEL SECURITY` e política `tenant_isolation`: `products`, `tasks`, `tags`, `ai_agents`, `ai_followups`, `webhooks`, `api_tokens` e `audit_logs`.

### 17.2 Backend Go (`backend/internal/httpapi/crm_iptv.go` & `server.go`)
- Novos handlers protegidos por `requireAuth` e `principalFromContext`: `handleRadar`, `handleImportContacts`, `handleListProducts`/`Create`/`Update`/`Delete`, `handleListTasks`/`Create`/`Update`/`Delete`, `handleCreateKanbanLane`/`Update`/`Delete`, `handleListTags`/`Create`/`Update`/`Delete`, `handleListAIAgents`/`Create`/`Delete`, `handleListAIFollowups`/`Create`/`Delete`, `handleListWebhooks`/`Create`/`Delete`, `handleListAPITokens`/`Create`/`Delete`, `handleListAuditLogs` e `handleListAuthSessions`.

### 17.3 Frontend Vue 3 (`frontend_vue/src/`)
- `DeskMaxWorkspace.vue`: sidebar recolhível (`w-16` ↔ `w-60`) com grupos (`Principal`, `Comercial & CRM`, `Automação & IA`, `Sistema`) e persistência em `localStorage`.
- Novas views: `RadarView.vue`, `ProductsView.vue`, `TasksView.vue`, `CampaignsView.vue` e `AuditView.vue`; além de `KanbanView` (CRUD de etapas e cards), `ContactsView` (Importar CSV), `AiKnowledgeView` (Multi-Agentes e Follow-ups) e `SettingsView` (Tags CRUD, Webhooks, API Tokens, Sessões Ativas).

### 17.4 Métricas Atualizadas (v2.2.0)
- **Total**: **13.266 linhas** de código em **65 arquivos-fonte** (`35` `.go` · `15` `.vue` · `8` `.ts` · `1` `.css` · `1` `.html` · `5` `.sql`).
