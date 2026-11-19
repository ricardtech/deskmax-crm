import { pgTable, uuid, varchar, text, integer, timestamp, jsonb } from 'drizzle-orm/pg-core';
import { tenants } from './tenants';

export const queues = pgTable('queues', {
  id: uuid('id').defaultRandom().primaryKey(),
  tenantId: uuid('tenant_id').references(() => tenants.id, { onDelete: 'cascade' }).notNull(),
  name: varchar('name', { length: 100 }).notNull(),
  color: varchar('color', { length: 20 }).default('#3b82f6').notNull(),
  greetingMessage: text('greeting_message'),
  outOfHoursMessage: text('out_of_hours_message'),
  schedules: jsonb('schedules').$type<Array<{
    day: number; // 0-6 (domingo a sábado)
    start: string; // "08:00"
    end: string; // "18:00"
  }>>(),
  order: integer('order').default(0).notNull(),
  createdAt: timestamp('created_at', { withTimezone: true }).defaultNow().notNull(),
  updatedAt: timestamp('updated_at', { withTimezone: true }).defaultNow().notNull(),
});
