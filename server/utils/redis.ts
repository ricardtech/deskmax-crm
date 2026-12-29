import Redis from 'ioredis';

let redisClient: Redis | null = null;

function getRedisUrl(): string {
  const redisUrl = process.env.REDIS_URL;
  if (!redisUrl) {
    throw new Error('[DeskMax] REDIS_URL é obrigatória e não foi configurada.');
  }
  return redisUrl;
}

export function getRedisClient(): Redis {
  if (redisClient) return redisClient;

  redisClient = new Redis(getRedisUrl(), {
    maxRetriesPerRequest: 3,
    enableReadyCheck: false,
    retryStrategy(times) {
      const delay = Math.min(times * 200, 2000);
      return delay;
    },
    lazyConnect: true,
  });

  redisClient.on('error', (err) => {
    // Fail-safe silencioso para não interromper a aplicação caso o Redis esteja temporariamente inacessível
    console.warn('[Redis Central] Aviso de conexão:', err.message);
  });

  return redisClient;
}
