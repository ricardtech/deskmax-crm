import { pgTable, uuid, varchar, text, boolean, integer, timestamp } from 'drizzle-orm/pg-core';
import { tenants } from './tenants';
import { contacts } from './contacts';
import { users } from './users';
import { queues } from './queues';
import { whatsappInstances } from './whatsapp_instances';

export const tickets = pgTable('tickets', {
  id: uuid('id').defaultRandom().primaryKey(),
  tenantId: uuid('tenant_id').references(() => tenants.id, { onDelete: 'cascade' }).notNull(),
  contactId: uuid('contact_id').references(() => contacts.id, { onDelete: 'cascade' }).notNull(),
  userId: uuid('user_id').references(() => users.id, { onDelete: 'set null' }), // Atendente atual
  queueId: uuid('queue_id').references(() => queues.id, { onDelete: 'set null' }), // Fila atual
  whatsappId: uuid('whatsapp_id').references(() => whatsappInstances.id, { onDelete: 'cascade' }).notNull(),
  protocol: varchar('protocol', { length: 50 }).notNull(),
  status: varchar('status', { length: 30 }).default('pending').notNull(), // pending, open, closed
  unreadMessages: integer('unread_messages').default(0).notNull(),
  lastMessage: text('last_message'),
  lastMessageAt: timestamp('last_message_at', { withTimezone: true }).defaultNow().notNull(),
  isAiHandled: boolean('is_ai_handled').default(false).notNull(), // Atendido por Brain.IA
  closedAt: timestamp('closed_at', { withTimezone: true }),
  createdAt: timestamp('created_at', { withTimezone: true }).defaultNow().notNull(),
  updatedAt: timestamp('updated_at', { withTimezone: true }).defaultNow().notNull(),
});
