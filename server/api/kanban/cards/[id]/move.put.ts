import { eq } from 'drizzle-orm';
import { db } from '~~/server/db';
import { kanbanCards, kanbanLanes } from '~~/server/db/schema';
import { trackServerEvent } from '~~/server/utils/telemetry';

export default defineEventHandler(async (event) => {
  const cardId = getRouterParam(event, 'id');
  const body = await readBody(event);
  const targetLaneId = body?.targetLaneId;
  const newPosition = Number(body?.position || 0);

  if (!cardId || !targetLaneId) {
    throw createError({ statusCode: 400, message: 'Card ID e Coluna de Destino obrigatórios' });
  }

  // 1. Obter card atual e coluna de origem
  const [card] = await db
    .select()
    .from(kanbanCards)
    .where(eq(kanbanCards.id, cardId))
    .limit(1);

  if (!card) {
    throw createError({ statusCode: 404, message: 'Oportunidade não encontrada' });
  }

  const [originLane] = await db
    .select()
    .from(kanbanLanes)
    .where(eq(kanbanLanes.id, card.laneId))
    .limit(1);

  const [targetLane] = await db
    .select()
    .from(kanbanLanes)
    .where(eq(kanbanLanes.id, targetLaneId))
    .limit(1);

  if (!targetLane) {
    throw createError({ statusCode: 404, message: 'Coluna de destino inválida' });
  }

  // 2. Atualizar coluna e posição do card
  const [updatedCard] = await db
    .update(kanbanCards)
    .set({
      laneId: targetLaneId,
      position: newPosition,
      updatedAt: new Date(),
    })
    .where(eq(kanbanCards.id, cardId))
    .returning();

  // 3. Registrar telemetria natural
  await trackServerEvent('Movimentação no Kanban', {
    'Origem': originLane?.title || 'Anterior',
    'Destino': targetLane.title,
    'Valor da Oportunidade': Number(card.value || 0),
  });

  return { success: true, card: updatedCard };
});
