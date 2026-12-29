# Plano de Integração e Migração — DeskMax CRM → Go, DeskTypeBot e Typebot

**Versão:** 1.0  
**Data:** 23/12/2026  
**Status:** Planejamento aprovado para execução incremental  
**Escopo:** DeskMax-CRM (backend Go, frontend Nuxt/Vue 3, atualização de dependências) + FusiON → DeskTypeBot + integração com Typebot self-hosted no `srv01br`  
**Premissa:** Projeto em desenvolvimento, ainda sem produção e sem migração de dados reais. Toda mudança será incremental, reversível e com gates de qualidade/segurança.

---

## 1. Sumário executivo

Este plano consolida a direção técnica acordada:

1. **Frontend permanece Nuxt 4 / Vue 3** — peso baixo em produção, boa produtividade e menor risco de quebra de dependências.
2. **Backend do DeskMax CRM será migrado para Go** — concentra autenticação, multi-tenant, APIs, webhooks, SSE, filas, IA/RAG e processamento de mensagens, onde está o maior consumo sob carga.
3. **PostgreSQL permanece centralizado no `srv01br`**, com banco/usuário dedicados, menor privilégio e RLS por tenant.
4. **FusiON será renomeado para DeskTypeBot**, perderá todos os mocks e evoluirá para um editor visual simplificado de orquestração de agentes, integrado ao DeskMax e falando com o Typebot.
5. **Typebot será a engine conversacional**, self-hosted, sem fork, integrado via API/webhooks.
6. **Dependências do frontend e ferramentas serão atualizadas para Latest de forma controlada**, priorizando correções de segurança, com lockfile, auditoria e testes em cada lote.
7. **Nada de big bang:** a migração usa o padrão Strangler Fig (novo backend Go assume rotas por domínio, com fallback e rollback).

### Resultado esperado

- Backend Go com consumo previsível de RAM e concorrência adequada para picos de webhook/SSE/mensagens.
- Zero segredos em código, frontend ou repositório.
- Typebot rodando com limites de memória e banco/Redis isolados logicamente.
- DeskTypeBot funcional, autenticado, persistente e integrável ao Typebot.
- Fluxo local de verificação com segurança, testes e atualização contínua de dependências.

---

## 2. Diagnóstico atual

### 2.1 DeskMax-CRM

**Stack atual:** Nuxt 4.6.4, Vue 3.5.45, Pinia, Drizzle ORM + PostgreSQL, Redis (`ioredis`), Evolution API, SSE, RAG/IA, Tailwind CSS 4, Bun 1.4.4.

**Pontos fortes:**
- Base de produto real: CRM omnichannel, tickets, contatos, filas, Kanban, flows, campanhas, knowledge base, guardrails anti-ban, SSE e IA/RAG.
- ~8 mil linhas em 56 arquivos-fonte; tamanho ainda administrável para migração incremental.
- Uso de Bun e lockfile único.
- Alguns utilitários de segurança já existem (guardrails before-send, detecção de dispositivo, telemetria).

**Problemas críticos encontrados:**
- Credenciais/segredos com fallback hardcoded em configuração e conexão de banco.
- `docs/reverse-engineering/auth_data.json` versionado no Git.
- Ausência de middleware de autenticação/autorização nas rotas de API.
- Endpoints aceitam `tenantId` vindo da query string; SSE sem auth pode transmitir eventos de todos os tenants.
- Webhook da Evolution API sem validação de assinatura/segredo.
- Teste de isolamento multi-tenant é simulado em memória, não contra PostgreSQL real/RLS.
- `app/app.vue` com ~3.711 linhas e vários `any`.
- Sem scripts de `lint`, `typecheck`, `test` ou verificação local no `package.json`.
- `preinstall` usa `node -e`, contrariando o padrão Bun do workspace.
- README com instruções npm/pnpm/yarn além de Bun.

### 2.2 FusiON → DeskTypeBot

**Estado atual:** protótipo visual em React 18 / Vite 5 / Tailwind 3 / shadcn, sem Git, sem `node_modules`, com `package-lock.json` e `bun.lockb` conflitantes.

**Pontos fortes:**
- Editor visual enxuto e fácil para usuário leigo: canvas `@xyflow/react`, sidebar, painel de propriedades, topbar, templates e execução visual.
- Componentes principais somam ~2,5 mil linhas; store Zustand com ~850 linhas.

**Mocks e bloqueios para produção:**
- `AuthContext`: admin fixo, token literal, `signUp` = `signIn`, `signOut` mantém admin.
- `src/integrations/supabase/client.ts`: stub que retorna vazio e não persiste.
- Workflows, agentes, favoritos e configurações em `localStorage`.
- Chaves de IA em `localStorage`, com chamadas diretas do browser aos provedores e log de fragmento da chave.
- Migration `4. headlines_agent.sql` com placeholder `SEU_USER_ID_AQUI`.
- TypeScript sem `strict`, sem testes e sem scripts de verificação.
- README com placeholder e funcionalidades aspiracionais.

