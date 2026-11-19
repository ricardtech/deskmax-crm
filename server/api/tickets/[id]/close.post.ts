import { eq } from 'drizzle-orm';
import { db } from '~~/server/db';
import { tickets } from '~~/server/db/schema';
import { eventHub } from '~~/server/utils/eventHub';

export default defineEventHandler(async (event) => {
  const ticketId = getRouterParam(event, 'id');
  if (!ticketId) {
    throw createError({ statusCode: 400, message: 'Ticket ID obrigatório' });
  }

  const [ticket] = await db
    .select()
    .from(tickets)
    .where(eq(tickets.id, ticketId))
    .limit(1);

  if (!ticket) {
    throw createError({ statusCode: 404, message: 'Ticket não encontrado' });
  }

  const [updatedTicket] = await db
    .update(tickets)
    .set({
      status: 'closed',
      closedAt: new Date(),
      updatedAt: new Date(),
    })
    .where(eq(tickets.id, ticketId))
    .returning();

  eventHub.emit('ticket:update', ticket.tenantId, {
    ticketId: ticket.id,
    status: 'closed',
  });

  return { success: true, ticket: updatedTicket };
});
