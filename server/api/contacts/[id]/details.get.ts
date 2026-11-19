import { eq, desc } from 'drizzle-orm';
import { db } from '~~/server/db';
import { contacts, users, tickets, kanbanCards, kanbanLanes } from '~~/server/db/schema';

export default defineEventHandler(async (event) => {
  const contactId = getRouterParam(event, 'id');
  if (!contactId) {
    throw createError({ statusCode: 400, message: 'ID do contato obrigatório' });
  }

  // 1. Dados cadastrais e Carteira do Vendedor
  const [contact] = await db
    .select({
      id: contacts.id,
      name: contacts.name,
      number: contacts.number,
      email: contacts.email,
      document: contacts.document,
      profilePicUrl: contacts.profilePicUrl,
      isGroup: contacts.isGroup,
      optOut: contacts.optOut,
      optOutAt: contacts.optOutAt,
      tags: contacts.tags,
      extraInfo: contacts.extraInfo,
      createdAt: contacts.createdAt,
      walletUser: {
        id: users.id,
        name: users.name,
        email: users.email,
      },
    })
    .from(contacts)
    .leftJoin(users, eq(contacts.walletUserId, users.id))
    .where(eq(contacts.id, contactId))
    .limit(1);

  if (!contact) {
    throw createError({ statusCode: 404, message: 'Contato não encontrado' });
  }

  // 2. Histórico de Tickets anteriores
  const contactTickets = await db
    .select({
      id: tickets.id,
      protocol: tickets.protocol,
      status: tickets.status,
      lastMessage: tickets.lastMessage,
      lastMessageAt: tickets.lastMessageAt,
      closedAt: tickets.closedAt,
      createdAt: tickets.createdAt,
    })
    .from(tickets)
    .where(eq(tickets.contactId, contactId))
    .orderBy(desc(tickets.createdAt))
    .limit(20);

  // 3. Oportunidades no Kanban
  const contactDeals = await db
    .select({
      id: kanbanCards.id,
      title: kanbanCards.title,
      value: kanbanCards.value,
      expectedCloseAt: kanbanCards.expectedCloseAt,
      lane: {
        id: kanbanLanes.id,
        title: kanbanLanes.title,
        color: kanbanLanes.color,
      },
    })
    .from(kanbanCards)
    .innerJoin(kanbanLanes, eq(kanbanCards.laneId, kanbanLanes.id))
    .where(eq(kanbanCards.contactId, contactId))
    .orderBy(desc(kanbanCards.createdAt));

  return {
    contact,
    history: {
      tickets: contactTickets,
      deals: contactDeals,
      totalDealsValue: contactDeals.reduce((acc, d) => acc + Number(d.value || 0), 0),
    },
  };
});
