import { eq } from 'drizzle-orm';
import { db } from '~~/server/db';
import { kanbanCards, tenants, kanbanLanes, contacts } from '~~/server/db/schema';
import { trackServerEvent } from '~~/server/utils/telemetry';

export default defineEventHandler(async (event) => {
  const body = await readBody(event);
  const { title, value, laneId, contactId, userId, tags, expectedCloseAt } = body;

  if (!title || !laneId || !contactId) {
    throw createError({ statusCode: 400, message: 'Título, Coluna e Contato são obrigatórios' });
  }

  const [lane] = await db
    .select()
    .from(kanbanLanes)
    .where(eq(kanbanLanes.id, laneId))
    .limit(1);

  if (!lane) {
    throw createError({ statusCode: 404, message: 'Coluna do Kanban não encontrada' });
  }

  const [card] = await db
    .insert(kanbanCards)
    .values({
      tenantId: lane.tenantId,
      laneId,
      contactId,
      userId: userId || null,
      title,
      value: String(value || '0.00'),
      tags: tags || [],
      expectedCloseAt: expectedCloseAt ? new Date(expectedCloseAt) : null,
    })
    .returning();

  await trackServerEvent('Movimentação no Kanban', {
    'Ação': 'Oportunidade Criada',
    'Etapa': lane.title,
    'Valor': Number(value || 0),
  });

  return { success: true, card };
});
