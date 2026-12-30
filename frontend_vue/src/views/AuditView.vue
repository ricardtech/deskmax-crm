<template>
  <main class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-8 space-y-6">
    <header class="flex items-center justify-between pb-4 border-b border-slate-800">
      <div>
        <h1 class="text-2xl font-bold text-slate-100">Audit Log</h1>
        <p class="text-xs text-slate-400 mt-1">Histórico imutável de ações realizadas por operadores no tenant</p>
      </div>
      <button type="button" @click="loadLogs" class="px-3 py-2 rounded-xl bg-slate-900 border border-slate-800 text-xs text-slate-200 flex items-center gap-1.5">
        <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': isLoading }" /> Atualizar
      </button>
    </header>

    <div class="bg-slate-900/80 border border-slate-800 rounded-2xl overflow-hidden">
      <table class="w-full text-left text-xs">
        <thead>
          <tr class="border-b border-slate-800 text-slate-400 bg-slate-900">
            <th class="py-3.5 px-4">Data / Hora</th>
            <th class="py-3.5 px-4">Operador</th>
            <th class="py-3.5 px-4">Ação</th>
            <th class="py-3.5 px-4">Entidade</th>
            <th class="py-3.5 px-4">Detalhes</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/60">
          <tr v-if="logs.length === 0">
            <td colspan="5" class="py-8 text-center text-slate-500">Nenhum evento registrado ainda.</td>
          </tr>
          <tr v-for="l in logs" :key="l.id" class="hover:bg-slate-800/40">
            <td class="py-3 px-4 font-mono text-slate-400">{{ new Date(l.createdAt).toLocaleString('pt-BR') }}</td>
            <td class="py-3 px-4 font-semibold text-white">{{ l.actorName }}</td>
            <td class="py-3 px-4"><span class="px-2 py-0.5 rounded bg-emerald-500/15 text-emerald-400 uppercase font-mono">{{ l.action }}</span></td>
            <td class="py-3 px-4 text-slate-300">{{ l.entityType }}</td>
            <td class="py-3 px-4 font-mono text-[11px] text-slate-400 max-w-xs truncate">{{ JSON.stringify(l.details) }}</td>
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

const logs = ref<any[]>([]);
const isLoading = ref(false);

async function loadLogs() {
  isLoading.value = true;
  try {
    const res = await apiFetch<{ logs: any[] }>('/api/audit-logs');
    logs.value = res.logs || [];
  } finally {
    isLoading.value = false;
  }
}

onMounted(loadLogs);
</script>