**Decisão:** manter o conceito/UX do editor, mas reimplementá-lo como módulo do frontend Nuxt/Vue 3 (ou aplicação Vue dedicada alinhada ao DeskTypeBot), removendo mocks e centralizando execução/persistência no backend Go.

### 2.3 Typebot

**Componentes oficiais self-hosted:**
- `typebot-builder` (Next.js) — edição de fluxos.
- `typebot-viewer` (Next.js) — execução/visualização dos bots.
- PostgreSQL.
- Redis.
- Opcional: MinIO/S3 para arquivos e SMTP para e-mails.

**Consumo de RAM:** não existe versão “lite” oficial. A estimativa realista para o conjunto completo é ~1–1,5 GiB em produção, com recomendação de reservar 1,5–2 GiB para folga até medir em staging.

**Licença:** repositório atual indica Functional Source License / Fair Source. Revisar termos vigentes antes de uso comercial/revenda.

**Integração:** usar API oficial (`startChat`, webhooks, API de conversa) e avaliar na versão escolhida o suporte de API para criação/edição/publicação de fluxos. Não fazer fork do Typebot.

### 2.4 `srv01br` (medição em 23/12/2026)

| Métrica | Valor |
|---|---:|
| RAM total | 11 GiB |
| RAM usada | 3,9 GiB |
| RAM disponível | ~8,4 GiB |
| Swap total / usado | 4 GiB / ~2,9 GiB |
| `si`/`so` em repouso | ~0 (sem swap ativo) |
| PSI memória | 0,00 / 0,00 |
| CPU | 8 vCPUs, load ~0,2–0,5 |
| Disco | 60 GiB livres |
| Containers | ~40+ |

**Leitura:** o swap usado é histórico, não há pressão ativa no momento. Ainda assim, o servidor abriga muitos projetos; todo serviço novo deve nascer com limite de memória, healthcheck e monitoramento. Typebot será, provavelmente, o componente mais pesado da nova frente.

---

## 3. Decisões arquiteturais

| ID | Decisão | Justificativa |
|---|---|---|
| ADR-001 | Frontend DeskMax/DeskTypeBot em Nuxt 4 / Vue 3 | Baixo consumo, ecossistema padrão do workspace, produtividade e evolução de dependências gerenciável |
| ADR-002 | Backend core em Go | Concorrência, binário único, memória previsível, integração limpa com PostgreSQL/Redis e padronização com outras migrações do servidor |
| ADR-003 | Não usar Rust no DeskMax agora | Ganho marginal frente ao custo de entrega; Rust fica reservado a componentes com requisito extremo |
| ADR-004 | PostgreSQL central no `srv01br` | Fonte única da verdade, backups centralizados, banco/usuário/role dedicados por aplicação e RLS por tenant |
| ADR-005 | Migração Strangler Fig | Sem reescrita big bang; rotas migram por domínio com contrato, testes e rollback |
| ADR-006 | FusiON vira DeskTypeBot como editor simplificado | UX mais amigável para leigos; não duplicar o builder completo do Typebot |
| ADR-007 | Typebot como engine, sem fork | Atualizações de segurança e manutenção mais simples; integração via API/webhooks |
| ADR-008 | Segredos somente no servidor/cofre | Frontend é público e inspecionável; nada sensível em bundle, localStorage ou `runtimeConfig.public` |
| ADR-009 | Dependências atualizadas por lotes com verificação local | Latest com segurança, sem atualizações cegas; lockfile versionado e rollback simples |

---

## 4. Arquitetura alvo

```text
┌──────────────────────────────────────────────────────────────┐
│                     Nuxt 4 / Vue 3 (Frontend)                │
│  DeskMax CRM UI  +  DeskTypeBot Editor (simplificado)        │
│  Sessão via cookie HttpOnly/Secure/SameSite                  │
└─────────────────────────────┬────────────────────────────────┘
                              │ HTTPS / SSE
                              ▼
┌──────────────────────────────────────────────────────────────┐
│                      Backend Go (core)                       │
│                                                              │
│  HTTP API        Auth/Tenant/RLS      SSE/Event Hub          │
│  Webhook Evolution                    Rate Limit/Idempotência │
│  Worker Queue (Redis Streams)         IA/RAG/Guardrails      │
│  Typebot Client (API + Webhooks)      Audit/Telemetry        │
│  Static Frontend (opcional)                                   │
└───────────────┬──────────────────────────────┬───────────────┘
                │                              │
                ▼                              ▼
┌────────────────────────────┐   ┌─────────────────────────────┐
│ PostgreSQL Central srv01br │   │ Redis Central srv01br       │
│ - database/role DeskMax    │   │ - cache, rate limit, filas  │
│ - RLS por tenant           │   │ - namespace por aplicação   │
│ - backups + TLS            │   └─────────────────────────────┘
└────────────────────────────┘
                │
                ▼
┌──────────────────────────────────────────────────────────────┐
│                  Typebot self-hosted                         │
│  builder + viewer + Postgres (DB/role dedicado ou instância) │
│  + Redis (namespace/DB dedicado ou instância)                │
│  + S3/SMTP externos se possível                              │
└──────────────────────────────────────────────────────────────┘
                │
                ▼
┌──────────────────────────────────────────────────────────────┐
│ Evolution API → WhatsApp                                     │
└──────────────────────────────────────────────────────────────┘
```

