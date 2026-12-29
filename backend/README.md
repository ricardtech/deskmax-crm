# DeskMax Backend (Go)

Backend/core do DeskMax CRM em Go. Substitui gradualmente as rotas Nitro do Nuxt (estratégia Strangler Fig).

## Layout

```text
backend/
├── cmd/
│   ├── api/                  # servidor HTTP (healthchecks, auth, middlewares, shutdown)
│   └── migrate/              # aplica as migrations SQL embutidas e encerra
├── internal/
│   ├── auth/                 # Argon2id+pepper, tokens opacos, sessões, RBAC e usuários
│   ├── config/               # carregamento e validação de variáveis de ambiente
│   ├── database/             # pool PostgreSQL (pgxpool) e cliente Redis (go-redis)
│   ├── httpapi/              # rotas, /healthz, /readyz, auth HTTP e middlewares
│   ├── logging/              # logger JSON estruturado (slog)
│   └── migrations/           # runner idempotente + SQL embutido via go:embed
└── go.mod / go.sum
```

## Configuração

Variáveis obrigatórias (sem valores padrão para segredos):

| Variável | Descrição | Default | Exemplo |
|---|---|---|---|
| `APP_ENV` | `development`, `staging` ou `production` | `development` | `production` |
| `HTTP_ADDR` | Endereço de escuta HTTP | `:8080` | `:8080` |
| `LOG_LEVEL` | `debug`, `info`, `warn` ou `error` | `info` | `info` |
| `DATABASE_URL` | PostgreSQL central (`postgres://` ou `postgresql://`) | — | `postgresql://deskmax_app:<senha>@pg.ricardtech.top:5432/deskmax_crm` |
| `REDIS_URL` | Redis central (`redis://` ou `rediss://`) | — | `rediss://deskmax_app:<senha>@redis.ricardtech.top:6379/6` (externo) |
| `AUTH_PEPPER` | Segredo de servidor (≥ 32 bytes) combinado via HMAC-SHA256 à senha antes do Argon2id e aos hashes dos tokens; sem default | — | gerar com `openssl rand -base64 48` (armazenar só no cofre/env) |
| `SHUTDOWN_TIMEOUT` | Timeout de shutdown gracioso | `10s` | `10s` |
| `DB_MAX_CONNS` | Máximo de conexões no pool PostgreSQL (1–50) | `10` | `10` |
| `DB_MIN_CONNS` | Mínimo de conexões no pool PostgreSQL (≤ máximo) | `1` | `1` |
| `MIGRATE_ON_START` | Aplica migrations pendentes no boot do `api` | `false` | `false` |
| `AUTH_ACCESS_TTL` | Validade do access token/sessão de acesso | `15m` | `15m` |
| `AUTH_REFRESH_TTL` | Validade do refresh token (deve ser > `AUTH_ACCESS_TTL`) | `720h` (30d) | `720h` |
| `AUTH_COOKIE_SECURE` | Atributo `Secure` dos cookies de sessão (`true` em produção/TLS) | `true` | `false` apenas em dev HTTP local |

O boot falha com mensagem clara se alguma variável obrigatória estiver ausente ou inválida. Erros de parsing de URL e de validação do `AUTH_PEPPER` não expõem o valor do segredo.

### Infraestrutura central (srv01br)

O PostgreSQL e o Redis são compartilhados no `srv01br` — não há banco local de desenvolvimento.

- **Fora do srv01br (dev local):** use `pg.ricardtech.top:5432` e `rediss://deskmax_app:<senha>@redis.ricardtech.top:6379` (o Redis público exige TLS; conexão sem TLS retorna HTTP 400).
- **Dentro do srv01br (containers no `dokploy-network`):** use o DNS de serviço (IPs de overlay mudam em redeploy) — PostgreSQL `postgres-central-lgpp8b:5432` e Redis `redis-central-faqd0p:6379` (`redis://deskmax_app:<senha>@redis-central-faqd0p:6379`), com menor latência e sem overhead de TLS.
- **Credencial Redis dedicada (ACL):** usuário `deskmax_app`, restrito ao namespace `~deskmax:*` e canais `&deskmax:*`, com `+@all -@dangerous -acl` (bloqueia `FLUSHALL`, `CONFIG`, `KEYS`, comandos `ACL`, etc.). O usuário `default` do Redis central foi mantido intacto (credencial usada pelo CDN Proxy — não rotacionar sem coordenação). O ACL é persistido em `/data/users.acl` no volume do Redis central; a senha do usuário dedicado fica apenas em arquivo local/cofre fora do Git (ex.: `~/.config/deskmax/redis.env`).
- **Banco de teste dedicado:** `deskmax_crm_test`, role `deskmax_test` (owner). Credenciais ficam apenas em arquivo local/cofre, nunca no Git.

## Migrations

As migrations SQL (`internal/migrations/migrations/*.sql`) são embutidas no binário via `go:embed`. As versões `0000`/`0001` espelham as migrations Drizzle do legado (`server/db/migrations/`); a `0002_auth_sessions.sql` adiciona a infraestrutura de autenticação do backend Go.

- Tabela de controle `schema_migrations` (`version`, `name`, `checksum`, `applied_at`).
- Checksum SHA-256 por arquivo: alteração manual de migration já aplicada bloqueia a execução.
- `pg_advisory_lock` dedicado serializa execuções concorrentes.
- Cada migration roda em transação própria; statements separados por `--> statement-breakpoint`.
- Execução idempotente: rodar novamente não reaplica migrations registradas.
- `0002_auth_sessions.sql` cria `auth_sessions` (sessões opacas com hashes de tokens, família de rotação, expiração e revogação) e o índice único `users_email_lower_unique_idx` em `lower(email)` para login global por e-mail.

