import { db } from '~~/server/db';
import { knowledgeDocuments } from '~~/server/db/schema';
import { eq, sql } from 'drizzle-orm';

export interface KnowledgeMatch {
  title: string;
  category: string;
  content: string;
}

/**
 * Busca documentos relevantes na base de conhecimento para compor o contexto da IA.
 */
export async function searchKnowledgeBase(query: string, limit = 3): Promise<KnowledgeMatch[]> {
  const tenantId = '00000000-0000-0000-0000-000000000001';

  // Seed de documentos padrão da empresa caso a base esteja vazia
  const existing = await db
    .select({ count: sql<number>`count(*)` })
    .from(knowledgeDocuments)
    .where(eq(knowledgeDocuments.tenantId, tenantId));

  if (Number(existing[0]?.count || 0) === 0) {
    await seedDefaultKnowledgeBase(tenantId);
  }

  // Busca textual com LIKE nos títulos e conteúdos
  const cleanTerm = query.trim().toLowerCase();
  const words = cleanTerm.split(/\s+/).filter((w) => w.length > 2);

  const docs = await db
    .select({
      title: knowledgeDocuments.title,
      category: knowledgeDocuments.category,
      content: knowledgeDocuments.content,
    })
    .from(knowledgeDocuments)
    .where(eq(knowledgeDocuments.tenantId, tenantId))
    .limit(10);

  // Pontuação simples de relevância baseada na ocorrência de termos da pergunta
  const scored = docs.map((doc) => {
    let score = 0;
    const fullText = `${doc.title} ${doc.content}`.toLowerCase();
    for (const word of words) {
      if (fullText.includes(word)) {
        score += 1;
      }
    }
    return { doc, score };
  });

  // Retorna os mais relevantes
  return scored
    .sort((a, b) => b.score - a.score)
    .slice(0, limit)
    .map((s) => s.doc);
}

/**
 * Popula a base de conhecimento com dados padrão do negócio.
 */
async function seedDefaultKnowledgeBase(tenantId: string) {
  const defaults = [
    {
      tenantId,
      title: 'Planos e Preços DeskMax CRM',
      category: 'comercial',
      content: `A DeskMax CRM oferece 3 planos principais:
1. Plano Starter (R$ 97/mês): Até 3 atendentes, 1 conexão de WhatsApp, CRM Kanban e disparo de até 1.000 mensagens/mês.
2. Plano Pro (R$ 197/mês): Até 10 atendentes, 3 conexões de WhatsApp, Flowbuilder Visual, Customer 360 e Brain.IA integrada.
3. Plano Enterprise (R$ 397/mês): Atendentes ilimitados, conexões de WhatsApp ilimitadas, API dedicada, blindagem Anti-Ban corporativa e suporte prioritário 24/7.
Formas de pagamento aceitas: PIX (com 5% de desconto à vista), Boleto e Cartão de Crédito em até 12x.`,
    },
    {
      tenantId,
      title: 'Horário de Atendimento e Suporte',
      category: 'suporte',
      content: `Nosso expediente oficial com atendentes humanos é de segunda a sexta-feira, das 08h às 18h, e aos sábados das 08h às 12h.
Fora desse horário, o sistema opera automaticamente com o robô inteligente Brain.IA e direciona urgências para o plantão.`,
    },
    {
      tenantId,
      title: 'Chave PIX e Procedimento Financeiro',
      category: 'financeiro',
      content: `Nossa chave PIX oficial é o CNPJ da empresa: 00.000.000/0001-00 (em nome de DeskMax Tecnologia).
Após efetuar o pagamento, basta enviar o comprovante em PDF ou imagem diretamente pelo WhatsApp que nosso sistema faz a baixa automática da fatura.`,
    },
    {
      tenantId,
      title: 'Garantia e Cancelamento sem Multa',
      category: 'geral',
      content: `Todos os planos possuem garantia incondicional de satisfação de 7 dias com devolução integral do valor pago.
Não cobramos taxa de fidelidade nem multa rescisória: você pode pausar ou cancelar sua assinatura a qualquer momento com apenas 1 clique.`,
    },
  ];

  await db.insert(knowledgeDocuments).values(defaults);
}