### Fronteiras de domínio do backend Go

- `auth`: sessão, login, refresh, MFA futura, usuários, papéis.
- `tenants`: isolamento, planos, configurações, limites.
- `contacts`: contatos, tags, opt-out, blacklist.
- `tickets`: atendimento, fila, transferência, fechamento, toggle IA.
- `messages`: histórico, envio, status/ack, mídia, idempotência.
- `whatsapp`: instâncias, status, QR, health, webhook Evolution.
- `queues`: filas de atendimento e distribuição.
- `kanban`: lanes, cards, movimentação.
- `quick-replies` e `knowledge`: respostas rápidas e base de conhecimento.
- `flows` / `desktypebot`: workflows visuais, templates, publicação e integração Typebot.
- `ai`: RAG, guardrails, prompts, execução e custos.
- `events`: SSE, fan-out por tenant, presença.
- `telemetry`: eventos e erros (sem dados sensíveis).

---

## 5. Estratégia de migração

### 5.1 Princípios
1. **Segurança primeiro:** remover segredos e fechar brechas antes de qualquer exposição.
2. **Contrato primeiro:** OpenAPI versionado antes da implementação de cada domínio.
3. **Strangler Fig:** Nuxt/BFF atual permanece respondendo até a rota equivalente em Go estar validada.
4. **Feature flag por rota/domínio:** permite rollback sem redeploy completo.
5. **Banco único com migrações versionadas:** nunca `db:push` em ambientes compartilhados; somente migrations reproduzíveis.
6. **Dual-run controlado:** quando necessário, comparar respostas Go vs. rota antiga em shadow mode antes do cutover.
7. **Sem refatorar o legado além do necessário:** o backend Nuxt antigo entra em modo congelado, recebendo apenas correções de segurança.

### 5.2 Ordem de extração para Go
1. Healthcheck, configuração e observabilidade base.
2. Autenticação/sessão e middleware de tenant.
3. Webhook Evolution + fila/idempotência.
4. SSE/Event Hub.
5. Tickets/mensagens/contatos (fluxo crítico de atendimento).
6. Filas, usuários, respostas rápidas e knowledge.
7. Kanban e flows/DeskTypeBot.
8. IA/RAG/guardrails e integração Typebot.
9. Desligamento das rotas Nitro antigas.

### 5.3 Critério de cutover por domínio
Um domínio só migra quando:
- Contrato OpenAPI publicado e revisado.
- Testes unitários e de integração com PostgreSQL real/RLS passando.
- Teste de contrato comparando rota legada vs. Go.
- Teste de carga mínimo aprovado.
- Métricas de erro/latência dentro do SLO.
- Feature flag pronta para rollback.
- Checklist de segurança aprovado.

---

## 6. Atualização de dependências — segurança em primeiro lugar

### 6.1 Regras
- **Não atualizar tudo de uma vez.** Agrupar por risco: patches/segurança → minors → majors.
- Sempre executar via **Bun**: `bun install`, `bun add`, `bun update`, `bun run`.
- Nunca usar npm/npx/yarn/pnpm.
- Remover `node -e` do `preinstall`; validar uso de Bun sem depender de Node.
- Commitar `bun.lock` e usar `--frozen-lockfile` na instalação.
- Toda atualização passa por: lock diff, `bun audit`/OSV, `bun outdated`, typecheck, lint, testes, build e smoke test.
- Dependabot/Renovate com agrupamento semanal e revisão humana obrigatória para majors.
- Pinar versões exatas no `package.json` quando fizer sentido para reprodutibilidade.
- Remover dependências não usadas (ex.: `@aptabase/web` se telemetria for descontinuada/migrada; revisar antes).
- Nunca atualizar dependência do frontend para “resolver” vulnerabilidade de backend que será removido; congelar rota legada e priorizar Go.

### 6.2 Snapshot das versões (consultado em 23/12/2026)

