import { pgTable, uuid, varchar, text, boolean, timestamp, jsonb } from 'drizzle-orm/pg-core';
import { tenants } from './tenants';

export interface FlowNode {
  id: string;
  type: 'start' | 'message' | 'menu' | 'condition' | 'transfer' | 'followup' | 'media';
  position: { x: number; y: number };
  data: {
    label: string;
    text?: string;
    options?: Array<{ id: string; label: string; value: string }>;
    conditionType?: 'business_hours' | 'has_tag' | 'opt_out';
    queueId?: string;
    userId?: string;
    delayMinutes?: number;
    mediaUrl?: string;
    mediaType?: string;
  };
}

export interface FlowEdge {
  id: string;
  source: string;
  target: string;
  sourceHandle?: string;
  targetHandle?: string;
  label?: string;
}

export const flows = pgTable('flows', {
  id: uuid('id').defaultRandom().primaryKey(),
  tenantId: uuid('tenant_id').references(() => tenants.id, { onDelete: 'cascade' }).notNull(),
  name: varchar('name', { length: 255 }).notNull(),
  description: text('description'),
  triggerType: varchar('trigger_type', { length: 50 }).default('new_conversation').notNull(), // new_conversation, keyword, manual, follow_up
  triggerKeywords: jsonb('trigger_keywords').$type<string[]>().default([]).notNull(),
  nodes: jsonb('nodes').$type<FlowNode[]>().default([]).notNull(),
  edges: jsonb('edges').$type<FlowEdge[]>().default([]).notNull(),
  active: boolean('active').default(true).notNull(),
  createdAt: timestamp('created_at', { withTimezone: true }).defaultNow().notNull(),
  updatedAt: timestamp('updated_at', { withTimezone: true }).defaultNow().notNull(),
});
