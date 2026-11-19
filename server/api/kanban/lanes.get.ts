import { eq, asc } from 'drizzle-orm';
import { db } from '~~/server/db';
import { kanbanLanes, kanbanCards, contacts, users, tenants } from '~~/server/db/schema';

export default defineEventHandler(async (event) => {
  const query = getQuery(event);
  let tenantId = query.tenantId as string;

  if (!tenantId) {
    const [defaultTenant] = await db.select().from(tenants).limit(1);
    if (defaultTenant) tenantId = defaultTenant.id;
  }

  if (!tenantId) {
    return { lanes: [] };
  }

  // 1. Obter colunas cadastradas
  let lanes = await db
    .select()
    .from(kanbanLanes)
    .where(eq(kanbanLanes.tenantId, tenantId))
    .orderBy(asc(kanbanLanes.position));

  // Se o funil ainda não tiver colunas iniciais, cria as colunas padrão comerciais
  if (lanes.length === 0) {
    const defaultLanes = [
      { title: 'Novo Lead', color: '#3b82f6', position: 0 },
      { title: 'Contato Feito', color: '#8b5cf6', position: 1 },
      { title: 'Proposta Enviada', color: '#f59e0b', position: 2 },
      { title: 'Negociação', color: '#ec4899', position: 3 },
      { title: 'Fechado Ganho', color: '#10b981', position: 4 },
      { title: 'Perdido', color: '#ef4444', position: 5 },
    ];

    for (const lane of defaultLanes) {
      await db.insert(kanbanLanes).values({
        tenantId,
        title: lane.title,
        color: lane.color,
        position: lane.position,
      });
    }

    lanes = await db
      .select()
      .from(kanbanLanes)
      .where(eq(kanbanLanes.tenantId, tenantId))
      .orderBy(asc(kanbanLanes.position));
  }

  // 2. Obter cards de cada coluna com contatos e responsáveis
  const cards = await db
    .select({
      id: kanbanCards.id,
      laneId: kanbanCards.laneId,
      title: kanbanCards.title,
      value: kanbanCards.value,
      position: kanbanCards.position,
      tags: kanbanCards.tags,
      expectedCloseAt: kanbanCards.expectedCloseAt,
      contact: {
        id: contacts.id,
        name: contacts.name,
        number: contacts.number,
      },
      user: {
        id: users.id,
        name: users.name,
      },
    })
    .from(kanbanCards)
    .innerJoin(contacts, eq(kanbanCards.contactId, contacts.id))
    .leftJoin(users, eq(kanbanCards.userId, users.id))
    .where(eq(kanbanCards.tenantId, tenantId))
    .orderBy(asc(kanbanCards.position));

  // 3. Montar estrutura hierárquica por coluna com totalização financeira
  const lanesWithCards = lanes.map((lane) => {
    const laneCards = cards.filter((c) => c.laneId === lane.id);
    const totalValue = laneCards.reduce((acc, c) => acc + Number(c.value || 0), 0);

    return {
      ...lane,
      totalValue,
      cardsCount: laneCards.length,
      cards: laneCards,
    };
  });

  return { lanes: lanesWithCards };
});
