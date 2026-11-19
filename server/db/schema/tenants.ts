import { pgTable, uuid, varchar, text, boolean, timestamp, jsonb } from 'drizzle-orm/pg-core';

export const tenants = pgTable('tenants', {
  id: uuid('id').defaultRandom().primaryKey(),
  name: varchar('name', { length: 255 }).notNull(),
  document: varchar('document', { length: 30 }), // CNPJ ou CPF
  email: varchar('email', { length: 255 }),
  phone: varchar('phone', { length: 30 }),
  plan: varchar('plan', { length: 50 }).default('pro').notNull(),
  maxConnections: varchar('max_connections', { length: 10 }).default('5'),
  maxUsers: varchar('max_users', { length: 10 }).default('10'),
  active: boolean('active').default(true).notNull(),
  settings: jsonb('settings').$type<{
    antiBan?: {
      minIntervalSeconds: number;
      maxIntervalSeconds: number;
      businessHoursOnly: boolean;
      startHour: string;
      endHour: string;
      autoStopOnSpamReport: boolean;
    };
    aiSettings?: {
      defaultProvider: string;
      defaultModel: string;
      temperature: number;
    };
  }>(),
  createdAt: timestamp('created_at', { withTimezone: true }).defaultNow().notNull(),
  updatedAt: timestamp('updated_at', { withTimezone: true }).defaultNow().notNull(),
});
