import { apiFetch } from '../api/client';
import { ref, onMounted, onUnmounted, computed } from 'vue';

export interface Ticket {
  id: string;
  protocol: string;
  status: 'pending' | 'open' | 'closed';
  unreadMessages: number;
  lastMessage: string | null;
  lastMessageAt: string;
  isAiHandled: boolean;
  contact: {
    id: string;
    name: string;
    number: string;
    profilePicUrl: string | null;
    optOut: boolean;
    tags: string[];
  };
  user: {
    id: string;
    name: string;
    avatarUrl: string | null;
  } | null;
  queue: {
    id: string;
    name: string;
    color: string;
  } | null;
  whatsapp: {
    id: string;
    name: string;
    status: string;
  };
}

export interface Message {
  id: string;
  ticketId: string;
  messageId?: string;
  fromMe: boolean;
  body: string;
  mediaType: string;
  mediaUrl: string | null;
  status: string;
  ack: string;
  createdAt: string;
}

export interface QueueItem {
  id: string;
  name: string;
  color: string;
  order: number;
}

export interface UserItem {
  id: string;
  name: string;
  email: string;
  role: string;
  avatarUrl: string | null;
  online: boolean;
}

export interface QuickReplyItem {
  id: string;
  shortcut: string;
  title: string;
  message: string;
}

export interface AntiBanInfo {
  healthScore: number;
  riskLevel: string;
  riskColor: string;
  jitterMin: number;
  jitterMax: number;
  maxPerMinute: number;
  currentUsageLastMinute: number;
  businessHours: {
    enabled: boolean;
    range: string;
    isWithin: boolean;
  };
  optOut: {
    totalDetected: number;
    keywords: string[];
    status: string;
  };
  protectionFeatures: Array<{ name: string; desc: string; active: boolean }>;
}