| Pacote | Atual | Latest | Ação recomendada |
|---|---:|---:|---|
| `nuxt` | 4.6.4 | 4.7.1 | Atualizar em branch dedicada + testes E2E |
| `vue` | 3.5.45 | 3.5.48 | Patch de segurança/estabilidade |
| `vue-router` | 5.5.0 | 5.7.6 | Atualizar com testes de navegação |
| `pinia` | 4.1.0 | 4.1.1 | Patch seguro |
| `@pinia/nuxt` | 1.0.3 | 1.0.4 | Patch seguro |
| `@vueuse/core` | 15.0.0 | 15.1.0 | Minor; validar composables |
| `@lucide/vue` | 1.72.0 | 1.96.0 | Atualizar e validar ícones |
| `drizzle-orm` | 0.45.4 | 0.45.4 | Já está em Latest; manter |
| `drizzle-kit` | 0.31.11 | 0.31.11 | Já está em Latest; manter |
| `postgres` | 4.1.1 | 4.3.0 | Atualizar; ficará legado após Go |
| `ioredis` | 6.0.0 | 6.2.0 | Atualizar; ficará legado após Go |
| `tailwindcss` | 4.3.5 | 4.3.5 | Já está em Latest; manter |
| `@tailwindcss/vite` | 4.3.5 | 4.3.5 | Já está em Latest; manter |
| `@aptabase/web` | 0.5.0 | 0.5.0 | Revisar necessidade/privacidade |
| `@vue-flow/core` | 1.48.2 | 1.48.2 | Já está em Latest; reutilizar no editor DeskTypeBot |
| `ua-parser-js` | 2.0.10 | 2.0.11 | Patch de segurança/estabilidade |
| `@pinia/nuxt` / stack FusiON | React 18 / Vite 5 / Tailwind 3 / Zod 3 | stacks atuais muito mais novas | Migrar editor para Nuxt/Vue 3; não continuar React/Vite antigo |

> A tabela é um snapshot. Antes de cada lote, reexecutar a consulta e revisar advisories de segurança; versões podem avançar durante a execução.

### 6.3 Ordem dos lotes
1. **Lote A — Segurança imediata:** remover segredos, `node -e`, arquivos sensíveis do Git, ajustar `.gitignore`/`.dockerignore`, adicionar secret scan e audit no fluxo local.
2. **Lote B — Patches/minors seguros do frontend:** Vue, Pinia, Vue Router, VueUse, Lucide, UAParser, Nuxt 4.7.1.
3. **Lote C — Legado server-side:** `postgres` e `ioredis` somente até o desligamento do Nitro; não investir em refatoração pesada.
4. **Lote D — Ferramentas de qualidade:** Biome ou ESLint atual, Vitest, Playwright, Dependabot/Renovate, hooks de pre-commit.
5. **Lote E — DeskTypeBot:** reescrita do editor FusiON em Vue/Nuxt usando dependências atuais (Vue 3, Nuxt 4, Tailwind 4, `@vue-flow/core`, Zod atual, TypeScript estrito).
6. **Lote F — Go:** toolchain Go estável mais recente, `govulncheck`, `golangci-lint`, `staticcheck`, `go test -race`, atualização contínua de módulos via Renovate/Dependabot.

---

## 7. Segurança e conformidade

### 7.1 Gestão de segredos
- Proibido hardcode de senha, token, API key, secret de webhook, string de conexão ou chave JWT em qualquer arquivo versionado.
- Segredos de runtime em variáveis de ambiente injetadas pelo Dokploy/cofre; `.env.example` apenas com placeholders.
- Falhar o boot se variável obrigatória estiver ausente.
- Rotacionar imediatamente todas as credenciais que já estiveram expostas no código/histórico.
- Limpar histórico Git com `git filter-repo`/equivalente após rotação; validar com gitleaks/trufflehog.
- Nunca logar segredos, Authorization, cookies, payloads sensíveis ou número completo de cartão/documento.

### 7.2 Autenticação e autorização
- Senhas: Argon2id no backend Go (ou biblioteca consolidada equivalente), salt único, pepper em segredo de servidor.
- Sessão: cookie `HttpOnly`, `Secure`, `SameSite=Lax/Strict`; token opaco aleatório ou JWT curto + refresh com rotação.
- Refresh token armazenado como hash no banco; detecção de reuso e revogação.
- Tenant sempre derivado da sessão/contexto autenticado, nunca de query/body não confiável.
- RLS no PostgreSQL como segunda camada de defesa, além do filtro explícito no repositório Go.
- Testes obrigatórios de IDOR/BOLA: tenant A nunca lê/altera dados do tenant B.

### 7.3 Webhooks e integrações
- Evolution API e Typebot: validar assinatura/segredo compartilhado, timestamp e idempotência por ID de evento.
- Rejeitar instância desconhecida; nunca usar “tenant padrão” em produção.
- Rate limit por tenant/IP e proteção contra replay.
- Typebot: usar token de API somente no backend Go; nunca expor no browser.

