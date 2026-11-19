import { eq, and, desc, or, ilike } from 'drizzle-orm';
import { db } from '~~/server/db';
import { tickets, contacts, users, queues, whatsappInstances } from '~~/server/db/schema';

export default defineEventHandler(async (event) => {
  const query = getQuery(event);
  const status = (query.status as string) || 'open';
  const tenantId = query.tenantId as string;
  const search = (query.search as string) || '';

  const conditions = [];

  if (tenantId) {
    conditions.push(eq(tickets.tenantId, tenantId));
  }

  if (status && status !== 'all') {
    conditions.push(eq(tickets.status, status));
  }

  const result = await db
    .select({
      id: tickets.id,
      protocol: tickets.protocol,
      status: tickets.status,
      unreadMessages: tickets.unreadMessages,
      lastMessage: tickets.lastMessage,
      lastMessageAt: tickets.lastMessageAt,
      isAiHandled: tickets.isAiHandled,
      createdAt: tickets.createdAt,
      contact: {
        id: contacts.id,
        name: contacts.name,
        number: contacts.number,
        profilePicUrl: contacts.profilePicUrl,
        optOut: contacts.optOut,
        tags: contacts.tags,
      },
      user: {
        id: users.id,
        name: users.name,
        avatarUrl: users.avatarUrl,
      },
      queue: {
        id: queues.id,
        name: queues.name,
        color: queues.color,
      },
      whatsapp: {
        id: whatsappInstances.id,
        name: whatsappInstances.name,
        phone: whatsappInstances.phone,
        status: whatsappInstances.status,
      },
    })
    .from(tickets)
    .innerJoin(contacts, eq(tickets.contactId, contacts.id))
    .leftJoin(users, eq(tickets.userId, users.id))
    .leftJoin(queues, eq(tickets.queueId, queues.id))
    .innerJoin(whatsappInstances, eq(tickets.whatsappId, whatsappInstances.id))
    .where(conditions.length > 0 ? and(...conditions) : undefined)
    .orderBy(desc(tickets.lastMessageAt))
    .limit(50);

  return { tickets: result };
});
