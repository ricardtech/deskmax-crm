import { defineEventHandler } from 'h3';
import { db } from '~~/server/db';
import { users } from '~~/server/db/schema';
import { eq } from 'drizzle-orm';

export default defineEventHandler(async (event) => {
  const tenantId = '00000000-0000-0000-0000-000000000001';

  let list = await db
    .select({
      id: users.id,
      name: users.name,
      email: users.email,
      role: users.role,
      avatarUrl: users.avatarUrl,
      online: users.online,
    })
    .from(users)
    .where(eq(users.tenantId, tenantId));

  // Se não houver usuários cadastrados no tenant, inicializa com o atendente principal
  if (list.length === 0) {
    const defaultUser = {
      tenantId,
      name: 'Alax Ricard',
      email: 'alaxricard@ricardtech.com.br',
      passwordHash: 'argon2_dummy_hash_for_dev',
      role: 'admin',
      online: true,
      active: true,
    };

    const [inserted] = await db.insert(users).values(defaultUser).returning();
    list = [
      {
        id: inserted.id,
        name: inserted.name,
        email: inserted.email,
        role: inserted.role,
        avatarUrl: inserted.avatarUrl,
        online: inserted.online,
      },
    ];
  }

  return {
    success: true,
    users: list,
  };
});
