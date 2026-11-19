import { eq } from 'drizzle-orm';
import { db } from '~~/server/db';
import { tickets, contacts, whatsappInstances, messages } from '~~/server/db/schema';
import { checkAntiBanSafety } from '~~/server/utils/antiban';
import { sendEvolutionTextMessage } from '~~/server/utils/evolution';
import { eventHub } from '~~/server/utils/eventHub';
import { trackServerError } from '~~/server/utils/telemetry';

export default defineEventHandler(async (event) => {
  const ticketId = getRouterParam(event, 'id');
  const body = await readBody(event);
  const text = body?.text?.trim();

  if (!ticketId || !text) {
    throw createError({ statusCode: 400, message: 'Parâmetros incompletos' });
  }

  // 1. Obter ticket, contato e instância de WhatsApp
  const [ticket] = await db
    .select()
    .from(tickets)
    .where(eq(tickets.id, ticketId))
    .limit(1);

  if (!ticket) {
    throw createError({ statusCode: 404, message: 'Ticket não encontrado' });
  }

  const [contact] = await db
    .select()
    .from(contacts)
    .where(eq(contacts.id, ticket.contactId))
    .limit(1);

  const [instance] = await db
    .select()
    .from(whatsappInstances)
    .where(eq(whatsappInstances.id, ticket.whatsappId))
    .limit(1);

  if (!contact || !instance) {
    throw createError({ statusCode: 400, message: 'Contato ou Conexão WhatsApp ausente' });
  }

  // 2. Blindagem Anti-Banimento
  const antiBanCheck = await checkAntiBanSafety({
    instanceKey: instance.instanceKey,
    recipientNumber: contact.number,
    isOptOutContact: contact.optOut,
  });

  if (!antiBanCheck.allowed) {
    throw createError({
      statusCode: 422,
      statusMessage: antiBanCheck.reason || 'Envio impedido pela Proteção Anti-Banimento',
    });
  }

  try {
    // 3. Disparar via Evolution API v2
    const { messageId } = await sendEvolutionTextMessage({
      instanceKey: instance.instanceKey,
      recipientNumber: contact.number,
      text,
      simulateTypingSeconds: 1, // 1 segundo de presença digitando
    });

    // 4. Salvar mensagem no banco PostgreSQL
    const [savedMessage] = await db
      .insert(messages)
      .values({
        tenantId: ticket.tenantId,
        ticketId: ticket.id,
        contactId: contact.id,
        messageId,
        fromMe: true,
        body: text,
        mediaType: 'chat',
        status: 'sent',
        ack: '1',
      })
      .returning();

    // 5. Atualizar ticket
    await db
      .update(tickets)
      .set({
        lastMessage: text,
        lastMessageAt: new Date(),
        status: 'open',
        updatedAt: new Date(),
      })
      .where(eq(tickets.id, ticket.id));

    // 6. Transmitir via SSE para todos os atendentes
    eventHub.emit('message:new', ticket.tenantId, {
      message: savedMessage,
      ticketId: ticket.id,
      contactName: contact.name,
    });

    return { success: true, message: savedMessage };
  } catch (error) {
    await trackServerError(error, {
      rota: `POST /api/tickets/${ticketId}/send`,
      severidade: 'error',
    });
    throw createError({
      statusCode: 500,
      message: 'Falha no envio da mensagem via WhatsApp',
    });
  }
});