export function useChat() {
  const tickets = ref<Ticket[]>([]);
  const currentTicket = ref<Ticket | null>(null);
  const messages = ref<Message[]>([]);
  const currentStatusTab = ref<'open' | 'pending' | 'closed'>('open');
  const selectedQueueFilter = ref<string>('all'); // 'all' ou queueId
  const isLoading = ref(false);
  const isSending = ref(false);
  const isGeneratingAi = ref(false);
  const errorMessage = ref('');
  const antiBanWarning = ref('');

  const queues = ref<QueueItem[]>([]);
  const users = ref<UserItem[]>([]);
  const quickReplies = ref<QuickReplyItem[]>([]);
  const antiBanStatus = ref<AntiBanInfo | null>(null);

  let eventSource: EventSource | null = null;

  // Filtragem dos tickets por status e por fila
  const filteredTickets = computed(() => {
    return tickets.value.filter((t) => {
      if (selectedQueueFilter.value !== 'all') {
        if (!t.queue || t.queue.id !== selectedQueueFilter.value) {
          return false;
        }
      }
      return true;
    });
  });

  // Carregar lista de tickets da API
  async function fetchTickets() {
    isLoading.value = true;
    try {
      const res = await apiFetch<{ tickets: Ticket[] }>('/api/tickets', {
        query: { status: currentStatusTab.value },
      });
      tickets.value = res.tickets || [];
    } catch (err) {
      console.error('Falha ao carregar tickets:', err);
    } finally {
      isLoading.value = false;
    }
  }

  // Carregar filas para filtros e transferências
  async function fetchQueues() {
    try {
      const res = await apiFetch<{ queues: QueueItem[] }>('/api/queues');
      queues.value = res.queues || [];
    } catch (err) {
      console.error('Falha ao carregar filas:', err);
    }
  }

  // Carregar atendentes para transferências
  async function fetchUsers() {
    try {
      const res = await apiFetch<{ users: UserItem[] }>('/api/users');
      users.value = res.users || [];
    } catch (err) {
      console.error('Falha ao carregar usuários:', err);
    }
  }

  // Carregar respostas rápidas
  async function fetchQuickReplies() {
    try {
      const res = await apiFetch<{ quickReplies: QuickReplyItem[] }>('/api/quick-replies');
      quickReplies.value = res.quickReplies || [];
    } catch (err) {
      console.error('Falha ao carregar respostas rápidas:', err);
    }
  }

  // Carregar dados de Anti-Ban
  async function fetchAntiBanStatus() {
    try {
      const res = await apiFetch<{ antiban: AntiBanInfo }>('/api/antiban/status');
      antiBanStatus.value = res.antiban || null;
    } catch (err) {
      console.error('Falha ao carregar status Anti-Ban:', err);
    }
  }

  // Selecionar um ticket e carregar suas mensagens
  async function selectTicket(ticket: Ticket) {
    currentTicket.value = ticket;
    ticket.unreadMessages = 0;
    antiBanWarning.value = '';

    try {
      const res = await apiFetch<{ messages: Message[] }>(`/api/tickets/${ticket.id}/messages`);
      messages.value = res.messages || [];
    } catch (err) {
      console.error('Falha ao buscar mensagens:', err);
    }
  }

  // Enviar mensagem de texto com proteção Anti-Ban
  async function sendMessage(text: string) {
    if (!currentTicket.value || !text.trim() || isSending.value) return;

    if (currentTicket.value.contact.optOut) {
      antiBanWarning.value = 'Contato com STOP (LGPD) ativo. Envio bloqueado para segurança do chip!';
      return;
    }

    isSending.value = true;
    errorMessage.value = '';
    antiBanWarning.value = '';

    try {
      const res = await apiFetch<{ success: boolean; message: Message }>(
        `/api/tickets/${currentTicket.value.id}/send`,
        {
          method: 'POST',
          body: { text },
        }
      );

      if (res.message) {
        messages.value.push(res.message);
        currentTicket.value.lastMessage = text;
        currentTicket.value.lastMessageAt = new Date().toISOString();
      }
    } catch (err: unknown) {
      const fetchErr = err as { data?: { statusMessage?: string; message?: string } };
      const msg = fetchErr.data?.statusMessage || fetchErr.data?.message || 'Erro ao enviar mensagem';
      if (msg.includes('Anti-Ban') || msg.includes('STOP') || msg.includes('Aguarde')) {
        antiBanWarning.value = msg;
      } else {
        errorMessage.value = msg;
      }
    } finally {
      isSending.value = false;
    }
  }

  // Transferir ticket para outra fila ou atendente
  async function transferTicket(queueId?: string, userId?: string, internalNote?: string) {
    if (!currentTicket.value) return false;

    try {
      await apiFetch(`/api/tickets/${currentTicket.value.id}/transfer`, {
        method: 'POST',
        body: {
          queueId: queueId || undefined,
          userId: userId || undefined,
          internalNote: internalNote || undefined,
        },
      });

      await fetchTickets();
      return true;
    } catch (err) {
      console.error('Erro ao transferir ticket:', err);
      return false;
    }
  }

  // Alternar atendimento entre Brain.IA e Humano
  async function toggleAiHandling() {
    if (!currentTicket.value) return;
    try {
      const res = await apiFetch<{ success: boolean; isAiHandled: boolean }>(
        `/api/tickets/${currentTicket.value.id}/toggle-ai`,
        { method: 'POST' }
      );
      if (res.success) {
        currentTicket.value.isAiHandled = res.isAiHandled;
      }
    } catch (err) {
      console.error('Erro ao alternar IA:', err);
    }
  }

  // Gerar sugestão de resposta com Brain.IA baseada na base de conhecimento
  async function suggestAiResponse(): Promise<string> {
    if (!currentTicket.value) return '';
    isGeneratingAi.value = true;
    try {
      const lastClientMsg = messages.value.slice().reverse().find((m) => !m.fromMe)?.body || currentTicket.value.lastMessage || 'Olá';
      const res = await apiFetch<{ success: boolean; response: { reply?: string; text?: string } }>('/api/ai/ask', {
        method: 'POST',
        body: {
          message: lastClientMsg,
          contactName: currentTicket.value.contact.name,
        },
      });
      return res.response?.reply || res.response?.text || '';
    } catch (err) {
      console.error('Erro ao gerar sugestão de IA:', err);
      return '';
    } finally {
      isGeneratingAi.value = false;
    }
  }

  // Encerrar ticket
  async function closeTicket() {
    if (!currentTicket.value) return;
    try {
      await apiFetch(`/api/tickets/${currentTicket.value.id}/close`, { method: 'POST' });
      currentTicket.value = null;
      await fetchTickets();
    } catch (err) {
      console.error('Erro ao encerrar ticket:', err);
    }
  }

  // Iniciar conexão Server-Sent Events (SSE)
  function initSSE() {
    if (typeof window === 'undefined') return;

    eventSource = new EventSource('/api/events/sse');

    eventSource.onmessage = (event) => {
      try {
        const payload = JSON.parse(event.data);

        // Nova mensagem recebida
        if (payload.type === 'message:new' && payload.data?.message) {
          const newMsg: Message = payload.data.message;

          // Se a mensagem for do ticket aberto no momento, adiciona à lista
          if (currentTicket.value && currentTicket.value.id === newMsg.ticketId) {
            if (!messages.value.some((m) => m.id === newMsg.id || m.messageId === newMsg.id)) {
              messages.value.push(newMsg);
            }
          }

          // Atualizar último texto na lista de tickets
          const targetTicket = tickets.value.find((t) => t.id === newMsg.ticketId);
          if (targetTicket) {
            targetTicket.lastMessage = newMsg.body;
            targetTicket.lastMessageAt = newMsg.createdAt;
            if (!currentTicket.value || currentTicket.value.id !== newMsg.ticketId) {
              targetTicket.unreadMessages += 1;
            }
          }
        }

        // Confirmação de entrega/leitura (ACK)
        if (payload.type === 'message:ack' && payload.data) {
          const { messageId, ack, status } = payload.data;
          const msg = messages.value.find((m) => m.messageId === messageId || m.id === messageId);
          if (msg) {
            msg.ack = ack;
            msg.status = status;
          }
        }

        // Novo ticket
        if (payload.type === 'ticket:new') {
          fetchTickets();
        }
      } catch (e) {
        // Ignora heartbeats ou eventos não-JSON
      }
    };
  }

  onMounted(() => {
    fetchTickets();
    fetchQueues();
    fetchUsers();
    fetchQuickReplies();
    fetchAntiBanStatus();
    initSSE();
  });

  onUnmounted(() => {
    if (eventSource) {
      eventSource.close();
    }
  });

  return {
    tickets,
    filteredTickets,
    currentTicket,
    messages,
    currentStatusTab,
    selectedQueueFilter,
    queues,
    users,
    quickReplies,
    antiBanStatus,
    isLoading,
    isSending,
    isGeneratingAi,
    errorMessage,
    antiBanWarning,
    fetchTickets,
    fetchQueues,
    fetchUsers,
    fetchQuickReplies,
    fetchAntiBanStatus,
    selectTicket,
    sendMessage,
    transferTicket,
    toggleAiHandling,
    suggestAiResponse,
    closeTicket,
  };
}
