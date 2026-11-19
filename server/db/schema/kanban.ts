import { pgTable, uuid, varchar, integer, numeric, timestamp, jsonb } from 'drizzle-orm/pg-core';
import { tenants } from './tenants';
import { tickets } from './tickets';
import { contacts } from './contacts';
import { users } from './users';

export const kanbanLanes = pgTable('kanban_lanes', {
  id: uuid('id').defaultRandom().primaryKey(),
  tenantId: uuid('tenant_id').references(() => tenants.id, { onDelete: 'cascade' }).notNull(),
  title: varchar('title', { length: 100 }).notNull(),
  color: varchar('color', { length: 20 }).default('#3b82f6').notNull(),
  position: integer('position').default(0).notNull(),
  createdAt: timestamp('created_at', { withTimezone: true }).defaultNow().notNull(),
  updatedAt: timestamp('updated_at', { withTimezone: true }).defaultNow().notNull(),
});

export const kanbanCards = pgTable('kanban_cards', {
  id: uuid('id').defaultRandom().primaryKey(),
  tenantId: uuid('tenant_id').references(() => tenants.id, { onDelete: 'cascade' }).notNull(),
  laneId: uuid('lane_id').references(() => kanbanLanes.id, { onDelete: 'cascade' }).notNull(),
  ticketId: uuid('ticket_id').references(() => tickets.id, { onDelete: 'set null' }),
  contactId: uuid('contact_id').references(() => contacts.id, { onDelete: 'cascade' }).notNull(),
  userId: uuid('user_id').references(() => users.id, { onDelete: 'set null' }), // Responsável pela oportunidade
  title: varchar('title', { length: 255 }).notNull(),
  value: numeric('value', { precision: 12, scale: 2 }).default('0.00').notNull(),
  position: integer('position').default(0).notNull(),
  tags: jsonb('tags').$type<string[]>().default([]),
  expectedCloseAt: timestamp('expected_close_at', { withTimezone: true }),
  createdAt: timestamp('created_at', { withTimezone: true }).defaultNow().notNull(),
  updatedAt: timestamp('updated_at', { withTimezone: true }).defaultNow().notNull(),
});
