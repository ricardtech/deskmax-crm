import { eq, asc } from 'drizzle-orm';
import { db } from '~~/server/db';
import { messages, tickets } from '~~/server/db/schema';

export default defineEventHandler(async (event) => {
  const ticketId = getRouterParam(event, 'id');
  if (!ticketId) {
    throw createError({ statusCode: 400, message: 'Ticket ID inválido' });
  }

  // Marcar mensagens do ticket como lidas (unreadMessages = 0)
  await db
    .update(tickets)
    .set({ unreadMessages: 0, updatedAt: new Date() })
    .where(eq(tickets.id, ticketId));

  const ticketMessages = await db
    .select()
    .from(messages)
    .where(eq(messages.ticketId, ticketId))
    .orderBy(asc(messages.createdAt))
    .limit(100);

  return { messages: ticketMessages };
});
