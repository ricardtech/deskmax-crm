import { drizzle } from 'drizzle-orm/postgres-js';
import postgres from 'postgres';
import * as schema from './schema';

function createDb() {
  const connectionString = process.env.DATABASE_URL;
  if (!connectionString) {
    throw new Error('[DeskMax] DATABASE_URL é obrigatória e não foi configurada.');
  }

  // Cliente Postgres otimizado para alta performance e failover
  const client = postgres(connectionString, {
    max: 15,
    idle_timeout: 30,
    connect_timeout: 10,
  });

  return drizzle(client, { schema });
}

type Database = ReturnType<typeof createDb>;

let database: Database | null = null;

// Inicialização preguiçosa: permite build sem banco e falha com mensagem clara em runtime.
export const db: Database = new Proxy({} as Database, {
  get(_target, property) {
    if (!database) {
      database = createDb();
    }
    const value = Reflect.get(database, property, database);
    return typeof value === 'function' ? value.bind(database) : value;
  },
});

export { schema };