### 7.4 Chaves de IA
- Chaves de provedores (OpenAI/Groq/OpenRouter/Gemini) armazenadas cifradas no servidor/cofre.
- Backend Go é o único que chama provedores de IA.
- Frontend recebe apenas resultados e metadados não sensíveis.
- Mascarar chaves na UI e nunca logar prefixo/sufixo completo.

### 7.5 Banco central no `srv01br`
- Criar database e role dedicados ao DeskMax e ao Typebot, sem superuser.
- Conexão por TLS/rede privada/túnel seguro; não expor PostgreSQL publicamente.
- Backups cifrados e testes periódicos de restore.
- Migrações versionadas e revisadas; proibir `db:push` em ambiente compartilhado.
- Monitorar conexões, locks, tamanho de tabelas e slow queries.

### 7.6 LGPD e dados
- Opt-out/STOP respeitado em todo canal (guardrail obrigatório).
- Minimização de dados em logs e telemetria.
- Política de retenção para mensagens e anexos.
- Trilha de auditoria para acessos administrativos e alterações de configuração.
- Definir encarregado/contato de privacidade e procedimento de atendimento a titulares.

---

## 8. Plano de issues com critérios de aceite e estimativas

**Unidade:** dias-dev (1 desenvolvedor sênior em tempo integral). Estimativas incluem testes, documentação e revisão. Não incluem provisão de servidor nem tempo de espera externo.

### Épico 0 — Governança, descoberta e decisões (5 dias-dev)

| ID | Issue | Prioridade | Est. | Critérios de aceite |
|---|---|---|---:|---|
| E0-01 | Criar ADRs e orçamento de memória do DeskMax/DeskTypeBot/Typebot | P0 | 2d | ADRs 001–009 registradas; orçamento por container definido; limites acordados para o `srv01br` |
| E0-02 | Congelar escopo do backend Nitro legado e inventariar rotas/domínios | P0 | 2d | Lista completa de endpoints atuais; classificação migrar/descartar; matriz de dependências e ordem de extração aprovada |
| E0-03 | Definir contrato OpenAPI inicial e convenções Go | P0 | 1d | OpenAPI base publicado; padrões de erro, paginação, auth, tenant e versionamento documentados |

### Épico 1 — Contenção de segurança (11 dias-dev)

| ID | Issue | Prioridade | Est. | Critérios de aceite |
|---|---|---|---:|---|
| E1-01 | Rotacionar credenciais expostas e remover segredos hardcoded | P0 | 2d | Nenhum segredo em código; boot falha sem env obrigatória; histórico Git saneado; secret scan local sem achados |
| E1-02 | Remover `docs/reverse-engineering/auth_data.json` e artefatos sensíveis do versionamento | P0 | 1d | Arquivo removido da árvore e histórico; `.gitignore`/`.dockerignore` atualizados; backup seguro fora do Git |
| E1-03 | Implementar autenticação/sessão e autorização multi-tenant no Go | P0 | 3d | Login/logout/refresh funcionam; tenant vem da sessão; testes 401/403/IDOR passando |
| E1-04 | Implementar RLS no PostgreSQL central e testes reais de isolamento | P0 | 3d | Policies RLS aplicadas; testes de integração com banco real provam que tenant A não acessa tenant B |
| E1-05 | Validar webhooks (Evolution/Typebot) e implementar idempotência | P0 | 2d | Payload sem assinatura/segredo rejeitado; evento duplicado não gera efeito duplicado; instância desconhecida rejeitada |

### Épico 2 — Dependências e qualidade do frontend (10 dias-dev)

| ID | Issue | Prioridade | Est. | Critérios de aceite |
|---|---|---|---:|---|
| E2-01 | Corrigir toolchain Bun e limpeza de scripts/configs | P1 | 1d | `preinstall` sem Node; somente Bun; README atualizado; `bun install --frozen-lockfile` funciona em ambiente limpo |
| E2-02 | Adicionar scripts locais de verificação (secret scan, audit, lint, typecheck, testes e build) | P1 | 2d | Scripts `bun run …` executam verificação completa manualmente; `bun audit`/OSV e secret scan locais; relatório de cobertura gerado |
| E2-03 | Atualizar Lote A/B de dependências do frontend para Latest seguro | P1 | 2d | Nuxt/Vue/Pinia/VueRouter/VueUse/Lucide/UAParser atualizados; build/testes/E2E passam; lockfile commitado |
| E2-04 | Ativar TypeScript estrito e eliminar `any` crítico no frontend | P1 | 2d | `strict: true`; erros de tipo tratados; `vue-tsc`/typecheck passando |
| E2-05 | Quebrar `app/app.vue` em componentes/composables | P1 | 3d | Nenhum componente acima do limite acordado; funcionalidades preservadas; testes de UI/smoke passando |

