import { searchKnowledgeBase } from './rag';
import { trackServerEvent } from './telemetry';

export interface AIResponse {
  text: string;
  model: string;
  latencyMs: number;
  shouldHandoff: boolean;
  handoffReason?: string;
  tokensUsed?: number;
}

const HANDOFF_TRIGGERS = [
  /falar\s+com\s+(humano|atendente|pessoa|suporte|algu[eé]m)/i,
  /quero\s+(um\s+)?humano/i,
  /atendente\s+humano/i,
  /chamar\s+atendente/i,
  /passa(r)?\s+(pro|para\s+o)\s+atendente/i,
  /n[aã]o\s+resolveu/i,
  /procon/i,
  /processar/i,
  /advogado/i,
];

/**
 * Motor central de IA da DeskMax (Brain.IA).
 * Conecta com OpenRouter Free (:free models) e Gemini API com fallback inteligente e RAG corporativo.
 */
export async function generateAIResponse(params: {
  userMessage: string;
  contactName?: string;
  conversationHistory?: Array<{ role: 'user' | 'assistant'; content: string }>;
}): Promise<AIResponse> {
  const startTime = Date.now();
  const userText = params.userMessage.trim();

  // 1. Verificação prévia de gatilho explícito de Handoff (atendente humano)
  const isDirectHandoff = HANDOFF_TRIGGERS.some((rgx) => rgx.test(userText));
  if (isDirectHandoff) {
    const latencyMs = Date.now() - startTime;
    await trackServerEvent('Resposta da IA', {
      'Modelo': 'Brain.IA-Router',
      'Handoff Humano': 'Sim',
      'Motivo': 'Solicitação explícita de atendente pelo cliente',
      'Tempo de Resposta (ms)': latencyMs,
    });

    return {
      text: 'Com certeza! Estou transferindo seu atendimento para um de nossos especialistas humanos da equipe. Aguarde só um instante que alguém já vai te atender por aqui!',
      model: 'Brain.IA-RuleEngine',
      latencyMs,
      shouldHandoff: true,
      handoffReason: 'Cliente solicitou atendente humano diretamente',
    };
  }

  // 2. Consulta de contexto na Base de Conhecimento RAG
  const knowledge = await searchKnowledgeBase(userText, 3);
  const contextSnippet = knowledge
    .map((k) => `[Fonte: ${k.title} (${k.category})]\n${k.content}`)
    .join('\n\n');

  const systemPrompt = `Você é o Brain.IA, o assistente virtual inteligente e prestativo da DeskMax CRM.
Seu objetivo é atender os clientes de forma calorosa, clara, ágil e profissional no WhatsApp.
Você deve responder em português do Brasil com linguagem natural, emojis adequados e sem jargões complicados.

Base de Conhecimento Oficial da Empresa:
${contextSnippet || 'Nenhuma documentação específica encontrada.'}

Regras Cruciais:
1. Baseie suas respostas estritamente nas informações da Base de Conhecimento acima.
2. Seja objetivo: no WhatsApp, mensagens com 2 a 4 frases funcionam muito melhor que textos gigantes.
3. Se o cliente perguntar algo que não está na base ou se a dúvida for muito complexa, encerre dizendo educadamente que vai chamar um atendente e inclua a tag [HANDOFF: motivo].
4. O cliente se chama "${params.contactName || 'Cliente'}".`;

  const openRouterKey = process.env.OPENROUTER_API_KEY;
  const geminiKey = process.env.GEMINI_API_KEY;

  let replyText = '';
  let modelUsed = 'meta-llama/llama-3.3-70b-instruct:free';
  let tokens = 0;

  // 3. Tenta OpenRouter com modelos Free Tier
  if (openRouterKey) {
    try {
      const messagesPayload = [
        { role: 'system', content: systemPrompt },
        ...(params.conversationHistory || []).slice(-4),
        { role: 'user', content: userText },
      ];

      const res = await fetch('https://openrouter.ai/api/v1/chat/completions', {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${openRouterKey}`,
          'Content-Type': 'application/json',
          'HTTP-Referer': 'https://deskmax.ricardtech.top',
          'X-Title': 'DeskMax CRM',
        },
        body: JSON.stringify({
          model: 'meta-llama/llama-3.3-70b-instruct:free',
          messages: messagesPayload,
          temperature: 0.5,
          max_tokens: 300,
        }),
      });

      if (res.ok) {
        const data = await res.json();
        replyText = data.choices?.[0]?.message?.content || '';
        tokens = data.usage?.total_tokens || 0;
      }
    } catch (err) {
      console.warn('[Brain.IA] Erro na chamada do OpenRouter:', err);
    }
  }

  // 4. Fallback para Google Gemini caso OpenRouter não esteja configurado ou falhe
  if (!replyText && geminiKey) {
    try {
      modelUsed = 'gemini-1.5-flash';
      const geminiUrl = `https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-flash:generateContent?key=${geminiKey}`;
      const res = await fetch(geminiUrl, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          contents: [
            {
              parts: [{ text: `${systemPrompt}\n\nPergunta do Cliente: ${userText}` }],
            },
          ],
        }),
      });

      if (res.ok) {
        const data = await res.json();
        replyText = data.candidates?.[0]?.content?.parts?.[0]?.text || '';
      }
    } catch (err) {
      console.warn('[Brain.IA] Erro na chamada do Gemini:', err);
    }
  }

  // 5. Fallback Heurístico Corporativo caso nenhuma API externa esteja acessível no momento
  if (!replyText) {
    modelUsed = 'Brain.IA-LocalEngine';
    const lower = userText.toLowerCase();

    if (lower.includes('preço') || lower.includes('valor') || lower.includes('plano') || lower.includes('quanto custa')) {
      replyText = `Olá ${params.contactName || ''}! Na DeskMax temos planos a partir de R$ 97/mês (Starter), Pro por R$ 197/mês e Enterprise por R$ 397/mês. Todos contam com WhatsApp multiatendimento, CRM Kanban e proteção Anti-Ban! Deseja conhecer o plano ideal para a sua empresa?`;
    } else if (lower.includes('pix') || lower.includes('pagar') || lower.includes('pagamento') || lower.includes('boleto')) {
      replyText = `Aceitamos PIX à vista (com 5% de desconto), Boleto e Cartão de Crédito em até 12x. Nossa chave PIX é o nosso CNPJ. Assim que fizer o pagamento, envie o comprovante por aqui para baixa automática!`;
    } else if (lower.includes('horário') || lower.includes('expediente') || lower.includes('funciona')) {
      replyText = `Nosso suporte com atendentes humanos funciona de segunda a sexta, das 08h às 18h, e aos sábados das 08h às 12h. Fora desse horário, o robô inteligente Brain.IA segue te ajudando normalmente!`;
    } else {
      replyText = `Olá ${params.contactName || ''}! Sou o assistente virtual da DeskMax. Entendi sua dúvida e posso te ajudar com informações de planos, suporte, faturas e atendimento. Se preferir falar diretamente com um especialista humano, basta me avisar!`;
    }
  }

  // 6. Detecção de tag [HANDOFF] na resposta gerada
  const handoffMatch = replyText.match(/\[HANDOFF:?\s*(.*?)\]/i);
  let shouldHandoff = false;
  let handoffReason: string | undefined;

  if (handoffMatch) {
    shouldHandoff = true;
    handoffReason = handoffMatch[1] || 'IA identificou necessidade de atendimento humano especializado';
    replyText = replyText.replace(/\[HANDOFF:?\s*.*?\]/gi, '').trim();
  }

  const latencyMs = Date.now() - startTime;

  // 7. Telemetria oficial no Aptabase
  await trackServerEvent('Resposta da IA', {
    'Modelo': modelUsed,
    'Tempo de Resposta (ms)': latencyMs,
    'Handoff Humano': shouldHandoff ? 'Sim' : 'Não',
    'Tokens': tokens,
  });

  return {
    text: replyText,
    model: modelUsed,
    latencyMs,
    shouldHandoff,
    handoffReason,
    tokensUsed: tokens,
  };
}
