# DeskMax CRM (v2.2.0)

<!-- ricardtech-metrics:start -->
<p align="center">
  <a href="https://github.com/alaxricardsilva/ricardtech-metrics">
    <img src="https://raw.githubusercontent.com/alaxricardsilva/ricardtech-metrics/main/charts/deskmax-crm.svg" alt="Métricas do Repositório" />
  </a>
</p>
<!-- ricardtech-metrics:end -->

CRM multi-canal com automação de WhatsApp (Evolution API), Kanban, Fluxos, Base de Conhecimento e Telemetria integrada ao Aptabase (`alaxricard/deskmax-crm:v2.2.0`).

## Stack e runtime

- **Backend Nativo:** **Go 1.27.1** (`net/http`, `pgx/v5.14`, `go-redis/v9.24`, Argon2id multi-tenant, SSE e Webhook Evolution)
- **Frontend SPA:** **Vue 3** + **Vite 8** + **Tailwind CSS v4** + **@lucide/vue** (compilado com **Bun**)
- **Banco & Cache:** PostgreSQL Central (`srv01br`) + Redis Central
- **Deploy Docker:** `Dockerfile.go-vue` (`alaxricard/deskmax-crm:v2.2.0` / `:latest`, porta `8080`)

## Setup

1. Crie o `.env` local a partir do modelo em [`docs/ENV_VARS.md`](docs/ENV_VARS.md) e preencha as variáveis de ambiente (nunca commite o `.env`):

```bash
# crie .env com as variáveis documentadas em docs/ENV_VARS.md
```

2. Instale as dependências com Bun:

```bash
bun install --frozen-lockfile
```

## Desenvolvimento

```bash
bun run dev
```

Servidor local em `http://localhost:3000`.

## Testes e banco

```bash
# testes existentes
bun test

# invariantes de tenant/guardrails
bun run test:invariants

# verificação local completa (testes + build + audit crítico)
bun run check

# migrations (somente com DATABASE_URL configurada)
bun run db:generate
bun run db:migrate
```

> **Segurança:** não use `db:push` em ambiente compartilhado/produção. Use migrations versionadas e revisadas.

## Produção

```bash
bun run build
bun run preview
```

## Segurança

- Nunca coloque senhas, tokens, API keys ou segredos em código, frontend, `runtimeConfig.public`, `localStorage` ou logs.
- Variáveis obrigatórias são validadas em runtime; a aplicação falha com mensagem clara quando faltam.
- O arquivo `docs/reverse-engineering/auth_data.json` e outros artefatos sensíveis não devem ser versionados.
- Credenciais que já estiveram expostas no histórico Git devem ser rotacionadas e o histórico saneado.

## Backend Go (em migração)

O core está migrando para Go em [`backend/`](backend/README.md) (config validada por ambiente, healthchecks, PostgreSQL/Redis com migrations versionadas, autenticação/sessão e autorização multi-tenant com Argon2id e tokens opacos, e nas próximas etapas RLS e domínios do CRM). Consulte o [plano de migração](docs/PLANO_MIGRACAO_GO_DESKMAX.md).

```bash
cd backend
go test -race ./...
# integração real: carregue TEST_DATABASE_URL/TEST_REDIS_URL de arquivo seguro
# go test -race -p 1 ./...
CGO_ENABLED=0 go build -trimpath -o bin/deskmax-api ./cmd/api
```

## Plano de migração

Consulte [`docs/PLANO_MIGRACAO_GO_DESKMAX.md`](docs/PLANO_MIGRACAO_GO_DESKMAX.md) para o plano completo de migração do backend para Go, atualização de dependências, DeskTypeBot, Typebot e orçamento de RAM.
