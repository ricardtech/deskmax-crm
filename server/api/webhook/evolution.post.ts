import { eq, and, desc } from 'drizzle-orm';
import { db } from '~~/server/db';
import {
  whatsappInstances,
  contacts,
  tickets,
  messages,
  tenants,
} from '~~/server/db/schema';
import { isOptOutMessage } from '~~/server/utils/antiban';
import { eventHub } from '~~/server/utils/eventHub';
import { trackServerEvent, trackServerError } from '~~/server/utils/telemetry';
import { generateAIResponse } from '~~/server/utils/ai';
import { sendEvolutionTextMessage } from '~~/server/utils/evolution';

export default defineEventHandler(async (event) => {
  const body = await readBody(event);
  if (!body || !body.event) {
    return { status: 'ignored', reason: 'No event specified' };
  }

  const eventName = body.event;
  const instanceKey = body.instance;

  try {
    // 1. Localizar a instância vinculada no banco de dados
    const [instance] = await db
      .select()
      .from(whatsappInstances)
      .where(eq(whatsappInstances.instanceKey, instanceKey))
      .limit(1);

    if (!instance) {
      // Se a instância ainda não estiver cadastrada no banco, buscar um tenant padrão
      const [defaultTenant] = await db.select().from(tenants).limit(1);
      if (!defaultTenant) return { status: 'skipped', reason: 'No tenant found' };
    }

    const tenantId = instance?.tenantId;

    // 2. Tratar eventos de Conexão e QR Code
    if (eventName === 'CONNECTION_UPDATE') {
      const state = body.data?.state || body.data?.status || 'close';
      if (instance) {
        await db
          .update(whatsappInstances)
          .set({
            status: state,
            lastConnectedAt: state === 'open' ? new Date() : instance.lastConnectedAt,
            updatedAt: new Date(),
          })
          .where(eq(whatsappInstances.id, instance.id));
      }

      await trackServerEvent('Conexão do WhatsApp', {
        'Status': state === 'open' ? 'Conectado' : state === 'connecting' ? 'Autenticando' : 'Desconectado',
        'Instância': instanceKey,
      });

      if (tenantId) {
        eventHub.emit('instance:status', tenantId, {
          instanceKey,
          status: state,
        });
      }
      return { status: 'ok', event: eventName };
    }

    if (eventName === 'QRCODE_UPDATED') {
      const qrcode = body.data?.qrcode?.base64 || body.data?.base64;
      if (instance && qrcode) {
        await db
          .update(whatsappInstances)
          .set({ qrcode, status: 'connecting', updatedAt: new Date() })
          .where(eq(whatsappInstances.id, instance.id));

        if (tenantId) {
          eventHub.emit('instance:status', tenantId, {
            instanceKey,
            status: 'connecting',
            hasQrCode: true,
          });
        }
      }
      return { status: 'ok', event: eventName };
    }

    // 3. Tratar Mensagens Recebidas / Enviadas (MESSAGES_UPSERT)
    if (eventName === 'MESSAGES_UPSERT' && body.data) {
      const msgData = body.data;
      const key = msgData.key || {};
      const fromMe = Boolean(key.fromMe);
      const rawNumber = key.remoteJid ? key.remoteJid.replace('@s.whatsapp.net', '') : '';
      const isGroup = Boolean(key.remoteJid && key.remoteJid.includes('@g.us'));

      // Ignorar status e mensagens de grupo se preferir
      if (!rawNumber || rawNumber === 'status' || isGroup) {
        return { status: 'skipped', reason: 'Ignored source' };
      }

      const pushName = msgData.pushName || 'Contato WhatsApp';
      const messageBody =
        msgData.message?.conversation ||
        msgData.message?.extendedTextMessage?.text ||
        msgData.message?.imageMessage?.caption ||
        msgData.message?.videoMessage?.caption ||
        msgData.message?.documentMessage?.caption ||
        (msgData.message?.imageMessage ? '[Imagem]' : '') ||
        (msgData.message?.audioMessage ? '[Áudio]' : '') ||
        (msgData.message?.documentMessage ? '[Documento]' : '') ||
        '[Mensagem]';

      if (!tenantId) return { status: 'skipped', reason: 'Tenant missing' };

      // Localizar ou Criar Contato
      let [contact] = await db
        .select()
        .from(contacts)
        .where(and(eq(contacts.tenantId, tenantId), eq(contacts.number, rawNumber)))
        .limit(1);

      const hasOptOut = isOptOutMessage(messageBody);

      if (!contact) {
        const [newContact] = await db
          .insert(contacts)
          .values({
            tenantId,
            name: pushName,
            number: rawNumber,
            optOut: hasOptOut,
            optOutAt: hasOptOut ? new Date() : null,
          })
          .returning();
        contact = newContact;
      } else if (hasOptOut && !contact.optOut) {
        // Atualizar contato para opt-out STOP
        await db
          .update(contacts)
          .set({ optOut: true, optOutAt: new Date(), updatedAt: new Date() })
          .where(eq(contacts.id, contact.id));

        await trackServerEvent('Proteção Anti-Ban', {
          'Motivo': 'Contato ativou Opt-Out (STOP) pelo WhatsApp',
          'Instância': instanceKey,
        });
      }

      // Localizar Ticket Aberto ou Pendente
      let [ticket] = await db
        .select()
        .from(tickets)
        .where(
          and(
            eq(tickets.tenantId, tenantId),
            eq(tickets.contactId, contact.id),
            eq(tickets.status, 'open')
          )
        )
        .limit(1);

      if (!ticket) {
        const [pendingTicket] = await db
          .select()
          .from(tickets)
          .where(
            and(
              eq(tickets.tenantId, tenantId),
              eq(tickets.contactId, contact.id),
              eq(tickets.status, 'pending')
            )
          )
          .limit(1);

        ticket = pendingTicket;
      }

      // Se não houver ticket ativo, cria novo ticket
      if (!ticket) {
        const protocol = `${new Date().getFullYear()}${Date.now().toString().slice(-6)}`;
        const [newTicket] = await db
          .insert(tickets)
          .values({
            tenantId,
            contactId: contact.id,
            whatsappId: instance.id,
            protocol,
            status: fromMe ? 'open' : 'pending',
            lastMessage: messageBody,
            lastMessageAt: new Date(),
            unreadMessages: fromMe ? 0 : 1,
          })
          .returning();
        ticket = newTicket;

        eventHub.emit('ticket:new', tenantId, {
          ticket: newTicket,
          contact,
        });
      } else {
        // Atualizar ticket existente
        await db
          .update(tickets)
          .set({
            lastMessage: messageBody,
            lastMessageAt: new Date(),
            unreadMessages: fromMe ? ticket.unreadMessages : ticket.unreadMessages + 1,
            updatedAt: new Date(),
          })
          .where(eq(tickets.id, ticket.id));

        eventHub.emit('ticket:update', tenantId, {
          ticketId: ticket.id,
          lastMessage: messageBody,
          lastMessageAt: new Date(),
        });
      }

      // Determinar tipo de mídia
      let mediaType = 'chat';
      let mediaUrl: string | undefined = undefined;

      if (msgData.message?.imageMessage) mediaType = 'image';
      else if (msgData.message?.audioMessage) mediaType = 'audio';
      else if (msgData.message?.videoMessage) mediaType = 'video';
      else if (msgData.message?.documentMessage) mediaType = 'document';

      // Salvar a mensagem no banco
      const messageId = key.id || `msg-${Date.now()}`;
      const [savedMessage] = await db
        .insert(messages)
        .values({
          tenantId,
          ticketId: ticket.id,
          contactId: contact.id,
          messageId,
          fromMe,
          body: messageBody,
          mediaType,
          mediaUrl,
          status: fromMe ? 'sent' : 'delivered',
          ack: fromMe ? '1' : '2',
        })
        .returning();

      // Notificar os atendentes conectados em tempo real via SSE
      eventHub.emit('message:new', tenantId, {
        message: savedMessage,
        ticketId: ticket.id,
        contactName: contact.name,
      });

      // Se a mensagem veio do cliente e o atendimento estiver atribuído à Brain.IA, gera resposta autônoma
      if (!fromMe && ticket.isAiHandled && !contact.optOut && messageBody) {
        // Dispara de forma assíncrona para não prender o tempo de resposta do webhook
        (async () => {
          try {
            const aiResult = await generateAIResponse({
              userMessage: messageBody,
              contactName: contact.name,
            });

            // Se a IA determinou Handoff para atendente humano
            if (aiResult.shouldHandoff) {
              await db
                .update(tickets)
                .set({
                  isAiHandled: false,
                  status: 'pending',
                  updatedAt: new Date(),
                })
                .where(eq(tickets.id, ticket.id));

              // Envia aviso de transição para o cliente
              await sendEvolutionTextMessage({
                instanceKey: instance.instanceKey,
                recipientNumber: contact.number,
                text: aiResult.text,
                simulateTypingSeconds: 2,
              });

              eventHub.emit('ticket:update', tenantId, {
                ticketId: ticket.id,
                isAiHandled: false,
                status: 'pending',
                handoffReason: aiResult.handoffReason,
              });
            } else {
              // Resposta normal da IA enviada via WhatsApp
              const sendRes = await sendEvolutionTextMessage({
                instanceKey: instance.instanceKey,
                recipientNumber: contact.number,
                text: aiResult.text,
                simulateTypingSeconds: 3,
              });

              const [aiMessage] = await db
                .insert(messages)
                .values({
                  tenantId,
                  ticketId: ticket.id,
                  contactId: contact.id,
                  messageId: sendRes.messageId,
                  fromMe: true,
                  body: aiResult.text,
                  mediaType: 'chat',
                  status: 'sent',
                  ack: '1',
                })
                .returning();

              await db
                .update(tickets)
                .set({
                  lastMessage: aiResult.text,
                  lastMessageAt: new Date(),
                  updatedAt: new Date(),
                })
                .where(eq(tickets.id, ticket.id));

              eventHub.emit('message:new', tenantId, {
                message: aiMessage,
                ticketId: ticket.id,
                contactName: contact.name,
              });
            }
          } catch (aiErr) {
            console.error('[Brain.IA] Erro ao responder automaticamente:', aiErr);
          }
        })();
      }

      return { status: 'ok', messageId: savedMessage.id };
    }

    // 4. Tratar Atualização de Status da Mensagem (MESSAGES_UPDATE / ACKs)
    if (eventName === 'MESSAGES_UPDATE' && Array.isArray(body.data)) {
      if (tenantId) {
        for (const update of body.data) {
          const msgId = update.key?.id;
          const status = update.status || 'READ';
          const ack = String(update.update?.status || '3');

          if (msgId) {
            await db
              .update(messages)
              .set({ status, ack, updatedAt: new Date() })
              .where(eq(messages.messageId, msgId));

            eventHub.emit('message:ack', tenantId, {
              messageId: msgId,
              status,
              ack,
            });
          }
        }
      }
      return { status: 'ok', event: eventName };
    }

    return { status: 'ignored', event: eventName };
  } catch (error) {
    await trackServerError(error, {
      rota: 'Webhook Evolution',
      severidade: 'error',
    });
    return { status: 'error', message: (error as Error).message };
  }
});
