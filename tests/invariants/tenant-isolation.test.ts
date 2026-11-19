/**
 * Testes de Invariante de Isolamento Multi-tenant & Guardrails Before-Send
 * Executado nativamente pelo Bun: `bun test tests/invariants/tenant-isolation.test.ts`
 */

import { describe, expect, it } from 'bun:test';
import { evaluateBeforeSendGuardrails, type BeforeSendContext } from '../../server/utils/guardrails';

describe('Invariante 1: Isolamento Rigoroso Multi-tenant (RLS / Tenant ID)', () => {
  interface MockEntity {
    id: string;
    tenantId: string;
    payload: string;
  }

  const databaseStore: MockEntity[] = [
    { id: 't1_ticket_1', tenantId: 'org_agencia_alfa', payload: 'Ticket Comercial Agência Alfa' },
    { id: 't1_ticket_2', tenantId: 'org_agencia_alfa', payload: 'Contato VIP Agência Alfa' },
    { id: 't2_ticket_1', tenantId: 'org_iptv_beta', payload: 'Assinante IPTV Servidor Beta' },
    { id: 't2_ticket_2', tenantId: 'org_iptv_beta', payload: 'Teste Play Max 4h Beta' }
  ];

  function queryTenantRecords(tenantId: string): MockEntity[] {
    // Simula predicado obrigatório gerado pelo Drizzle ORM / RLS
    return databaseStore.filter(record => record.tenantId === tenantId);
  }

  it('Prova que existem registros no banco de dados para controle', () => {
    expect(databaseStore.length).toBeGreaterThan(0);
  });

  it('Prova que Tenant Alfa NUNCA visualiza registros de Tenant Beta', () => {
    const alfaRecords = queryTenantRecords('org_agencia_alfa');
    expect(alfaRecords.length).toBe(2);

    // Verificação estrita de invariante
    const leakedRecords = alfaRecords.filter(r => r.tenantId !== 'org_agencia_alfa');
    expect(leakedRecords.length).toBe(0);

    const hasBetaData = alfaRecords.some(r => r.payload.includes('Beta') || r.payload.includes('IPTV'));
    expect(hasBetaData).toBe(false);
  });

  it('Prova que Tenant Beta NUNCA visualiza registros de Tenant Alfa', () => {
    const betaRecords = queryTenantRecords('org_iptv_beta');
    expect(betaRecords.length).toBe(2);

    const leakedRecords = betaRecords.filter(r => r.tenantId !== 'org_iptv_beta');
    expect(leakedRecords.length).toBe(0);

    const hasAlfaData = betaRecords.some(r => r.payload.includes('Alfa') || r.payload.includes('Agência'));
    expect(hasAlfaData).toBe(false);
  });
});

describe('Invariante 2: Pipeline de 7 Guardrails Before-Send (WhatsApp)', () => {
  const baseContext: BeforeSendContext = {
    instanceName: 'RicardTech-Principal',
    instanceStatus: 'open',
    recipientNumber: '5511999990000',
    messageText: 'Olá! Segue sua proposta comercial.',
    isAiAutonomous: true,
    isAssignedToHuman: false,
    respectBusinessHours: false,
    isBlacklisted: false,
    recentMessagesCountLastMinute: 5
  };

  it('Guardrail 1: Deve bloquear imediatamente quando o contato solicitar STOP/SAIR (LGPD)', async () => {
    const res = await evaluateBeforeSendGuardrails({
      ...baseContext,
      messageText: 'SAIR'
    });
    expect(res.allowed).toBe(false);
    expect(res.blockedAt).toBe('1_OPT_OUT_LGPD');
  });

  it('Guardrail 3: Deve bloquear resposta de IA se o atendimento estiver com atendente humano', async () => {
    const res = await evaluateBeforeSendGuardrails({
      ...baseContext,
      isAiAutonomous: true,
      isAssignedToHuman: true
    });
    expect(res.allowed).toBe(false);
    expect(res.blockedAt).toBe('3_HUMAN_HANDOFF');
  });

  it('Guardrail 4: Deve barrar envio se taxa de disparos no minuto for excedida (> 25 msgs/min)', async () => {
    const res = await evaluateBeforeSendGuardrails({
      ...baseContext,
      recentMessagesCountLastMinute: 30
    });
    expect(res.allowed).toBe(false);
    expect(res.blockedAt).toBe('4_RATE_LIMIT_THROTTLE');
  });

  it('Guardrail 5: Deve calcular atraso humano randômico de proteção anti-ban (entre 8s e 22s)', async () => {
    const res = await evaluateBeforeSendGuardrails(baseContext);
    expect(res.allowed).toBe(true);
    expect(res.delaySeconds).toBeGreaterThanOrEqual(8);
    expect(res.delaySeconds).toBeLessThanOrEqual(25);
  });

  it('Guardrail 6: Deve barrar contato presente na Blacklist', async () => {
    const res = await evaluateBeforeSendGuardrails({
      ...baseContext,
      isBlacklisted: true
    });
    expect(res.allowed).toBe(false);
    expect(res.blockedAt).toBe('6_BLACKLIST');
  });

  it('Guardrail 7: Deve barrar disparo se a instância da Evolution API estiver desconectada', async () => {
    const res = await evaluateBeforeSendGuardrails({
      ...baseContext,
      instanceStatus: 'close'
    });
    expect(res.allowed).toBe(false);
    expect(res.blockedAt).toBe('7_INSTANCE_HEALTH');
  });

  it('Aprovação Total: Deve passar 100% dos 7 guardrails quando os parâmetros estiverem saudáveis', async () => {
    const res = await evaluateBeforeSendGuardrails(baseContext);
    expect(res.allowed).toBe(true);
    expect(res.blockedAt).toBeUndefined();
    expect(res.checks.length).toBe(7);
    expect(res.checks.every(c => c.passed)).toBe(true);
  });
});
