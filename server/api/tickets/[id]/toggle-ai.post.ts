import { defineEventHandler, createError } from 'h3';
import { db } from '~~/server/db';
import { tickets } from '~~/server/db/schema';
import { eq } from 'drizzle-orm';
import { eventHub } from '~~/server/utils/eventHub';

export default defineEventHandler(async (event) => {
  const id = event.context.params?.id;
  if (!id) {
    throw createError({ statusCode: 400, statusMessage: 'ID do ticket não informado' });
  }

  const [ticket] = await db
    .select()
    .from(tickets)
    .where(eq(tickets.id, id))
    .limit(1);

  if (!ticket) {
    throw createError({ statusCode: 404, statusMessage: 'Ticket não encontrado' });
  }

  const newAiState = !ticket.isAiHandled;

  const [updated] = await db
    .update(tickets)
    .set({
      isAiHandled: newAiState,
      updatedAt: new Date(),
    })
    .where(eq(tickets.id, id))
    .returning();

  eventHub.emit('ticket:update', ticket.tenantId, {
    ticketId: ticket.id,
    isAiHandled: newAiState,
  });

  return {
    success: true,
    isAiHandled: newAiState,
  };
});
