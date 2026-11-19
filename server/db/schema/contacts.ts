import { pgTable, uuid, varchar, text, boolean, timestamp, jsonb } from 'drizzle-orm/pg-core';
import { tenants } from './tenants';
import { users } from './users';

export const contacts = pgTable('contacts', {
  id: uuid('id').defaultRandom().primaryKey(),
  tenantId: uuid('tenant_id').references(() => tenants.id, { onDelete: 'cascade' }).notNull(),
  walletUserId: uuid('wallet_user_id').references(() => users.id, { onDelete: 'set null' }), // Vendedor/Dono da Carteira
  name: varchar('name', { length: 255 }).notNull(),
  number: varchar('number', { length: 50 }).notNull(), // Telefone internacional E.164
  email: varchar('email', { length: 255 }),
  document: varchar('document', { length: 30 }), // CPF/CNPJ
  profilePicUrl: text('profile_pic_url'),
  isGroup: boolean('is_group').default(false).notNull(),
  optOut: boolean('opt_out').default(false).notNull(), // Proteção STOP / LGPD anti-spam
  optOutAt: timestamp('opt_out_at', { withTimezone: true }),
  tags: jsonb('tags').$type<string[]>().default([]),
  extraInfo: jsonb('extra_info').$type<Record<string, string | number | boolean>>().default({}),
  createdAt: timestamp('created_at', { withTimezone: true }).defaultNow().notNull(),
  updatedAt: timestamp('updated_at', { withTimezone: true }).defaultNow().notNull(),
});
