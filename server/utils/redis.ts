import Redis from 'ioredis';

const redisUrl =
  process.env.REDIS_URL ||
  'redis://:QRsXnQOFMh1puQHaLtil@redis-central-faqd0p:6379/6';

let redisClient: Redis | null = null;

export function getRedisClient(): Redis {
  if (redisClient) return redisClient;

  redisClient = new Redis(redisUrl, {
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
