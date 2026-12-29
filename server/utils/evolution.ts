import { trackServerError, trackServerEvent } from './telemetry';

const EVOLUTION_URL = process.env.EVOLUTION_API_URL || 'https://evolution.ricardtech.top';

function getEvolutionApiKey(): string {
  const apiKey = process.env.EVOLUTION_API_KEY;
  if (!apiKey) {
    throw new Error('[DeskMax] EVOLUTION_API_KEY é obrigatória e não foi configurada.');
  }
  return apiKey;
}

interface EvolutionRequestOptions {
  method?: 'GET' | 'POST' | 'DELETE' | 'PUT';
  body?: Record<string, unknown>;
}

async function evolutionFetch<T>(endpoint: string, options: EvolutionRequestOptions = {}): Promise<T> {
  const url = `${EVOLUTION_URL}${endpoint}`;
  const method = options.method || 'GET';

  const headers: Record<string, string> = {
    'apikey': getEvolutionApiKey(),
    'Content-Type': 'application/json',
  };

  try {
    const res = await fetch(url, {
      method,
      headers,
      body: options.body ? JSON.stringify(options.body) : undefined,
    });

    if (!res.ok) {
      const errText = await res.text();
      throw new Error(`Evolution API HTTP ${res.status}: ${errText}`);
    }

    return (await res.json()) as T;
  } catch (error) {
    await trackServerError(error, {
      rota: `Evolution: ${method} ${endpoint}`,
      severidade: 'error',
    });
    throw error;
  }
}

/**
 * Envia mensagem de texto via Evolution API v2 com presença humana opcional
 */
export async function sendEvolutionTextMessage(params: {
  instanceKey: string;
  recipientNumber: string;
  text: string;
  simulateTypingSeconds?: number;
}): Promise<{ messageId: string; status: string }> {
  const cleanNumber = params.recipientNumber.replace(/\D/g, '');

  // 1. Simulação humana de digitação (Composing) se configurada
  if (params.simulateTypingSeconds && params.simulateTypingSeconds > 0) {
    try {
      await evolutionFetch(`/chat/sendPresence/${params.instanceKey}`, {
        method: 'POST',
        body: {
          number: cleanNumber,
          presence: 'composing',
          delay: params.simulateTypingSeconds * 1000,
        },
      });
      // Aguardar o tempo de simulação
      await new Promise((resolve) => setTimeout(resolve, params.simulateTypingSeconds! * 1000));
    } catch {
      // Silencioso se presença falhar
    }
  }

  // 2. Disparo da mensagem
  const response = await evolutionFetch<{
    key?: { id: string };
    messageId?: string;
    status?: string;
  }>(`/message/sendText/${params.instanceKey}`, {
    method: 'POST',
    body: {
      number: cleanNumber,
      text: params.text,
      linkPreview: true,
    },
  });

  const msgId = response.key?.id || response.messageId || `msg-${Date.now()}`;
  return { messageId: msgId, status: response.status || 'PENDING' };
}

/**
 * Envia arquivo de mídia (imagem, áudio, documento ou vídeo)
 */
export async function sendEvolutionMediaMessage(params: {
  instanceKey: string;
  recipientNumber: string;
  mediaUrl: string;
  mediaType: 'image' | 'video' | 'audio' | 'document';
  caption?: string;
  fileName?: string;
}): Promise<{ messageId: string; status: string }> {
  const cleanNumber = params.recipientNumber.replace(/\D/g, '');

  const response = await evolutionFetch<{
    key?: { id: string };
    messageId?: string;
    status?: string;
  }>(`/message/sendMedia/${params.instanceKey}`, {
    method: 'POST',
    body: {
      number: cleanNumber,
      mediatype: params.mediaType,
      media: params.mediaUrl,
      caption: params.caption,
      fileName: params.fileName,
    },
  });

  const msgId = response.key?.id || response.messageId || `media-${Date.now()}`;
  return { messageId: msgId, status: response.status || 'PENDING' };
}

/**
 * Consulta status de conexão da instância
 */
export async function getEvolutionInstanceStatus(instanceKey: string): Promise<{
  state: 'open' | 'close' | 'connecting';
}> {
  try {
    const data = await evolutionFetch<{
      instance?: { state?: 'open' | 'close' | 'connecting' };
      state?: 'open' | 'close' | 'connecting';
    }>(`/instance/connectionState/${instanceKey}`);

    const state = data.instance?.state || data.state || 'close';
    return { state };
  } catch {
    return { state: 'close' };
  }
}

/**
 * Conecta ou obtém QR Code da instância
 */
export async function connectEvolutionInstance(instanceKey: string): Promise<{
  pairingCode?: string;
  code?: string;
  base64?: string;
  count?: number;
}> {
  return await evolutionFetch<{
    pairingCode?: string;
    code?: string;
    base64?: string;
    count?: number;
  }>(`/instance/connect/${instanceKey}`);
}

/**
 * Configura o Webhook da instância para apontar para o RicardTech-Chat
 */
export async function setEvolutionInstanceWebhook(instanceKey: string, webhookUrl: string): Promise<boolean> {
  try {
    await evolutionFetch(`/webhook/set/${instanceKey}`, {
      method: 'POST',
      body: {
        enabled: true,
        url: webhookUrl,
        byEvents: false,
        base64: false,
        events: [
          'MESSAGES_UPSERT',
          'MESSAGES_UPDATE',
          'MESSAGES_DELETE',
          'CONNECTION_UPDATE',
          'QRCODE_UPDATED',
        ],
      },
    });

    await trackServerEvent('Conexão do WhatsApp', {
      'Status': 'Webhook Configurado',
      'Instância': instanceKey,
    });
    return true;
  } catch (err) {
    console.warn(`[Evolution Webhook] Falha ao vincular webhook na instância ${instanceKey}:`, err);
    return false;
  }
}
