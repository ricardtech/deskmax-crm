import { defineEventHandler } from 'h3';
import { db } from '~~/server/db';
import { flows } from '~~/server/db/schema';
import { eq, desc } from 'drizzle-orm';

export default defineEventHandler(async () => {
  const tenantId = '00000000-0000-0000-0000-000000000001';

  let list = await db
    .select()
    .from(flows)
    .where(eq(flows.tenantId, tenantId))
    .orderBy(desc(flows.createdAt));

  // Se não existir nenhum fluxo ainda, inicializa o fluxo padrão de Atendimento Automático
  if (list.length === 0) {
    const defaultFlow = {
      tenantId,
      name: 'Fluxo Padrão de Boas-Vindas e Triagem',
      description: 'Atendimento inicial automático com menu de opções, direcionamento para filas e follow-up',
      triggerType: 'new_conversation',
      triggerKeywords: ['oi', 'olá', 'ola', 'bom dia', 'boa tarde', 'boa noite', 'ajuda'],
      nodes: [
        {
          id: 'node-start',
          type: 'start' as const,
          position: { x: 250, y: 50 },
          data: {
            label: 'Início / Gatilho',
            text: 'Nova conversa iniciada ou palavras-chave detectadas',
          },
        },
        {
          id: 'node-welcome',
          type: 'message' as const,
          position: { x: 250, y: 180 },
          data: {
            label: 'Mensagem de Boas-Vindas',
            text: 'Olá {{nome}}! Seja muito bem-vindo(a) à DeskMax. Como podemos te ajudar hoje?',
          },
        },
        {
          id: 'node-menu',
          type: 'menu' as const,
          position: { x: 250, y: 320 },
          data: {
            label: 'Menu Interativo',
            options: [
              { id: 'opt-1', label: '1. Comercial & Planos', value: 'comercial' },
              { id: 'opt-2', label: '2. Suporte Técnico', value: 'suporte' },
              { id: 'opt-3', label: '3. Financeiro & 2ª Via', value: 'financeiro' },
            ],
          },
        },
        {
          id: 'node-transfer-sales',
          type: 'transfer' as const,
          position: { x: 50, y: 480 },
          data: {
            label: 'Transferir: Comercial',
            text: 'Encaminhando seu atendimento para nossa equipe comercial...',
          },
        },
        {
          id: 'node-transfer-support',
          type: 'transfer' as const,
          position: { x: 250, y: 480 },
          data: {
            label: 'Transferir: Suporte Técnico',
            text: 'Um especialista técnico irá lhe atender em instantes.',
          },
        },
        {
          id: 'node-transfer-finance',
          type: 'transfer' as const,
          position: { x: 450, y: 480 },
          data: {
            label: 'Transferir: Financeiro',
            text: 'Conectando com o setor financeiro...',
          },
        },
      ],
      edges: [
        { id: 'edge-1', source: 'node-start', target: 'node-welcome' },
        { id: 'edge-2', source: 'node-welcome', target: 'node-menu' },
        { id: 'edge-3', source: 'node-menu', target: 'node-transfer-sales', label: 'Opção 1' },
        { id: 'edge-4', source: 'node-menu', target: 'node-transfer-support', label: 'Opção 2' },
        { id: 'edge-5', source: 'node-menu', target: 'node-transfer-finance', label: 'Opção 3' },
      ],
      active: true,
    };

    const [inserted] = await db.insert(flows).values(defaultFlow).returning();
    list = [inserted];
  }

  return {
    success: true,
    flows: list,
  };
});
