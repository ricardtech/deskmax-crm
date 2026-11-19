import { pgTable, uuid, varchar, text, integer, timestamp, jsonb } from 'drizzle-orm/pg-core';
import { tenants } from './tenants';
import { whatsappInstances } from './whatsapp_instances';

export const campaigns = pgTable('campaigns', {
  id: uuid('id').defaultRandom().primaryKey(),
  tenantId: uuid('tenant_id').references(() => tenants.id, { onDelete: 'cascade' }).notNull(),
  whatsappId: uuid('whatsapp_id').references(() => whatsappInstances.id, { onDelete: 'cascade' }).notNull(),
  name: varchar('name', { length: 255 }).notNull(),
  messageTemplate: text('message_template').notNull(),
  status: varchar('status', { length: 30 }).default('draft').notNull(), // draft, scheduled, running, paused, completed, cancelled
  scheduledFor: timestamp('scheduled_for', { withTimezone: true }),
  totalContacts: integer('total_contacts').default(0).notNull(),
  sentContacts: integer('sent_contacts').default(0).notNull(),
  failedContacts: integer('failed_contacts').default(0).notNull(),
  antiBanConfig: jsonb('anti_ban_config').$type<{
    minDelaySeconds: number; // Ex: 10
    maxDelaySeconds: number; // Ex: 45 (jitter aleatório humano)
    respectBusinessHours: boolean;
    stopOnBlockThreshold: number;
  }>(),
  createdAt: timestamp('created_at', { withTimezone: true }).defaultNow().notNull(),
  updatedAt: timestamp('updated_at', { withTimezone: true }).defaultNow().notNull(),
});
