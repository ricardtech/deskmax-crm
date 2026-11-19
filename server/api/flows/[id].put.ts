import { defineEventHandler, readBody, createError } from 'h3';
import { db } from '~~/server/db';
import { flows } from '~~/server/db/schema';
import { eq } from 'drizzle-orm';
import { trackServerEvent } from '~~/server/utils/telemetry';

export default defineEventHandler(async (event) => {
  const id = event.context.params?.id;
  if (!id) {
    throw createError({ statusCode: 400, statusMessage: 'ID do fluxo não informado' });
  }

  const body = await readBody(event);

  const [updated] = await db
    .update(flows)
    .set({
      name: body.name !== undefined ? body.name : undefined,
      description: body.description !== undefined ? body.description : undefined,
      triggerType: body.triggerType !== undefined ? body.triggerType : undefined,
      triggerKeywords: body.triggerKeywords !== undefined ? body.triggerKeywords : undefined,
      nodes: body.nodes !== undefined ? body.nodes : undefined,
      edges: body.edges !== undefined ? body.edges : undefined,
      active: body.active !== undefined ? body.active : undefined,
      updatedAt: new Date(),
    })
    .where(eq(flows.id, id))
    .returning();

  if (!updated) {
    throw createError({ statusCode: 404, statusMessage: 'Fluxo não encontrado' });
  }

  // Telemetria natural no Aptabase
  await trackServerEvent('Fluxo Executado', {
    'Ação': 'Atualização de Nós e Conexões',
    'Nome do Fluxo': updated.name,
    'Total de Nós': updated.nodes.length,
    'Total de Conexões': updated.edges.length,
    'Status Ativo': updated.active ? 'Sim' : 'Não',
  });

  return {
    success: true,
    flow: updated,
  };
});
