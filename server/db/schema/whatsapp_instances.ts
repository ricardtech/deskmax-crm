import { pgTable, uuid, varchar, text, boolean, timestamp, jsonb } from 'drizzle-orm/pg-core';
import { tenants } from './tenants';

export const whatsappInstances = pgTable('whatsapp_instances', {
  id: uuid('id').defaultRandom().primaryKey(),
  tenantId: uuid('tenant_id').references(() => tenants.id, { onDelete: 'cascade' }).notNull(),
  name: varchar('name', { length: 100 }).notNull(),
  instanceKey: varchar('instance_key', { length: 150 }).notNull().unique(), // Nome na Evolution API
  token: varchar('token', { length: 255 }).notNull(), // Hash de autenticação
  phone: varchar('phone', { length: 30 }),
  status: varchar('status', { length: 50 }).default('close').notNull(), // open, connecting, close
  qrcode: text('qrcode'),
  profilePictureUrl: text('profile_picture_url'),
  isDefault: boolean('is_default').default(false).notNull(),
  isAiEnabled: boolean('is_ai_enabled').default(false).notNull(),
  webhookConfig: jsonb('webhook_config'),
  lastConnectedAt: timestamp('last_connected_at', { withTimezone: true }),
  createdAt: timestamp('created_at', { withTimezone: true }).defaultNow().notNull(),
  updatedAt: timestamp('updated_at', { withTimezone: true }).defaultNow().notNull(),
});
