---
name: "deskmax-guardrails"
description: "Pipeline de 7 verificações de segurança Before-Send para blindagem Anti-Ban e LGPD no DeskMax CRM"
---

# DeskMax CRM - Pipeline de Guardrails Before-Send

Este guia documenta o pipeline de 7 verificações sequenciais executadas obrigatoriamente antes de cada mensagem enviada à Evolution API v2.3.7.

## Ordem Fixa das 7 Verificações

1. **Opt-Out LGPD (`1_OPT_OUT_LGPD`):**
   - Checagem de palavras-chave: `SAIR`, `PARE`, `CANCELAR`, `PARAR`, `STOP`.
   - Se detectado, o contato é marcado com opt-out e nenhum disparo adicional é realizado.

2. **Janela de Horário Comercial (`2_BUSINESS_HOURS`):**
   - Campanhas e disparos ativos são restritos entre 08:00 e 20:00.
   - Respostas a mensagens iniciadas pelo próprio usuário (inbound) são permitidas 24/7.

3. **Handoff Humano (`3_HUMAN_HANDOFF`):**
   - Se o atendimento estiver sob responsabilidade de um atendente humano (`assignedToHuman === true`), as respostas autônomas da Brain.IA são suspensas para evitar conversas conflitantes.

4. **Throttle / Rate-Limit (`4_RATE_LIMIT_THROTTLE`):**
   - Monitoramento de até 25 mensagens por minuto por instância conectada.
   - Evita picos que ativem os filtros de spam da Meta.

5. **Jitter Humano Anti-Ban (`5_HUMAN_JITTER`):**
   - Atraso randômico entre 8 e 25 segundos antes do envio.
   - Emissão de evento de presença no WhatsApp (`composing` para texto, `recording` para áudio simulado).

6. **Lista Negra Administrativa (`6_BLACKLIST`):**
   - Bloqueio imediato de números cadastrados como inadimplentes recorrentes ou fraudulentos.

7. **Saúde da Instância WhatsApp (`7_INSTANCE_HEALTH`):**
   - Validação se a instância da Evolution API está com status `open`. Se estiver desconectada ou em QR Code, enfileira a mensagem sem causar erro 500.

## Como Executar os Testes de Invariante
```bash
bun test tests/invariants/tenant-isolation.test.ts
```
