<template>
  <main class="flex flex-1 h-full overflow-hidden bg-slate-950">
    <!-- Coluna 1: Lista de Tickets (320px) -->
    <section class="flex flex-col w-80 bg-slate-900/70 border-r border-slate-800 shrink-0">
      <div class="p-4 border-b border-slate-800 space-y-3">
        <div class="flex items-center justify-between">
          <h2 class="text-sm font-bold text-slate-100 flex items-center gap-2">
            Atendimentos
            <span class="px-2 py-0.5 text-[10px] rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30">
              {{ filteredTickets.length }}
            </span>
          </h2>
          <button type="button" @click="fetchTickets()" class="p-1.5 rounded-lg hover:bg-slate-800 text-slate-400 hover:text-emerald-400 transition" title="Atualizar">
            <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': isLoading }" />
          </button>
        </div>

        <div class="flex p-1 bg-slate-950 rounded-xl border border-slate-800 text-xs">
          <button
            v-for="st in (['open', 'pending', 'closed'] as const)"
            :key="st"
            type="button"
            @click="currentStatusTab = st; fetchTickets()"
            :class="[
              'flex-1 py-1.5 rounded-lg font-semibold transition-all',
              currentStatusTab === st ? 'bg-emerald-500 text-slate-950 shadow-sm' : 'text-slate-400 hover:text-slate-200'
            ]"
          >
            {{ st === 'open' ? 'Abertos' : st === 'pending' ? 'Fila' : 'Fechados' }}
          </button>
        </div>

        <select v-model="selectedQueueFilter" class="w-full px-3 py-1.5 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-200">
          <option value="all">Todas as Filas</option>
          <option v-for="q in queues" :key="q.id" :value="q.id">{{ q.name }}</option>
        </select>

        <div class="relative">
          <Search class="w-3.5 h-3.5 text-slate-500 absolute left-3 top-2.5" />
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Buscar contato ou protocolo..."
            class="w-full pl-8 pr-3 py-1.5 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-200"
          />
        </div>
      </div>

      <div class="flex-1 overflow-y-auto divide-y divide-slate-800/60">
        <div v-if="isLoading" class="p-6 text-center text-xs text-slate-400">Carregando tickets...</div>
        <div v-else-if="searchedTickets.length === 0" class="p-6 text-center text-xs text-slate-500">Nenhum ticket encontrado.</div>
        <button
          v-for="ticket in searchedTickets"
          :key="ticket.id"
          type="button"
          @click="onSelectTicket(ticket)"
          :class="[
            'w-full p-3.5 text-left hover:bg-slate-800/40 transition flex items-start gap-3',
            currentTicket?.id === ticket.id ? 'bg-emerald-500/10 border-l-2 border-emerald-500' : ''
          ]"
        >
          <div class="w-10 h-10 rounded-full bg-slate-800 border border-slate-700 flex items-center justify-center font-bold text-xs text-emerald-400 shrink-0">
            {{ ticket.contact.name.slice(0, 2).toUpperCase() }}
          </div>
          <div class="flex-1 min-w-0">
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-bold text-slate-100 truncate">{{ ticket.contact.name }}</span>
              <span v-if="ticket.unreadMessages" class="px-1.5 py-0.5 rounded-full bg-emerald-500 text-slate-950 text-[10px] font-bold">
                {{ ticket.unreadMessages }}
              </span>
            </div>
            <p class="text-[11px] text-slate-400 truncate mt-0.5">{{ ticket.lastMessage || 'Sem mensagens' }}</p>
            <div class="flex items-center justify-between text-[10px] text-slate-500 mt-1">
              <span>{{ ticket.protocol }}</span>
              <span v-if="ticket.isAiHandled" class="text-cyan-400 font-semibold">Brain.IA</span>
            </div>
          </div>
        </button>
      </div>
    </section>

    <!-- Coluna 2: Conversa + Coluna 3: Painel Lateral CRM 360 -->
    <template v-if="currentTicket">
      <section class="flex-1 flex flex-col overflow-hidden bg-slate-950">
        <header class="px-6 py-3.5 border-b border-slate-800 bg-slate-900/60 flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3">
            <div class="w-9 h-9 rounded-full bg-emerald-500/15 border border-emerald-500/30 flex items-center justify-center font-bold text-xs text-emerald-400">
              {{ currentTicket.contact.name.slice(0, 2).toUpperCase() }}
            </div>
            <div>
              <h2 class="font-bold text-slate-100 text-sm">{{ currentTicket.contact.name }}</h2>
              <p class="text-[11px] text-slate-400 font-mono">{{ currentTicket.contact.number }} · {{ currentTicket.protocol }}</p>
            </div>
          </div>

          <div class="flex items-center gap-2">
            <button
              type="button"
              @click="toggleAiHandling()"
              class="px-3 py-1.5 rounded-xl text-xs font-semibold border transition flex items-center gap-1.5"
              :class="currentTicket.isAiHandled ? 'bg-cyan-500/15 border-cyan-500/40 text-cyan-300' : 'bg-slate-900 border-slate-700 text-slate-300'"
            >
              <Sparkles class="w-3.5 h-3.5" />
              {{ currentTicket.isAiHandled ? 'Brain.IA: ON' : 'Brain.IA: OFF' }}
            </button>
            <button type="button" @click="showTransferModal = true" class="px-3 py-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-xs text-slate-200 font-semibold">
              Transferir
            </button>
            <button type="button" @click="closeTicket()" class="px-3 py-1.5 rounded-xl bg-red-950/50 hover:bg-red-900/60 text-xs text-red-300 font-semibold border border-red-500/30">
              Encerrar
            </button>
            <button
              type="button"
              @click="showCrmSidePanel = !showCrmSidePanel"
              class="p-2 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-300"
              title="Alternar Painel CRM 360"
            >
              <PanelRightClose v-if="showCrmSidePanel" class="w-4 h-4" />
              <PanelRightOpen v-else class="w-4 h-4" />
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
            class="max-w-lg rounded-2xl px-4 py-2.5 text-sm shadow-sm"
            :class="msg.fromMe ? 'ml-auto bg-emerald-500 text-slate-950' : 'bg-slate-900 border border-slate-800 text-slate-100'"
          >
            <p class="whitespace-pre-wrap">{{ msg.body }}</p>
            <div class="flex items-center justify-end gap-1 mt-1 text-[10px] opacity-70">
              <span>{{ new Date(msg.createdAt).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' }) }}</span>
              <CheckCheck v-if="msg.fromMe" class="w-3 h-3" />
            </div>
          </div>
        </div>

        <footer class="p-4 border-t border-slate-800 bg-slate-900/50 space-y-2.5">
          <div v-if="quickReplies.length > 0" class="flex gap-1.5 overflow-x-auto pb-1">
            <button
              v-for="qr in quickReplies"
              :key="qr.id"
              type="button"
              @click="draftText = qr.message"
              class="px-2.5 py-1 rounded-lg bg-slate-800 hover:bg-slate-700 text-[11px] text-emerald-300 border border-slate-700 shrink-0"
            >
              {{ qr.shortcut }}
            </button>
          </div>
          <form @submit.prevent="onSend" class="flex items-center gap-2">
            <button
              type="button"
              @click="suggestWithAi"
              :disabled="isGeneratingAi"
              class="px-3 py-2.5 rounded-xl bg-cyan-500/15 hover:bg-cyan-500/25 border border-cyan-500/40 text-xs font-semibold text-cyan-300 shrink-0 flex items-center gap-1.5"
            >
              <Sparkles class="w-3.5 h-3.5" />
              {{ isGeneratingAi ? 'Gerando...' : 'Brain.IA' }}
            </button>
            <input
              v-model="draftText"
              placeholder="Digite sua mensagem ou use um atalho /..."
              class="flex-1 px-4 py-2.5 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white focus:outline-none focus:border-emerald-500/50"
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
      </section>

      <!-- Coluna 3: Painel Lateral CRM 360 & Consultas CEP/CNPJ -->
      <aside v-if="showCrmSidePanel" class="w-80 bg-slate-900/70 border-l border-slate-800 p-5 overflow-y-auto space-y-5 shrink-0">
        <div>
          <h3 class="text-xs font-bold uppercase tracking-wider text-slate-400">Ficha do Cliente 360°</h3>
          <p class="text-sm font-bold text-white mt-2">{{ currentTicket.contact.name }}</p>
          <p class="text-xs font-mono text-slate-400">{{ currentTicket.contact.number }}</p>
          <span
            class="inline-block mt-2 px-2 py-0.5 rounded-full text-[10px] font-semibold"
            :class="currentTicket.contact.optOut ? 'bg-red-500/20 text-red-300' : 'bg-emerald-500/20 text-emerald-300'"
          >
            {{ currentTicket.contact.optOut ? 'Opt-Out LGPD Ativo' : 'Recebendo Mensagens' }}
          </span>
        </div>

        <div class="p-4 rounded-2xl bg-slate-950/80 border border-slate-800 space-y-3">
          <p class="text-xs font-semibold text-cyan-300">Consulta Rápida CEP / CNPJ</p>
          <div class="flex gap-2">
            <input v-model="cepInput" placeholder="CEP (ex: 01001000)" class="flex-1 px-2.5 py-1.5 rounded-lg bg-slate-900 border border-slate-800 text-xs text-white" />
            <button type="button" @click="lookupCep" class="px-2.5 py-1.5 rounded-lg bg-slate-800 text-xs text-cyan-300 hover:bg-slate-700">CEP</button>
          </div>
          <div v-if="cepResult" class="text-[11px] text-slate-300 bg-slate-900 p-2 rounded-lg border border-cyan-500/20">
            {{ cepResult.logradouro }}, {{ cepResult.bairro }} - {{ cepResult.localidade }}/{{ cepResult.uf }}
          </div>

          <div class="flex gap-2">
            <input v-model="cnpjInput" placeholder="CNPJ (14 dígitos)" class="flex-1 px-2.5 py-1.5 rounded-lg bg-slate-900 border border-slate-800 text-xs text-white" />
            <button type="button" @click="lookupCnpj" class="px-2.5 py-1.5 rounded-lg bg-slate-800 text-xs text-cyan-300 hover:bg-slate-700">CNPJ</button>
          </div>
          <div v-if="cnpjResult" class="text-[11px] text-slate-300 bg-slate-900 p-2 rounded-lg border border-cyan-500/20">
            <strong>{{ cnpjResult.razao_social }}</strong> ({{ cnpjResult.situacao_cadastral }})
          </div>
        </div>
      </aside>
    </template>

    <div v-else class="flex-1 flex flex-col items-center justify-center text-slate-500 gap-2">
      <MessageSquare class="w-10 h-10 text-slate-700" />
      <p class="text-sm">Selecione um atendimento à esquerda para começar</p>
    </div>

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
import { computed, ref } from 'vue';
import { CheckCheck, MessageSquare, PanelRightClose, PanelRightOpen, RefreshCw, Search, Sparkles } from '@lucide/vue';
import { apiFetch } from '../api/client';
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

const searchQuery = ref('');
const draftText = ref('');
const showCrmSidePanel = ref(true);
const showTransferModal = ref(false);
const transferQueueId = ref('');
const transferUserId = ref('');
const cepInput = ref('');
const cepResult = ref<any>(null);
const cnpjInput = ref('');
const cnpjResult = ref<any>(null);

const searchedTickets = computed(() => {
  const q = searchQuery.value.trim().toLowerCase();
  if (!q) return filteredTickets.value;
  return filteredTickets.value.filter(
    (t) =>
      t.contact.name.toLowerCase().includes(q) ||
      t.contact.number.toLowerCase().includes(q) ||
      t.protocol.toLowerCase().includes(q)
  );
});

async function onSelectTicket(ticket: any) {
  cepResult.value = null;
  cnpjResult.value = null;
  await selectTicket(ticket);
}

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
  await transferTicket(transferQueueId.value || undefined, transferUserId.value || undefined);
  showTransferModal.value = false;
}

async function lookupCep() {
  const clean = cepInput.value.replace(/\D/g, '');
  if (clean.length !== 8) return;
  try {
    const res = await apiFetch<any>(`/api/utils/cep/${clean}`);
    cepResult.value = res.data || res;
  } catch {
    cepResult.value = null;
  }
}

async function lookupCnpj() {
  const clean = cnpjInput.value.replace(/\D/g, '');
  if (clean.length !== 14) return;
  try {
    const res = await apiFetch<any>(`/api/utils/cnpj/${clean}`);
    cnpjResult.value = res.data || res;
  } catch {
    cnpjResult.value = null;
  }
}
</script>
