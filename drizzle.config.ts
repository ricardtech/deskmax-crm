import { defineConfig } from 'drizzle-kit';

export default defineConfig({
  schema: './server/db/schema/index.ts',
  out: './server/db/migrations',
  dialect: 'postgresql',
  dbCredentials: {
    url: process.env.DATABASE_URL || 'postgresql://ricardchat_admin:UJDDmg8wIYa2j_5SshvQM1vOcp-afbYU@127.0.0.1:5432/ricardtech_chat',
  },
});
