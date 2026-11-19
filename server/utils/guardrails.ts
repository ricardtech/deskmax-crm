/**
 * Pipeline de Guardrails Before-Send do DeskMax CRM (Inspirado no padrão DeskcommCRM)
 * Executa 7 verificações rígidas e sequenciais antes de qualquer disparo de mensagem WhatsApp
 * para a Evolution API v2.3.7. Cada avaliação gera registro auditável e durável.
 */

import { isOptOutMessage, isWithinBusinessHours, calculateHumanJitter } from './antiban';
import { trackServerEvent } from './telemetry';

export type GuardrailStage =
  | '1_OPT_OUT_LGPD'
  | '2_BUSINESS_HOURS'
  | '3_HUMAN_HANDOFF'
  | '4_RATE_LIMIT_THROTTLE'
  | '5_HUMAN_JITTER'
  | '6_BLACKLIST'
  | '7_INSTANCE_HEALTH';

export interface GuardrailCheckItem {
  stage: GuardrailStage;
  name: string;
  passed: boolean;
  detail: string;
}

export interface GuardrailEvaluation {
  allowed: boolean;
  blockedAt?: GuardrailStage;
  reason?: string;
  evaluatedAt: string;
  delaySeconds: number;
  checks: GuardrailCheckItem[];
}

export interface BeforeSendContext {
  instanceName: string;
  instanceStatus: 'open' | 'close' | 'connecting' | 'qrcode';
  recipientNumber: string;
  messageText: string;
  isAiAutonomous: boolean;
  isAssignedToHuman: boolean;
  respectBusinessHours?: boolean;
  isBlacklisted?: boolean;
  recentMessagesCountLastMinute?: number;
}

/**
 * Executa as 7 verificações em ordem fixa e versionada.
 */
export async function evaluateBeforeSendGuardrails(context: BeforeSendContext): Promise<GuardrailEvaluation> {
  const evaluatedAt = new Date().toISOString();
  const checks: GuardrailCheckItem[] = [];

  // 1. Opt-out LGPD (STOP / SAIR / CANCELAR)
  const isStop = isOptOutMessage(context.messageText);
  if (isStop) {
    checks.push({
      stage: '1_OPT_OUT_LGPD',
      name: 'Opt-Out LGPD',
      passed: false,
      detail: 'O contato enviou mensagem de cancelamento/saída. Disparos bloqueados por conformidade legal.'
    });
    await trackServerEvent('Guardrails: Bloqueio LGPD', { Destinatário: context.recipientNumber });
    return {
      allowed: false,
      blockedAt: '1_OPT_OUT_LGPD',
      reason: 'Bloqueado por solicitação de STOP/SAIR do contato (LGPD).',
      evaluatedAt,
      delaySeconds: 0,
      checks
    };
  }
  checks.push({ stage: '1_OPT_OUT_LGPD', name: 'Opt-Out LGPD', passed: true, detail: 'Contato não solicitou opt-out.' });

  // 2. Janela de Horário Comercial
  const withinHours = isWithinBusinessHours('08:00', '20:00');
  if (context.respectBusinessHours && !withinHours) {
    checks.push({
      stage: '2_BUSINESS_HOURS',
      name: 'Janela de Horário',
      passed: false,
      detail: 'Mensagem ativa fora do horário comercial (08:00 às 20:00).'
    });
    return {
      allowed: false,
      blockedAt: '2_BUSINESS_HOURS',
      reason: 'Disparo bloqueado fora da janela comercial para proteção anti-ban.',
      evaluatedAt,
      delaySeconds: 0,
      checks
    };
  }
  checks.push({ stage: '2_BUSINESS_HOURS', name: 'Janela de Horário', passed: true, detail: 'Dentro da janela de atendimento permitida.' });

  // 3. Handoff Humano (IA não deve responder se atendente humano assumiu o ticket)
  if (context.isAiAutonomous && context.isAssignedToHuman) {
    checks.push({
      stage: '3_HUMAN_HANDOFF',
      name: 'Handoff Humano',
      passed: false,
      detail: 'Ticket transferido para operador humano. Resposta automática da IA suspensa.'
    });
    return {
      allowed: false,
      blockedAt: '3_HUMAN_HANDOFF',
      reason: 'Ticket sob controle de atendente humano.',
      evaluatedAt,
      delaySeconds: 0,
      checks
    };
  }
  checks.push({ stage: '3_HUMAN_HANDOFF', name: 'Handoff Humano', passed: true, detail: 'Controle de handoff liberado.' });

  // 4. Rate-Limit / Throttle por minuto
  const recentCount = context.recentMessagesCountLastMinute || 0;
  if (recentCount >= 25) {
    checks.push({
      stage: '4_RATE_LIMIT_THROTTLE',
      name: 'Throttle de Instância',
      passed: false,
      detail: `Limite de 25 msgs/min atingido na instância ${context.instanceName}.`
    });
    return {
      allowed: false,
      blockedAt: '4_RATE_LIMIT_THROTTLE',
      reason: 'Taxa máxima de envio por minuto excedida para proteção anti-ban.',
      evaluatedAt,
      delaySeconds: 15,
      checks
    };
  }
  checks.push({ stage: '4_RATE_LIMIT_THROTTLE', name: 'Throttle de Instância', passed: true, detail: `Cadência segura (${recentCount}/25 msgs no minuto).` });

  // 5. Jitter Humano Anti-Ban (Atraso orgânico)
  const delaySeconds = calculateHumanJitter(8, 22);
  checks.push({
    stage: '5_HUMAN_JITTER',
    name: 'Jitter Humano Anti-Ban',
    passed: true,
    detail: `Atraso randômico calculado: ${delaySeconds}s com simulação de presença.`
  });

  // 6. Blacklist Administrativa
  if (context.isBlacklisted) {
    checks.push({
      stage: '6_BLACKLIST',
      name: 'Lista Negra / Bloqueio',
      passed: false,
      detail: 'Contato presente na lista de números bloqueados administrativamente.'
    });
    return {
      allowed: false,
      blockedAt: '6_BLACKLIST',
      reason: 'Contato restrito por bloqueio administrativo.',
      evaluatedAt,
      delaySeconds: 0,
      checks
    };
  }
  checks.push({ stage: '6_BLACKLIST', name: 'Lista Negra', passed: true, detail: 'Contato apto para receber mensagens.' });

  // 7. Status da Instância Evolution API
  if (context.instanceStatus !== 'open') {
    checks.push({
      stage: '7_INSTANCE_HEALTH',
      name: 'Saúde da Instância WhatsApp',
      passed: false,
      detail: `Instância ${context.instanceName} em estado "${context.instanceStatus}" (necessário: open).`
    });
    return {
      allowed: false,
      blockedAt: '7_INSTANCE_HEALTH',
      reason: `Instância do WhatsApp não está conectada (status atual: ${context.instanceStatus}).`,
      evaluatedAt,
      delaySeconds: 0,
      checks
    };
  }
  checks.push({ stage: '7_INSTANCE_HEALTH', name: 'Saúde da Instância', passed: true, detail: 'Instância Evolution conectada e operacional.' });

  // Aprovado em todos os 7 guardrails
  return {
    allowed: true,
    evaluatedAt,
    delaySeconds,
    checks
  };
}
