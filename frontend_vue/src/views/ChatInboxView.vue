<template>
  <main class="flex flex-1 h-full overflow-hidden bg-slate-950">
    <!-- Lista de Tickets -->
    <aside class="w-80 border-r border-slate-800 bg-slate-900/60 flex flex-col shrink-0">
      <div class="p-4 border-b border-slate-800 space-y-3">
        <div class="flex gap-1 bg-slate-950 p-1 rounded-xl border border-slate-800">
          <button
            v-for="st in (['open', 'pending', 'closed'] as const)"
            :key="st"
            type="button"
            @click="currentStatusTab = st; fetchTickets()"
            class="flex-1 py-1.5 rounded-lg text-xs font-semibold transition"
            :class="currentStatusTab === st ? 'bg-emerald-500 text-slate-950' : 'text-slate-400 hover:text-white'"
          >
            {{ st === 'open' ? 'Abertos' : st === 'pending' ? 'Pendentes' : 'Fechados' }}
          </button>
        </div>

        <select v-model="selectedQueueFilter" class="w-full px-3 py-1.5 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-200">
          <option value="all">Todas as Filas</option>
          <option v-for="q in queues" :key="q.id" :value="q.id">{{ q.name }}</option>
        </select>
      </div>

      <div class="flex-1 overflow-y-auto divide-y divide-slate-800/60">
        <div v-if="isLoading" class="p-6 text-center text-xs text-slate-400">Carregando tickets...</div>
        <div v-else-if="filteredTickets.length === 0" class="p-6 text-center text-xs text-slate-500">Nenhum ticket nesta fila.</div>
        <button
          v-for="ticket in filteredTickets"
          :key="ticket.id"
          type="button"
          @click="selectTicket(ticket)"
          class="w-full p-4 text-left hover:bg-slate-800/40 transition space-y-1"
          :class="currentTicket?.id === ticket.id ? 'bg-emerald-500/10 border-l-2 border-emerald-500' : ''"
        >
          <div class="flex items-center justify-between">
            <span class="text-sm font-semibold text-white truncate">{{ ticket.contact.name }}</span>
            <span v-if="ticket.unreadMessages" class="px-1.5 py-0.5 rounded-full bg-emerald-500 text-slate-950 text-[10px] font-bold">
              {{ ticket.unreadMessages }}
            </span>
          </div>
          <p class="text-xs text-slate-400 truncate">{{ ticket.lastMessage || 'Sem mensagens' }}</p>
          <div class="flex items-center justify-between text-[10px] text-slate-500 pt-1">
            <span>{{ ticket.protocol }}</span>
            <span v-if="ticket.isAiHandled" class="text-cyan-400 font-semibold">IA Ativa</span>
          </div>
        </button>
      </div>
    </aside>

    <!-- Área de Conversa -->
    <section class="flex-1 flex flex-col overflow-hidden">
      <template v-if="currentTicket">
        <header class="px-6 py-3.5 border-b border-slate-800 bg-slate-900/40 flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 class="font-bold text-white text-sm">{{ currentTicket.contact.name }}</h2>
            <p class="text-xs text-slate-400 font-mono">{{ currentTicket.contact.number }} · {{ currentTicket.protocol }}</p>
          </div>
          <div class="flex items-center gap-2">
            <button
              type="button"
              @click="toggleAiHandling()"
              class="px-3 py-1.5 rounded-xl text-xs font-semibold border transition"
              :class="currentTicket.isAiHandled ? 'bg-cyan-500/20 border-cyan-500/40 text-cyan-300' : 'bg-slate-900 border-slate-700 text-slate-300'"
            >
              {{ currentTicket.isAiHandled ? 'IA: Ligada' : 'IA: Desligada' }}
            </button>
            <button
              type="button"
              @click="showTransferModal = true"
              class="px-3 py-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-xs text-slate-200 font-semibold"
            >
              Transferir
            </button>
            <button
              type="button"
              @click="closeTicket()"
              class="px-3 py-1.5 rounded-xl bg-red-950/50 hover:bg-red-900/60 text-xs text-red-300 font-semibold"
            >
              Encerrar
            </button>
          </div>
        </header>

        <div v-if="antiBanWarning || errorMessage" class="px-6 py-2 bg-amber-950/30 border-b border-amber-500/30 text-xs text-amber-300">
          {{ antiBanWarning || errorMessage }}
        </div>

        <div class="flex-1 overflow-y-auto p-6 space-y-3">
          <div
            v-for="msg in messages"
            :key="msg.id"
            class="max-w-lg rounded-2xl px-4 py-2.5 text-sm"
            :class="msg.fromMe ? 'ml-auto bg-emerald-500 text-slate-950' : 'bg-slate-900 border border-slate-800 text-slate-100'"
          >
            <p class="whitespace-pre-wrap">{{ msg.body }}</p>
            <div class="flex items-center justify-end gap-1 mt-1 text-[10px] opacity-70">
              <span>{{ new Date(msg.createdAt).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' }) }}</span>
              <CheckCheck v-if="msg.fromMe" class="w-3 h-3" />
            </div>
          </div>
        </div>

        <footer class="p-4 border-t border-slate-800 bg-slate-900/40 space-y-2">
          <div v-if="quickReplies.length > 0" class="flex gap-1.5 overflow-x-auto pb-1">
            <button
              v-for="qr in quickReplies"
              :key="qr.id"
              type="button"
              @click="draftText = qr.message"
              class="px-2.5 py-1 rounded-lg bg-slate-800 hover:bg-slate-700 text-[11px] text-emerald-300 shrink-0"
            >
              {{ qr.shortcut }}
            </button>
          </div>
          <form @submit.prevent="onSend" class="flex items-center gap-2">
            <button
              type="button"
              @click="suggestWithAi"
              :disabled="isGeneratingAi"
              class="px-3 py-2.5 rounded-xl bg-cyan-500/20 hover:bg-cyan-500/30 border border-cyan-500/40 text-xs font-semibold text-cyan-300 shrink-0"
            >
              {{ isGeneratingAi ? 'IA...' : 'Sugerir IA' }}
            </button>
            <input
              v-model="draftText"
              placeholder="Digite sua mensagem ou selecione um atalho /..."
              class="flex-1 px-4 py-2.5 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white"
            />
            <button
              type="submit"
              :disabled="isSending || !draftText.trim()"
              class="px-5 py-2.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 disabled:opacity-50 text-slate-950 text-xs font-bold"
            >
              {{ isSending ? 'Enviando...' : 'Enviar' }}
            </button>
          </form>
        </footer>
      </template>

      <div v-else class="flex-1 flex items-center justify-center text-sm text-slate-500">
        Selecione um ticket à esquerda para iniciar o atendimento.
      </div>
    </section>

    <div v-if="showTransferModal && currentTicket" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4">
      <form @submit.prevent="confirmTransfer" class="w-full max-w-sm rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h3 class="text-base font-bold text-white">Transferir Atendimento</h3>
        <div>
          <label class="block text-xs text-slate-400 mb-1">Fila</label>
          <select v-model="transferQueueId" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white">
            <option value="">Manter atual</option>
            <option v-for="q in queues" :key="q.id" :value="q.id">{{ q.name }}</option>
          </select>
        </div>
        <div>
          <label class="block text-xs text-slate-400 mb-1">Atendente</label>
          <select v-model="transferUserId" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white">
            <option value="">Sem atendente específico</option>
            <option v-for="u in users" :key="u.id" :value="u.id">{{ u.name }}</option>
          </select>
        </div>
        <div class="flex justify-end gap-2">
          <button type="button" @click="showTransferModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">Transferir</button>
        </div>
      </form>
    </div>
  </main>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { CheckCheck } from '@lucide/vue';
import { useChat } from '../composables/useChat';

const {
  filteredTickets,
  currentTicket,
  messages,
  currentStatusTab,
  selectedQueueFilter,
  isLoading,
  isSending,
  isGeneratingAi,
  errorMessage,
  antiBanWarning,
  queues,
  users,
  quickReplies,
  fetchTickets,
  selectTicket,
  sendMessage,
  closeTicket,
  transferTicket,
  toggleAiHandling,
  suggestAiResponse,
} = useChat();

const draftText = ref('');
const showTransferModal = ref(false);
const transferQueueId = ref('');
const transferUserId = ref('');

async function onSend() {
  if (!draftText.value.trim()) return;
  const text = draftText.value;
  draftText.value = '';
  await sendMessage(text);
}

async function suggestWithAi() {
  const reply = await suggestAiResponse();
  if (reply) draftText.value = reply;
}

async function confirmTransfer() {
  if (!currentTicket.value) return;
  await transferTicket(
    transferQueueId.value || undefined,
    transferUserId.value || undefined,
  );
  showTransferModal.value = false;
}
</script>
