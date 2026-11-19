import { eventHub, type ChatServerEvent } from '~~/server/utils/eventHub';

export default defineEventHandler(async (event) => {
  const query = getQuery(event);
  const tenantId = (query.tenantId as string) || '';

  // Configurar headers para Server-Sent Events (SSE)
  setHeader(event, 'Content-Type', 'text/event-stream');
  setHeader(event, 'Cache-Control', 'no-cache, no-transform');
  setHeader(event, 'Connection', 'keep-alive');
  setHeader(event, 'X-Accel-Buffering', 'no'); // Para evitar buffering do Nginx/Traefik

  const res = event.node.res;

  // Enviar evento inicial de boas-vindas / heartbeat
  res.write(`data: ${JSON.stringify({ type: 'connected', timestamp: new Date().toISOString() })}\n\n`);

  // Subscrição aos eventos do Hub
  const unsubscribe = eventHub.subscribe((evt: ChatServerEvent) => {
    // Filtrar por inquilino (tenant) se especificado
    if (tenantId && evt.tenantId !== tenantId) return;

    res.write(`data: ${JSON.stringify(evt)}\n\n`);
  });

  // Heartbeat a cada 20 segundos para manter a conexão viva através de proxies reversos
  const heartbeatTimer = setInterval(() => {
    if (!res.writableEnded) {
      res.write(': heartbeat\n\n');
    }
  }, 20000);

  // Limpeza na desconexão do cliente
  event.node.req.on('close', () => {
    clearInterval(heartbeatTimer);
    unsubscribe();
  });
});