### Épico 3 — Backend Go: fundação (11 dias-dev)

| ID | Issue | Prioridade | Est. | Critérios de aceite |
|---|---|---|---:|---|
| E3-01 | Criar módulo Go, layout, configuração validada e healthchecks | P0 | 2d | `cmd/api`, `internal/...`; config por env validada; `/healthz` e `/readyz`; binário único compila com `CGO_ENABLED=0` se aplicável |
| E3-02 | Configurar `pgxpool`, Redis e migrations versionadas | P0 | 2d | Conexão TLS/credenciais via env; pool limitado; migrations aplicadas em banco de teste e produção sem `db:push` |
| E3-03 | Implementar observabilidade base (logs estruturados, métricas, tracing, pprof protegido) | P1 | 2d | Logs sem PII/segredos; métricas de HTTP/fila/DB; `pprof` restrito; dashboards/alertas mínimos |
| E3-04 | Implementar event hub/SSE autenticado e isolado por tenant | P0 | 3d | SSE exige sessão; evento só chega ao tenant correto; reconexão/heartbeat/cleanup testados |
| E3-05 | Implementar fila de mensagens e workers com backpressure | P0 | 2d | Redis Streams/fila equivalente; fila limitada; retry com backoff; dead-letter; teste de pico sem crescimento ilimitado de memória |

### Épico 4 — Backend Go: domínios do CRM (14 dias-dev)

| ID | Issue | Prioridade | Est. | Critérios de aceite |
|---|---|---|---:|---|
| E4-01 | Migrar contatos e tags + opt-out/blacklist | P0 | 3d | CRUD e busca por tenant; opt-out respeitado; testes de contrato vs. legado |
| E4-02 | Migrar tickets, mensagens, envio e fechamento/transferência | P0 | 4d | Fluxo completo receber→ticket→enviar→transferir→fechar; idempotência; guardrails before-send aplicados |
| E4-03 | Migrar webhook Evolution para Go | P0 | 2d | Assinatura/segredo validado; eventos de conexão/QR/mensagem persistidos; fila desacoplada |
| E4-04 | Migrar filas, usuários, quick replies e knowledge base | P1 | 2d | CRUDs funcionando via Go; contratos e testes de autorização por papel/tenant |
| E4-05 | Migrar Kanban e flows/DeskTypeBot (persistência) | P1 | 2d | Lanes/cards e workflows persistidos em PostgreSQL; API estável para o frontend Nuxt |
| E4-06 | Migrar IA/RAG/guardrails e proxy de provedores | P1 | 1d | Chaves somente no servidor; chamadas com timeout/retry; guardrails e RAG testados; custos/erros auditáveis |

### Épico 5 — DeskTypeBot (FusiON) e integração Typebot (14 dias-dev)

| ID | Issue | Prioridade | Est. | Critérios de aceite |
|---|---|---|---:|---|
| E5-01 | Renomear FusiON para DeskTypeBot e padronizar repositório/Bun/Git | P1 | 1d | Nome, pacotes, docs e variáveis renomeados; Git inicializado; apenas `bun.lock`; `.env.example` sem segredos |
| E5-02 | Remover mocks: auth fake, stub Supabase e persistência localStorage | P0 | 3d | Nenhum admin/token fixo; auth real via backend Go; workflows/agentes/configs persistidos no PostgreSQL |
| E5-03 | Portar editor visual simplificado para Nuxt/Vue 3 com TypeScript estrito | P1 | 3d | Canvas, sidebar, painel de propriedades, topbar e execução visual reimplementados em Vue/Nuxt; UX validada |
| E5-04 | Remover chaves de IA do browser e centralizar execução no Go | P0 | 2d | Zero API keys no localStorage/bundle; execução via backend com filas, timeout e auditoria |
| E5-05 | Integrar Typebot via API e webhooks com contrato versionado | P1 | 3d | `startChat`/webhook funcionando; validação de assinatura; mapeamento de variáveis; testes de contrato e rollback |
| E5-06 | Limpar migrations/placeholders e criar seeds reproduzíveis | P1 | 2d | Migrations aplicam do zero; sem `SEU_USER_ID_AQUI`; seeds idempotentes; README real |

### Épico 6 — Infraestrutura, operação e cutover (11 dias-dev)

