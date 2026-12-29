import { init, trackEvent } from '@aptabase/web';
import { detectClientDevice } from './deviceDetector';

const DEFAULT_APP_KEY = '';
const DEFAULT_HOST = 'https://telemetry.ricardtech.top';
const APP_VERSION = '1.0.4';

let isInitialized = false;
let currentAppKey = DEFAULT_APP_KEY;
let currentHost = DEFAULT_HOST;
let clientSessionId = '';

export interface UsuarioAutenticado {
  id: string;
  nome: string;
  email: string;
  papel?: string;
}

let usuarioAtual: UsuarioAutenticado | null = null;

function getOrCreateSessionId(): string {
  if (clientSessionId) return clientSessionId;
  const now = Date.now().toString(36);
  const rnd = Math.random().toString(36).substring(2, 6);
  
  if (usuarioAtual) {
    clientSessionId = `${usuarioAtual.nome} (${usuarioAtual.email})`;
  } else {
    clientSessionId = `visitante-${now}-${rnd}`;
  }
  return clientSessionId;
}

/**
 * Define o usuário logado para que a telemetria associe todas as métricas
 * e a Linha do Tempo da Sessão exiba diretamente o nome/e-mail do usuário autenticado.
 */
export function definirUsuarioAutenticado(usuario: UsuarioAutenticado | null) {
  usuarioAtual = usuario;
  if (usuario) {
    clientSessionId = `${usuario.nome} (${usuario.email})`;
  } else {
    clientSessionId = '';
  }
}

/**
 * Inicializa a telemetria do Aptabase no client
 */
export function inicializarTelemetria(appKey = DEFAULT_APP_KEY, host = DEFAULT_HOST) {
  if (isInitialized || typeof window === 'undefined' || !appKey) return;

  currentAppKey = appKey;
  currentHost = host;

  init(currentAppKey, {
    host: currentHost,
    appVersion: APP_VERSION,
    isDebug: false,
  });

  isInitialized = true;
}

/**
 * Registra um evento com nomes naturais em português e enriquecimento automático de dispositivo
 */
export async function registrarEvento(
  nomeEvento: string,
  propriedades: Record<string, string | number | boolean> = {}
) {
  if (typeof window === 'undefined') return;
  if (!isInitialized) inicializarTelemetria();
  if (!isInitialized || !currentAppKey) return;

  const dev = detectClientDevice();

  // Injetar propriedades naturais de ambiente, dispositivo e usuário logado
  const propsEnriquecidas: Record<string, string | number | boolean> = {
    ...propriedades,
    ...(usuarioAtual ? {
      'Usuário Autenticado': usuarioAtual.nome,
      'E-mail do Usuário': usuarioAtual.email,
      'Papel': usuarioAtual.papel || 'Atendente',
    } : {
      'Usuário Autenticado': 'Anônimo / Pré-login',
    }),
    'Distribuição': dev.distro || dev.sistemaOperacional,
    'Sistema Operacional': dev.sistemaOperacional,
    'Dispositivo': dev.dispositivoFormatado,
    'Tipo de Dispositivo': dev.tipoDispositivo,
    'Marca': dev.marca,
    'Modelo': dev.modelo,
    'Navegador': `${dev.navegador} ${dev.versaoNavegador}`.trim(),
    'Resolução da Tela': dev.resolucaoTela,
    'Orientação': dev.orientacao,
  };

  try {
    await trackEvent(nomeEvento, propsEnriquecidas);
  } catch (err) {
    console.warn(`[Telemetria] Falha ao enviar evento "${nomeEvento}":`, err);
  }
}

/**
 * Evento natural: Conexão do WhatsApp
 */
export async function registrarStatusWhatsapp(
  status: 'Conectado' | 'Desconectado' | 'Autenticando' | 'Falha',
  instancia: string
) {
  await registrarEvento('Conexão do WhatsApp', {
    'Status': status,
    'Instância': instancia,
  });
}

/**
 * Evento natural: Resposta da IA
 */
