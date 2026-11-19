import { pgTable, uuid, varchar, text, boolean, integer, timestamp, jsonb } from 'drizzle-orm/pg-core';
import { tenants } from './tenants';

export const knowledgeDocuments = pgTable('knowledge_documents', {
  id: uuid('id').defaultRandom().primaryKey(),
  tenantId: uuid('tenant_id').references(() => tenants.id, { onDelete: 'cascade' }).notNull(),
  title: varchar('title', { length: 255 }).notNull(),
  category: varchar('category', { length: 100 }).default('geral').notNull(),
  content: text('content').notNull(), // Texto para ingestão
  searchVector: text('search_vector'), // tsvector para Full-Text Search em português
  isActive: boolean('is_active').default(true).notNull(),
  hitCount: integer('hit_count').default(0).notNull(), // Vezes que foi consultado pela IA
  metadata: jsonb('metadata').$type<Record<string, string | number | boolean>>().default({}),
  createdAt: timestamp('created_at', { withTimezone: true }).defaultNow().notNull(),
  updatedAt: timestamp('updated_at', { withTimezone: true }).defaultNow().notNull(),
});