| ID | Issue | Prioridade | Est. | Critérios de aceite |
|---|---|---|---:|---|
| E6-01 | Provisionar Go + Typebot em staging no `srv01br` com limites de memória | P0 | 2d | Containers com `MemoryLimit`; healthchecks; Postgres/Redis isolados logicamente; sem segredos em compose |
| E6-02 | Medir RAM/latência em carga realista e ajustar orçamento | P0 | 2d | Relatório de pico/ociosidade de Go, builder, viewer, Postgres e Redis; `GOMEMLIMIT` ajustado; alertas definidos |
| E6-03 | Implantar backup/restore e runbook de incidentes/rollback | P0 | 2d | Restore testado; RPO/RTO definidos; runbook de rollback por domínio validado |
| E6-04 | Executar testes E2E e de carga dos fluxos críticos | P0 | 3d | E2E: mensagem→ticket→IA/atendente→transferir→fechar; fluxo DeskTypeBot→Typebot→resultado; carga aprovada |
| E6-05 | Cutover gradual por domínio e desligamento do Nitro legado | P1 | 2d | Feature flags removidas após estabilidade; rotas antigas desligadas; monitoramento pós-cutover sem regressão |

### Resumo de esforço

| Épico | Dias-dev |
|---|---:|
| E0 — Governança | 5 |
| E1 — Segurança | 11 |
| E2 — Dependências/qualidade frontend | 10 |
| E3 — Fundação Go | 11 |
| E4 — Domínios CRM | 14 |
| E5 — DeskTypeBot + Typebot | 14 |
| E6 — Infra/cutover | 11 |
| **Total** | **76 dias-dev** |

**Cronograma indicativo:**
- **1 dev sênior:** ~15–16 semanas.
- **2 devs (1 Go + 1 frontend/QA):** ~8–9 semanas, com paralelismo entre E2/E5-frontend e E3/E4-backend.
- Caminho crítico: E0 → E1 → E3 → E4 → E6.

---

## 9. Orçamento de RAM e operação no `srv01br`

### 9.1 Limites iniciais sugeridos (ajustar após medição)

| Serviço | Limite inicial | Observação |
|---|---:|---|
| Backend Go DeskMax/DeskTypeBot | 256 MiB (soft 192 MiB) | `GOMEMLIMIT=200MiB`; medir pico |
| Typebot builder | 512–768 MiB | Componente mais pesado; limitar e monitorar |
| Typebot viewer | 256–512 MiB | Ajustar por tráfego |
| Typebot Postgres dedicado (se não compartilhar central) | 256–512 MiB | Preferir database/role no central se compatível |
| Typebot Redis dedicado (se não compartilhar central) | 128–256 MiB | Preferir namespace/DB no Redis central |
| Evolution API | 128–256 MiB | Já roda no servidor |
| Margem livre desejada | ≥ 2 GiB | Para picos, cache e atualizações |

### 9.2 Monitoramento obrigatório
- `vmstat 1 5` — acompanhar `si`/`so`; swap ativo sustentado é alerta.
- `/proc/pressure/memory` — `some`/`full` acima de 0 de forma recorrente.
- `docker stats` por container e alerta de consumo > 80% do limite.
- `free -h`, `df -h`, logs do OOM killer (`dmesg`/journal).
- Dashboard com RAM total/livre, swap livre, top 10 containers, latência HTTP, filas, erros 5xx, conexões Postgres.

### 9.3 Regras de capacidade
- Nenhum container novo sem limite de memória.
- Escalar verticalmente (RAM) é mais barato do que reescrever por ansiedade; reescrever para Go se justifica por arquitetura, padronização e concorrência, não apenas por MB economizados.
- Se o Typebot + Go empurrarem swap ativo/LAT de forma recorrente, decisão em ordem: (1) ajustar limites/cache; (2) compartilhar Postgres/Redis centrais com isolamento; (3) adicionar RAM ao servidor; (4) rever arquitetura do Typebot.

---

## 10. Testes e gates de qualidade

### Backend Go
- `go test ./...` e `go test -race ./...`.
- `govulncheck ./...`, `staticcheck ./...`, `golangci-lint run`.
- Testes de integração contra PostgreSQL real em container local.
- Testes de contrato OpenAPI e de autorização por tenant/papel.
- Testes de carga com k6 (webhook, SSE, envio, fila) e perfil `pprof`.

### Frontend Nuxt/Vue
- `bun run typecheck` (vue-tsc), lint, testes unitários (Vitest), E2E (Playwright).
- `bun audit`/OSV e secret scan no fluxo local manual.
- Smoke test de build de produção e navegação principal.

### Segurança
- Secret scanning (gitleaks/trufflehog) em pre-commit e scripts locais.
- SAST/dependency review em PRs.
- Checklist OWASP Top 10 para rotas novas.
- Testes explícitos de IDOR/BOLA, XSS, CSRF/CORS, rate limit e validação de payload.

