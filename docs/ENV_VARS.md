# Variáveis de ambiente — DeskMax CRM

Copie os valores abaixo para um arquivo `.env` local (ignorado pelo Git) e gere segredos reais com `openssl rand -base64 32`. Nunca commite o `.env` nem valores reais em exemplos, documentação ou código.

```dotenv
# Banco de dados central (PostgreSQL no srv01br)
DATABASE_URL=postgresql://deskmax_app:change-me@127.0.0.1:5432/deskmax_crm

# Redis central (usuário ACL dedicado deskmax_app; namespace deskmax:* / DB 6)
REDIS_URL=rediss://deskmax_app:change-me@redis.ricardtech.top:6379/6

# Evolution API
EVOLUTION_API_URL=https://evolution.example.com
EVOLUTION_API_KEY=change-me

# Segredo compartilhado para validação de webhook (a implementar no backend Go)
EVOLUTION_WEBHOOK_SECRET=change-me

# Telemetria Aptabase (servidor)
APTABASE_APP_KEY=change-me
APTABASE_HOST=https://telemetry.example.com

# Telemetria Aptabase (cliente/público — a app key do Aptabase é pública por design)
NUXT_PUBLIC_APTABASE_APP_KEY=change-me
NUXT_PUBLIC_APTABASE_HOST=https://telemetry.example.com

# Provedores de IA (usados somente no servidor; nunca expor no frontend)
OPENROUTER_API_KEY=change-me
GEMINI_API_KEY=change-me
```

### Variáveis exclusivas do backend Go (`backend/`)

```dotenv
APP_ENV=development
HTTP_ADDR=:8080
LOG_LEVEL=info
SHUTDOWN_TIMEOUT=10s
DB_MAX_CONNS=10
DB_MIN_CONNS=1
MIGRATE_ON_START=false

# Autenticação/sessão (AUTH_PEPPER é obrigatória, mínimo 32 bytes; gere com openssl rand -base64 48)
AUTH_PEPPER=change-me-com-no-minimo-32-bytes-aleatorios
AUTH_ACCESS_TTL=15m
AUTH_REFRESH_TTL=720h
# true em produção/TLS; use false somente em desenvolvimento HTTP local
AUTH_COOKIE_SECURE=true
```

- Fora do `srv01br`: use `pg.ricardtech.top:5432` e `rediss://deskmax_app:<senha>@redis.ricardtech.top:6379` (o Redis público exige TLS).
- No `srv01br` (rede `dokploy-network`): use o DNS de serviço (IPs de overlay mudam em redeploy) — PostgreSQL `postgres-central-lgpp8b:5432` e Redis `redis-central-faqd0p:6379` (`redis://deskmax_app:<senha>@redis-central-faqd0p:6379`).
- **Credencial Redis dedicada:** usuário ACL `deskmax_app` com permissão apenas em `~deskmax:*` / `&deskmax:*` e `+@all -@dangerous -acl`. A senha `default` do Redis central permanece a mesma para o CDN Proxy; não reutilize essa credencial no DeskMax. A senha do `deskmax_app` fica somente em arquivo local/cofre fora do Git (ex.: `~/.config/deskmax/redis.env`), e o ACL é persistido em `/data/users.acl` no Redis central.
- Banco de teste dedicado: `deskmax_crm_test` (role `deskmax_test`); utilize `TEST_DATABASE_URL`/`TEST_REDIS_URL` apenas em arquivo local/cofre (ex.: `~/.config/deskmax/test.env`, chmod 600; nunca versionar). O teste de integração também foi validado com `rediss://deskmax_app:...@redis.ricardtech.top:6379/15`. Rode os testes de integração com `-p 1` porque o teste de migrations recria o schema `public` do banco de teste.
- `MIGRATE_ON_START=true` aplica migrations no boot; o padrão `false` exige `cmd/migrate` (ou a flag) em deploy controlado.
- `AUTH_PEPPER` é obrigatória no boot do backend Go (mínimo 32 bytes, sem valor padrão). Ela deriva via HMAC-SHA256 o segredo das senhas (junto com salt único Argon2id) e o hash dos tokens opacos; nunca a versione nem a registre em log. Trocar o pepper invalida senhas e sessões existentes.
- `AUTH_ACCESS_TTL` (padrão `15m`) e `AUTH_REFRESH_TTL` (padrão `720h`, obrigatoriamente maior que o access TTL) controlam a expiração dos tokens opacos/cookies.
- `AUTH_COOKIE_SECURE` (padrão `true`) define o atributo `Secure` dos cookies `deskmax_access`/`deskmax_refresh`; mantenha `true` em produção e use `false` apenas em dev HTTP local.

## Regras

- Variáveis obrigatórias em runtime: `DATABASE_URL`, `REDIS_URL`, `AUTH_PEPPER`, `EVOLUTION_API_KEY` (no backend Go, `EVOLUTION_API_KEY` será exigida quando o domínio de webhook for migrado).
- Telemetria fica desabilitada quando `APTABASE_APP_KEY` / `NUXT_PUBLIC_APTABASE_APP_KEY` não são configuradas.
- Provedores de IA e integrações são chamados apenas pelo servidor.
- Arquivos `infra/evolution/.env*` locais estão ignorados e não devem ser versionados.
