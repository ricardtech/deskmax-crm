import { drizzle } from 'drizzle-orm/postgres-js';
import postgres from 'postgres';
import * as schema from './schema';

const connectionString =
  process.env.DATABASE_URL ||
  'postgresql://ricardchat_admin:UJDDmg8wIYa2j_5SshvQM1vOcp-afbYU@127.0.0.1:5432/ricardtech_chat';

// Cliente Postgres otimizado para alta performance e failover
const client = postgres(connectionString, {
  max: 15,
  idle_timeout: 30,
  connect_timeout: 10,
});

export const db = drizzle(client, { schema });
export { schema };