export async function registrarRespostaIA(
  provedor: string,
  modelo: string,
  tempoRespostaMs: number
) {
  await registrarEvento('Resposta da IA', {
    'Provedor': provedor,
    'Modelo': modelo,
    'Tempo de Resposta (ms)': tempoRespostaMs,
  });
}

/**
 * Evento natural: Proteção Anti-Ban
 */
export async function registrarProtecaoAntiBan(
  motivo: string,
  instancia: string,
  atrasoSegundos = 0
) {
  await registrarEvento('Proteção Anti-Ban', {
    'Motivo': motivo,
    'Instância': instancia,
    'Atraso Aplicado (s)': atrasoSegundos,
  });
}

/**
 * Evento natural: Fluxo Executado
 */
export async function registrarFluxoExecutado(nomeFluxo: string, totalEtapas = 1) {
  await registrarEvento('Fluxo Executado', {
    'Nome do Fluxo': nomeFluxo,
    'Etapas': totalEtapas,
  });
}

/**
 * Evento natural: Movimentação no Kanban
 */
export async function registrarMovimentacaoKanban(etapaOrigem: string, etapaDestino: string) {
  await registrarEvento('Movimentação no Kanban', {
    'Origem': etapaOrigem,
    'Destino': etapaDestino,
  });
}

/**
 * Evento natural: Campanha Iniciada
 */
export async function registrarCampanhaIniciada(nomeCampanha: string, totalContatos: number) {
  await registrarEvento('Campanha Iniciada', {
    'Campanha': nomeCampanha,
    'Total de Contatos': totalContatos,
  });
}

/**
 * Registra erros e falhas detalhados para preencher diretamente a tela "Erros e Falhas"
 * do Aptabase com stack trace completo, tipo e severidade.
 */
export async function registrarErroAplicativo(
  erro: unknown,
  contexto: {
    tela?: string;
    severidade?: 'error' | 'fatal';
    kind?: 'handled' | 'crash' | 'unhandled';
  } = {}
) {
  if (typeof window === 'undefined') return;

  const dev = detectClientDevice();
  const errorMessage = erro instanceof Error ? erro.message : String(erro);
  const errorType = erro instanceof Error ? erro.name : 'Exceção';
  const stackTrace = erro instanceof Error ? erro.stack || '' : '';
  const severidade = contexto.severidade || 'error';
  const kind = contexto.kind || 'handled';

  // 1. Enviar para a página dedicada "Erros e Falhas" do Aptabase (/api/v0/error)
  try {
    const errorPayload = {
      errorMessage: errorMessage.substring(0, 5000),
      errorType: (errorType || 'Erro').substring(0, 100),
      stackTrace: stackTrace ? stackTrace.substring(0, 10000) : undefined,
      timestamp: new Date().toISOString(),
      sessionId: getOrCreateSessionId(),
      platform: 'Web',
      osName: dev.distro || dev.sistemaOperacional,
      osVersion: dev.versaoSO,
      appVersion: APP_VERSION,
      sdkVersion: '@aptabase/web@0.5.0',
      severity: severidade,
      kind: kind,
      isDebug: false,
    };

    await fetch(`${currentHost}/api/v0/error`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'App-Key': currentAppKey,
      },
      body: JSON.stringify(errorPayload),
    });
  } catch (e) {
    console.warn('[Telemetria] Falha ao enviar para o endpoint de Erros e Falhas:', e);
  }

  // 2. Registrar também como evento natural na visão geral
  await registrarEvento('Erro no Aplicativo', {
    'Tipo': errorType,
    'Mensagem': errorMessage.substring(0, 200),
    'Tela': contexto.tela || window.location.pathname,
    'Severidade': severidade === 'fatal' ? 'Fatal' : 'Erro Padrão',
  });
}

export function trackUiEvent(name: string, props?: Record<string, string | number | boolean>) {
  if (!isInitialized) return;
  try {
    void trackEvent(name, props as any);
  } catch {
    // ignore telemetry errors
  }
}