### Definition of Done (por issue)
- Código revisado e mergeado com verificações locais passando.
- Testes automatizados cobrindo critério de aceite.
- Sem segredos/PII em logs ou repositório.
- Documentação/ADR atualizada quando aplicável.
- Observabilidade mínima (métrica/log/alerta) quando aplicável.
- Rollback/feature flag definido para mudanças de rota.

---

## 11. Riscos e mitigações

| Risco | Probabilidade | Impacto | Mitigação |
|---|---|---|---|
| Vazamento de segredos já presentes no histórico | Alta | Crítico | Rotacionar tudo, limpar histórico, secret scan, revisar acessos |
| Typebot consumir mais RAM que o previsto | Média | Alto | Staging com benchmark, limites de container, compartilhar Postgres/Redis se compatível, reservar margem |
| Regressão funcional durante migração Go | Média | Alto | Strangler, contract tests, feature flag, dual-run, rollback |
| Escopo do DeskTypeBot crescer e duplicar Typebot | Alta | Médio | Escopo fechado: editor simplificado + orquestração; builder avançado fica no Typebot |
| Atualizações Latest quebrarem Nuxt/Vue | Média | Médio | Lotes pequenos, lockfile, verificação local, E2E, rollback por PR |
| Migração do FusiON React para Vue atrasar | Média | Médio | Priorizar MVP do editor com mesmos fluxos essenciais; cortar features não usadas |
| Acoplamento ao schema legado | Média | Médio | Migrations versionadas, contrato de dados, testes de compatibilidade |
| Sobrecarga do `srv01br` | Baixa/Média | Alto | Orçamento de RAM, limites, monitoramento de swap/PSI, janela de deploy controlada |

---

## 12. Por onde começar — primeiros 10 dias úteis

### Dia 1–2
1. Aprovar ADRs e orçamento de memória.
2. Criar branch de trabalho e snapshot/backup do banco de desenvolvimento.
3. Rotacionar credenciais expostas e remover segredos hardcoded (E1-01, E1-02).

### Dia 3–4
4. Configurar scripts locais de verificação: secret scan, `bun audit`, lint, typecheck, testes e build (E2-01, E2-02).
5. Inventariar endpoints atuais e congelar rotas Nitro legadas (E0-02, E0-03).

### Dia 5–7
6. Iniciar esqueleto Go: config validada, healthchecks, observabilidade base (E3-01, E3-03 parcial).
7. Implementar auth/sessão + tenant middleware e testes 401/403/IDOR (E1-03).
8. Preparar database/role dedicados e migrations no PostgreSQL central (E1-04 parcial).

### Dia 8–10
9. Subir Typebot em staging no `srv01br` com limites e medir RAM real (E6-01, E6-02 parcial).
10. Atualizar Lote B de dependências do frontend em branch dedicada com testes (E2-03).
11. Iniciar remoção dos mocks do DeskTypeBot (E5-01, E5-02).

### Ordem de prioridade absoluta
1. **Segredos e auth/tenant** — sem isso nada vai para servidor.
2. **Dependências e verificação local** — base segura para evoluir.
3. **Fundação Go** — contratos, banco, fila, SSE.
4. **Domínios críticos do CRM** — tickets/mensagens/webhook Evolution.
5. **DeskTypeBot + Typebot** — integração completa com staging e carga.
6. **Cutover e desligamento do legado**.

---

## 13. Critérios de encerramento do plano

- [ ] Nenhum segredo em código, Git, frontend ou logs; credenciais rotacionadas.
- [ ] Autenticação/autorização e RLS validados com testes reais de tenant.
- [ ] Backend Go em produção cobrindo todos os domínios migrados.
- [ ] Frontend Nuxt/Vue 3 atualizado em Latest seguro, com verificação local e E2E passando.
- [ ] DeskTypeBot sem mocks, autenticado, persistido no PostgreSQL central e integrado ao Typebot.
- [ ] Typebot self-hosted com limites de memória, backup e monitoramento no `srv01br`.
- [ ] Testes de carga e E2E aprovados; runbook de rollback documentado.
- [ ] Rotas Nitro antigas desligadas e dependências legadas removidas.
- [ ] Dashboard de memória/latência/erros ativo e alertas configurados.

---

## 14. Referências internas analisadas

- `package.json`, `nuxt.config.ts`, `Dockerfile`
- `server/db/`, `server/api/`, `server/utils/`
- `app/app.vue`, `app/composables/`, `app/plugins/`
- `tests/invariants/tenant-isolation.test.ts`
- `docs/reverse-engineering/`
- `/home/alaxricard/Documentos/Projetos/FusiON/FusiON/` (código-fonte analisado)
- Métricas somente leitura do `srv01br` em 23/12/2026
- Documentação oficial do Typebot (self-hosting, Docker Compose e API)

---

> **Aviso:** este documento é um plano. Nenhuma alteração de código, servidor, banco ou credencial foi executada para produzi-lo.
