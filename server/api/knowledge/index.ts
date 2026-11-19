import { defineEventHandler, readBody } from 'h3';
import { db } from '~~/server/db';
import { knowledgeDocuments } from '~~/server/db/schema';
import { eq, desc } from 'drizzle-orm';
import { searchKnowledgeBase } from '~~/server/utils/rag';

export default defineEventHandler(async (event) => {
  const tenantId = '00000000-0000-0000-0000-000000000001';

  // Garante que o seed de documentos padrão foi executado
  await searchKnowledgeBase('teste', 1);

  if (event.method === 'GET') {
    const list = await db
      .select()
      .from(knowledgeDocuments)
      .where(eq(knowledgeDocuments.tenantId, tenantId))
      .orderBy(desc(knowledgeDocuments.createdAt));

    return {
      success: true,
      documents: list,
    };
  }

  if (event.method === 'POST') {
    const body = await readBody(event);
    const [inserted] = await db
      .insert(knowledgeDocuments)
      .values({
        tenantId,
        title: body.title,
        category: body.category || 'geral',
        content: body.content,
        isActive: true,
      })
      .returning();

    return {
      success: true,
      document: inserted,
    };
  }
});
