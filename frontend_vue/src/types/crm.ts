export interface DashboardQueueStat {
  queueId: string;
  queueName: string;
  color: string;
  count: number;
}

export interface DashboardMetrics {
  openTickets: number;
  pendingTickets: number;
  closedTickets: number;
  aiHandledTickets: number;
  totalContacts: number;
  optOutContacts: number;
  connectedDevices: number;
  totalDevices: number;
  kanbanCardsCount: number;
  pipelineValue: number;
  queueDistribution: DashboardQueueStat[];
}

export interface ContactItem {
  id: string;
  tenantId: string;
  name: string;
  number: string;
  email?: string | null;
  document?: string | null;
  optOut: boolean;
  tags: string[];
  extraInfo?: Record<string, unknown>;
  createdAt: string;
  updatedAt: string;
}

export interface InstanceItem {
  id: string;
  tenantId: string;
  name: string;
  instanceKey: string;
  phone?: string | null;
  status: string;
  qrcode?: string | null;
  isDefault: boolean;
  isAiEnabled: boolean;
  lastConnectedAt?: string | null;
  createdAt: string;
  updatedAt: string;
}

export interface KnowledgeDoc {
  id: string;
  tenantId: string;
  title: string;
  category: string;
  content: string;
  isActive: boolean;
  hitCount: number;
  createdAt: string;
  updatedAt: string;
}

export interface QueueRecord {
  id: string;
  tenantId: string;
  name: string;
  color: string;
  greetingMessage?: string | null;
  outOfHoursMessage?: string | null;
  order: number;
}

export interface QuickReplyRecord {
  id: string;
  tenantId: string;
  shortcut: string;
  title: string;
  message: string;
}
