import { defineEventHandler } from 'h3';
import { db } from '~~/server/db';
import { queues } from '~~/server/db/schema';
import { eq } from 'drizzle-orm';

export default defineEventHandler(async (event) => {
  const tenantId = '00000000-0000-0000-0000-000000000001';

  let list = await db
    .select()
    .from(queues)
    .where(eq(queues.tenantId, tenantId))
    .orderBy(queues.order);

  // Se ainda não houver filas criadas, inicializa as filas padrão corporativas
  if (list.length === 0) {
    const defaults = [
      {
        tenantId,
        name: 'Comercial & Vendas',
        color: '#10b981',
        greetingMessage: 'Olá! Você está no setor Comercial. Como podemos ajudar?',
        order: 1,
      },
      {
        tenantId,
        name: 'Suporte Técnico',
        color: '#3b82f6',
        greetingMessage: 'Olá! Um especialista do Suporte Técnico já vai te atender.',
        order: 2,
      },
      {
        tenantId,
        name: 'Financeiro & Cobrança',
        color: '#f59e0b',
        greetingMessage: 'Olá! Você está no setor Financeiro.',
        order: 3,
      },
    ];

    await db.insert(queues).values(defaults);
    list = await db
      .select()
      .from(queues)
      .where(eq(queues.tenantId, tenantId))
      .orderBy(queues.order);
  }

  return {
    success: true,
    queues: list,
  };
});
