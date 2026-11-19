import { pgTable, uuid, varchar, text, boolean, timestamp, jsonb } from 'drizzle-orm/pg-core';
import { tenants } from './tenants';
import { tickets } from './tickets';
import { contacts } from './contacts';

export const messages = pgTable('messages', {
  id: uuid('id').defaultRandom().primaryKey(),
  tenantId: uuid('tenant_id').references(() => tenants.id, { onDelete: 'cascade' }).notNull(),
  ticketId: uuid('ticket_id').references(() => tickets.id, { onDelete: 'cascade' }).notNull(),
  contactId: uuid('contact_id').references(() => contacts.id, { onDelete: 'cascade' }).notNull(),
  messageId: varchar('message_id', { length: 150 }).notNull(), // ID original do WhatsApp/Evolution
  fromMe: boolean('from_me').default(false).notNull(),
  body: text('body').notNull(),
  mediaType: varchar('media_type', { length: 30 }).default('chat').notNull(), // chat, image, audio, video, document
  mediaUrl: text('media_url'),
  status: varchar('status', { length: 30 }).default('pending').notNull(), // pending, sent, delivered, read, failed
  ack: varchar('ack', { length: 10 }).default('0'), // 0: pendente, 1: servidor, 2: entregue, 3: lida
  isAiGenerated: boolean('is_ai_generated').default(false).notNull(),
  aiMetadata: jsonb('ai_metadata').$type<{
    provider?: string;
    model?: string;
    tokens?: number;
    responseTimeMs?: number;
  }>(),
  createdAt: timestamp('created_at', { withTimezone: true }).defaultNow().notNull(),
  updatedAt: timestamp('updated_at', { withTimezone: true }).defaultNow().notNull(),
});
