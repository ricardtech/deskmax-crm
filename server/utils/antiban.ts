import { getRedisClient } from './redis';
import { trackServerEvent } from './telemetry';

export interface AntiBanCheckResult {
  allowed: boolean;
  reason?: string;
  delaySeconds?: number;
}

const OPT_OUT_PATTERNS = [
  /^stop$/i,
  /^parar$/i,
  /^sair$/i,
  /^cancelar$/i,
  /^descadastrar$/i,
  /^n[aã]o\s+quero$/i,
  /^bloquear$/i,
  /^chega$/i,
  /^fim$/i,
];

/**
 * Detecta se a mensagem enviada pelo contato é uma solicitação de opt-out (STOP) da LGPD.
 */
export function isOptOutMessage(messageText: string): boolean {
  if (!messageText) return false;
  const clean = messageText.trim().toLowerCase();
  return OPT_OUT_PATTERNS.some((pattern) => pattern.test(clean));
}

/**
 * Verifica se o horário atual está dentro da janela comercial permitida.
 */
export function isWithinBusinessHours(startHour = '08:00', endHour = '20:00'): boolean {
  const now = new Date();
  const currentHours = now.getHours();
  const currentMinutes = now.getMinutes();
  const currentTotal = currentHours * 60 + currentMinutes;

  const [startH, startM] = startHour.split(':').map(Number);
  const [endH, endM] = endHour.split(':').map(Number);

  const startTotal = startH * 60 + (startM || 0);
  const endTotal = endH * 60 + (endM || 0);

  return currentTotal >= startTotal && currentTotal <= endTotal;
}

/**
 * Calcula um jitter humano randômico para espaçamento de mensagens.
 */
export function calculateHumanJitter(minSeconds = 8, maxSeconds = 25): number {
  return Math.floor(Math.random() * (maxSeconds - minSeconds + 1)) + minSeconds;
}

/**
 * Verifica se um disparo para determinado destinatário ou instância pode prosseguir
 * sem risco de acionar os filtros anti-spam da Meta.
 */
export async function checkAntiBanSafety(params: {
  instanceKey: string;
  recipientNumber: string;
  isOptOutContact?: boolean;
  respectBusinessHours?: boolean;
}): Promise<AntiBanCheckResult> {
  // 1. Bloqueio imediato se o contato solicitou STOP (LGPD)
  if (params.isOptOutContact) {
    await trackServerEvent('Proteção Anti-Ban', {
      'Motivo': 'Contato com Opt-Out (STOP) ativo respeitado',
      'Instância': params.instanceKey,
      'Destinatário': params.recipientNumber,
    });
    return {
      allowed: false,
      reason: 'O contato solicitou cancelamento/STOP de mensagens (LGPD). Envio bloqueado para segurança.',
    };
  }

  // 2. Janela de Horário Comercial (para campanhas ou disparos em massa)
  if (params.respectBusinessHours && !isWithinBusinessHours()) {
    await trackServerEvent('Proteção Anti-Ban', {
      'Motivo': 'Tentativa de disparo fora do horário comercial bloqueada',
      'Instância': params.instanceKey,
    });
    return {
      allowed: false,
      reason: 'Disparos automatizados são restritos ao horário comercial (08:00 às 20:00) para proteção do chip.',
    };
  }

  // 3. Throttle no Redis (Cadência segura entre envios para o mesmo número)
  try {
    const redis = getRedisClient();
    const rateKey = `antiban:recipient:${params.recipientNumber}`;
    const exists = await redis.get(rateKey);

    if (exists) {
      const delay = calculateHumanJitter(10, 30);
      await trackServerEvent('Proteção Anti-Ban', {
        'Motivo': 'Cadência acelerada detectada; atraso humano aplicado',
        'Instância': params.instanceKey,
        'Atraso Aplicado (s)': delay,
      });
      return {
        allowed: false,
        reason: `Aguarde ${delay}s antes de enviar nova mensagem para este contato (Jitter Anti-Ban).`,
        delaySeconds: delay,
      };
    }

    // Trava temporária de 5 segundos para evitar envios duplicados em rajada
    await redis.set(rateKey, '1', 'EX', 5);
  } catch (err) {
    // Se o Redis estiver offline, não bloqueia o envio
    console.warn('[Anti-Ban] Aviso ao consultar Redis:', err);
  }

  return { allowed: true };
}

/**
 * Retorna configurações e parâmetros estáticos da blindagem anti-ban.
 */
export function getAntiBanStats() {
  return {
    jitterMinSeconds: 8,
    jitterMaxSeconds: 25,
    maxMessagesPerMinute: 20,
    businessHoursOnly: true,
  };
}
