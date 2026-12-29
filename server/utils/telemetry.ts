import { parseUserAgentHeaders } from './deviceDetector';

const DEFAULT_HOST = process.env.APTABASE_HOST || 'https://telemetry.ricardtech.top';
const APP_VERSION = '1.0.4';

function getTelemetryAppKey(): string {
  return process.env.APTABASE_APP_KEY || '';
}

let serverSessionId = '';

function getServerSessionId(): string {
  if (serverSessionId) return serverSessionId;
  const now = Date.now().toString(36);
  const rnd = Math.random().toString(36).substring(2, 9);
  serverSessionId = `srv-${now}-${rnd}`;
  return serverSessionId;
}

export interface TelemetryEventOptions {
  userAgent?: string;
  clientIp?: string;
}

/**
 * Envia um evento de telemetria do servidor Nitro com identificação detalhada de SO/Distro e Dispositivo
 */
export async function trackServerEvent(
  nomeEvento: string,
  propriedades: Record<string, string | number | boolean> = {},
  options: TelemetryEventOptions = {}
) {
  const host = DEFAULT_HOST;
  const appKey = getTelemetryAppKey();
  if (!appKey) return false;
  const dev = parseUserAgentHeaders(options.userAgent);

  const payload = {
    timestamp: new Date().toISOString(),
    sessionId: getServerSessionId(),
    eventName: nomeEvento,
    systemProps: {
      locale: 'pt-BR',
      osName: dev.distro || dev.sistemaOperacional,
      osVersion: dev.versaoSO,
      deviceModel: dev.modelo,
      isDebug: false,
      appVersion: APP_VERSION,
      sdkVersion: '@aptabase/web@0.5.0',
    },
    props: {
      ...propriedades,
      'Distribuição': dev.distro,
      'Sistema Operacional': dev.sistemaOperacional,
      'Dispositivo': dev.dispositivoFormatado,
      'Tipo de Dispositivo': dev.tipoDispositivo,
      'Marca': dev.marca,
      'Modelo': dev.modelo,
      'Navegador': dev.navegador,
      ...(options.clientIp ? { 'IP do Cliente': options.clientIp } : {}),
    },
  };

  try {
    const res = await fetch(`${host}/api/v0/event`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'App-Key': appKey,
        ...(options.userAgent ? { 'User-Agent': options.userAgent } : {}),
      },
      body: JSON.stringify(payload),
    });
    return res.ok;
  } catch (err) {
    console.warn(`[Telemetria Servidor] Falha ao enviar evento "${nomeEvento}":`, err);
    return false;
  }
}

/**
 * Registra um erro de servidor e envia para a página "Erros e Falhas" do Aptabase
 */
export async function trackServerError(
  erro: unknown,
  contexto: {
    tela?: string;
    rota?: string;
    severidade?: 'error' | 'fatal';
    kind?: 'handled' | 'crash' | 'unhandled';
    userAgent?: string;
  } = {}
) {
  const host = DEFAULT_HOST;
  const appKey = getTelemetryAppKey();
  if (!appKey) return;
  const dev = parseUserAgentHeaders(contexto.userAgent);

  const errorMessage = erro instanceof Error ? erro.message : String(erro);
  const errorType = erro instanceof Error ? erro.name : 'ServerError';
  const stackTrace = erro instanceof Error ? erro.stack || '' : '';
  const severidade = contexto.severidade || 'error';
  const kind = contexto.kind || 'handled';

  const errorPayload = {
    errorMessage: errorMessage.substring(0, 5000),
    errorType: errorType.substring(0, 100),
    stackTrace: stackTrace ? stackTrace.substring(0, 10000) : undefined,
    timestamp: new Date().toISOString(),
    sessionId: getServerSessionId(),
    platform: 'Web',
    osName: dev.distro || dev.sistemaOperacional,
    osVersion: dev.versaoSO,
    appVersion: APP_VERSION,
    sdkVersion: '@aptabase/web@0.5.0',
    severity: severidade,
    kind: kind,
    isDebug: false,
  };

  try {
    await fetch(`${host}/api/v0/error`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'App-Key': appKey,
      },
      body: JSON.stringify(errorPayload),
    });
  } catch (err) {
    console.warn('[Telemetria Servidor] Erro ao registrar erro no Aptabase:', err);
  }

  // Registrar também como evento
  await trackServerEvent('Erro no Aplicativo', {
    'Tipo': errorType,
    'Mensagem': errorMessage.substring(0, 200),
    'Rota': contexto.rota || contexto.tela || 'API',
    'Severidade': severidade === 'fatal' ? 'Fatal' : 'Erro Servidor',
  }, { userAgent: contexto.userAgent });
}