```bash
# aplica no banco configurado em DATABASE_URL
go run ./cmd/migrate

# ou via binário
CGO_ENABLED=0 go build -trimpath -o bin/deskmax-migrate ./cmd/migrate
./bin/deskmax-migrate
```

## Autenticação, sessão e multi-tenant

- **Senhas:** Argon2id (`m=19456 KiB`, `t=2`, `p=1` — mínimo recomendado OWASP), salt único de 16 bytes e secret derivado por `HMAC-SHA256(AUTH_PEPPER, senha)` antes do Argon2. O hash PHC é armazenado em `users.password_hash`; o pepper nunca é persistido no banco. Hashes legados/dummy inválidos falham sem panic.
- **Tokens opacos:** 32 bytes aleatórios (`crypto/rand`) em base64url com prefixos `dma_` (access) e `dmr_` (refresh). Apenas `HMAC-SHA256(AUTH_PEPPER, token)` (hex 64) é salvo em `auth_sessions`; o token em claro só existe em trânsito/HTTP response.
- **Cookies:** `deskmax_access` (`Path=/`) e `deskmax_refresh` (`Path=/api/v1/auth`), ambos `HttpOnly`, `Secure` (configurável) e `SameSite=Lax`. Os endpoints também retornam o par de tokens em JSON (`token_type: Bearer`) para clientes de API.
- **Rotação e reuso:** cada refresh válido revoga a sessão anterior (`revoked_at`, `replaced_by_id`) e emite um novo par na mesma família (`family_id`) dentro de transação com `SELECT ... FOR UPDATE`. Reutilizar um refresh já rotacionado revoga toda a família (detecção de reuso) e retorna `401`.
- **Logout:** revoga toda a família da sessão (por access e/ou refresh token), limpa os cookies e é idempotente (`204`).
- **Tenant derivado da sessão:** `requireAuth` valida o access token e injeta o `Principal` (usuário + tenant + papel) no contexto. Rotas nunca leem `tenant_id` de query/body/header; qualquer tentativa de spoof é ignorada. Usuário ou tenant inativo invalidam a sessão imediatamente.
- **RBAC e IDOR:** `POST /api/v1/users` exige papel `admin` (`403` caso contrário). Consultas de usuários são sempre filtradas por `tenant_id` da sessão; ID de outro tenant retorna `404` sem revelar existência.
- **Papéis:** `admin`, `supervisor`, `agent`.
- **Provisionamento:** não há signup público; o primeiro admin deve ser inserido por seed/script administrativo (o `POST /api/v1/users` autenticado cria os demais usuários do tenant).

## Endpoints

### Operação

- `GET /healthz` — liveness: `200 {"status":"ok"}`.
- `GET /readyz` — readiness: verifica PostgreSQL e Redis em paralelo (timeout 2s).
  - Saudável: `200 {"status":"ready","checks":{"postgres":"ok","redis":"ok"}}`.
  - Falha: `503 {"status":"not_ready","checks":{"postgres":"ok","redis":"error"}}` (detalhes do erro só no log do servidor).

### Autenticação e usuários (`/api/v1`)

| Método | Rota | Auth | Descrição |
|---|---|---|---|
| `POST` | `/api/v1/auth/login` | pública | `{email,password}` → `200` com tokens, usuário e tenant; define cookies. Falha sempre genérica `401 invalid_credentials` |
| `POST` | `/api/v1/auth/refresh` | refresh (cookie ou body `{refresh_token}`) | Rotaciona o par, detecta reuso e revoga a família se necessário |
| `POST` | `/api/v1/auth/logout` | access/refresh (opcional) | Revoga família, limpa cookies; `204` idempotente |
| `GET` | `/api/v1/auth/me` | sessão | Retorna `{user,tenant}` da sessão |
| `GET` | `/api/v1/users` | sessão | Lista usuários do tenant da sessão |
| `GET` | `/api/v1/users/{id}` | sessão | Retorna usuário do mesmo tenant; outro tenant → `404` |
| `POST` | `/api/v1/users` | sessão + `admin` | Cria usuário no tenant da sessão (`tenant_id` do body é ignorado); valida nome/e-mail/senha/papel |

Formato de erro: `{"error":{"code":"...","message":"..."}}` (sem detalhes internos/segredo). Falhas internas são logadas apenas no servidor; respostas de autenticação usam `Cache-Control: no-store`. Access token aceito via `Authorization: Bearer <token>` (tem precedência) ou cookie `deskmax_access`.

## Desenvolvimento e verificação

```bash
cd backend

# formatação, vet e testes unitários (integração é ignorada sem TEST_*)
gofmt -l .
go vet ./...
go test -race ./...

# binários estáticos (CGO desabilitado)
CGO_ENABLED=0 go build -trimpath -o bin/deskmax-api ./cmd/api
CGO_ENABLED=0 go build -trimpath -o bin/deskmax-migrate ./cmd/migrate

# testes de integração contra o banco/Redis de teste no srv01br
# (use -p 1: os testes de migrations recriam o schema public do banco de teste)
set -a; . /caminho/seguro/test.env; set +a
go test -race -p 1 ./internal/auth ./internal/httpapi ./internal/migrations ./internal/database -v

# executar a API localmente (exemplo com valores fictícios)
DATABASE_URL='postgresql://deskmax_app:dev@127.0.0.1:5432/deskmax_crm' \
REDIS_URL='rediss://deskmax_app:dev@redis.ricardtech.top:6379/6' \
AUTH_PEPPER='exemplo-de-pepper-com-mais-de-32-bytes-ficticio' \
./bin/deskmax-api
```

> Toda verificação é manual e local — sem CI hospedada.
