<template>
  <main class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-8 space-y-6">
    <header class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-800">
      <div>
        <h1 class="text-2xl font-bold text-slate-100 flex items-center gap-3">
          Radar de Conversas Frias
          <span class="text-xs px-2.5 py-1 rounded-full bg-amber-500/15 text-amber-400 border border-amber-500/30 font-semibold">
            {{ items.length }} em risco
          </span>
        </h1>
        <p class="text-xs text-slate-400 mt-1">Clientes que pediram teste ou orçamento e esfriaram sem fechamento</p>
      </div>

      <div class="flex items-center gap-2">
        <select v-model.number="hours" @change="loadRadar" class="px-3 py-2 rounded-xl bg-slate-900 border border-slate-800 text-xs text-slate-200">
          <option :value="1">Sem resposta há +1h</option>
          <option :value="2">Sem resposta há +2h</option>
          <option :value="6">Sem resposta há +6h</option>
          <option :value="24">Sem resposta há +24h</option>
        </select>
        <button type="button" @click="loadRadar" class="px-3 py-2 rounded-xl bg-slate-900 border border-slate-800 text-xs text-slate-200 hover:border-emerald-500/40 flex items-center gap-1.5">
          <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': isLoading }" />
          Atualizar
        </button>
      </div>
    </header>

    <div v-if="errorMsg" class="p-3 rounded-xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">{{ errorMsg }}</div>

    <div class="bg-slate-900/80 border border-slate-800 rounded-2xl overflow-hidden">
      <table class="w-full text-left text-xs">
        <thead>
          <tr class="border-b border-slate-800 text-slate-400 bg-slate-900">
            <th class="py-3.5 px-4 font-semibold">Cliente</th>
            <th class="py-3.5 px-4 font-semibold">Protocolo / Fila</th>
            <th class="py-3.5 px-4 font-semibold">Última Mensagem</th>
            <th class="py-3.5 px-4 font-semibold">Tempo Parado</th>
            <th class="py-3.5 px-4 font-semibold text-right">Ação</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/60">
          <tr v-if="isLoading">
            <td colspan="5" class="py-8 text-center text-slate-400">Analisando conversas...</td>
          </tr>
          <tr v-else-if="items.length === 0">
            <td colspan="5" class="py-8 text-center text-slate-500">Nenhuma conversa parada acima de {{ hours }}h.</td>
          </tr>
          <tr v-for="item in items" :key="item.ticketId" class="hover:bg-slate-800/40">
            <td class="py-3.5 px-4">
              <strong class="text-slate-200 block">{{ item.contactName }}</strong>
              <span class="text-[11px] font-mono text-slate-400">{{ item.contactNumber }}</span>
            </td>
            <td class="py-3.5 px-4">
              <span class="font-mono text-slate-300 block">{{ item.protocol }}</span>
              <span class="text-[11px] text-emerald-400">{{ item.queueName }}</span>
            </td>
            <td class="py-3.5 px-4 text-slate-400 max-w-xs truncate">{{ item.lastMessage || '—' }}</td>
            <td class="py-3.5 px-4">
              <span class="px-2 py-0.5 rounded-full bg-amber-500/15 text-amber-300 border border-amber-500/30 font-mono">
                {{ item.idleHours }}h parado
              </span>
            </td>
            <td class="py-3.5 px-4 text-right">
              <button type="button" @click="$emit('open-chat')" class="px-3 py-1.5 rounded-lg bg-emerald-500 text-slate-950 font-bold hover:bg-emerald-400">
                Retomar Chat
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { RefreshCw } from '@lucide/vue';
import { apiFetch } from '../api/client';

defineEmits<{ (e: 'open-chat'): void }>();

const hours = ref(2);
const items = ref<any[]>([]);
const isLoading = ref(false);
const errorMsg = ref('');

async function loadRadar() {
  isLoading.value = true;
  errorMsg.value = '';
  try {
    const res = await apiFetch<{ items: any[] }>('/api/radar', { query: { hours: hours.value } });
    items.value = res.items || [];
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao carregar radar';
  } finally {
    isLoading.value = false;
  }
}

onMounted(loadRadar);
</script>
