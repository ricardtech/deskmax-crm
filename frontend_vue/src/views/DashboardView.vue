<template>
  <main class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-6 md:p-8 space-y-6">
    <header class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">Visão Geral Operacional</h1>
        <p class="text-sm text-slate-400">Métricas em tempo real do tenant conectado ao PostgreSQL</p>
      </div>
      <button
        type="button"
        @click="loadMetrics"
        :disabled="isLoading"
        class="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-slate-900 border border-slate-800 text-xs font-semibold text-slate-200 hover:border-emerald-500/40 disabled:opacity-50 transition"
      >
        <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': isLoading }" />
        Atualizar
      </button>
    </header>

    <div v-if="errorMsg" class="p-4 rounded-2xl bg-red-950/30 border border-red-500/40 text-sm text-red-300">
      {{ errorMsg }}
    </div>

    <section class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-2">
        <div class="flex items-center justify-between text-xs text-slate-400">
          <span>Tickets Abertos</span>
          <MessageSquare class="w-4 h-4 text-emerald-400" />
        </div>
        <p class="text-3xl font-bold text-white">{{ metrics.openTickets }}</p>
        <p class="text-xs text-slate-400">Pendentes: {{ metrics.pendingTickets }} · Fechados: {{ metrics.closedTickets }}</p>
      </div>

      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-2">
        <div class="flex items-center justify-between text-xs text-slate-400">
          <span>Atendidos por IA</span>
          <Bot class="w-4 h-4 text-cyan-400" />
        </div>
        <p class="text-3xl font-bold text-white">{{ metrics.aiHandledTickets }}</p>
        <p class="text-xs text-slate-400">Tickets ativos com automação Gemini + RAG</p>
      </div>

      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-2">
        <div class="flex items-center justify-between text-xs text-slate-400">
          <span>Base de Contatos</span>
          <Users class="w-4 h-4 text-violet-400" />
        </div>
        <p class="text-3xl font-bold text-white">{{ metrics.totalContacts }}</p>
        <p class="text-xs text-slate-400">Opt-out LGPD: {{ metrics.optOutContacts }}</p>
      </div>

      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-2">
        <div class="flex items-center justify-between text-xs text-slate-400">
          <span>Pipeline Kanban</span>
          <TrendingUp class="w-4 h-4 text-amber-400" />
        </div>
        <p class="text-3xl font-bold text-white">R$ {{ metrics.pipelineValue.toLocaleString('pt-BR', { minimumFractionDigits: 2 }) }}</p>
        <p class="text-xs text-slate-400">{{ metrics.kanbanCardsCount }} negócios · {{ metrics.connectedDevices }}/{{ metrics.totalDevices }} WhatsApp online</p>
      </div>
    </section>

    <section class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-base font-semibold text-white">Distribuição de Tickets Ativos por Fila</h2>
        <span class="text-xs text-slate-400">{{ metrics.queueDistribution.length }} filas</span>
      </div>
      <div v-if="metrics.queueDistribution.length === 0" class="text-sm text-slate-500 py-4">
        Nenhuma fila configurada para este tenant ainda.
      </div>
      <div v-else class="space-y-3">
        <div v-for="q in metrics.queueDistribution" :key="q.queueId" class="space-y-1.5">
          <div class="flex items-center justify-between text-xs">
            <span class="font-medium text-slate-200 flex items-center gap-2">
              <span class="w-2.5 h-2.5 rounded-full" :style="{ backgroundColor: q.color }" />
              {{ q.queueName }}
            </span>
            <span class="text-slate-400 font-mono">{{ q.count }} tickets</span>
          </div>
          <div class="h-2 rounded-full bg-slate-800 overflow-hidden">
            <div
              class="h-full rounded-full transition-all"
              :style="{ width: `${Math.min(100, Math.max(4, (q.count / maxQueueCount) * 100))}%`, backgroundColor: q.color }"
            />
          </div>
        </div>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { Bot, MessageSquare, RefreshCw, TrendingUp, Users } from '@lucide/vue';
import { apiFetch } from '../api/client';
import type { DashboardMetrics } from '../types/crm';

const isLoading = ref(false);
const errorMsg = ref('');
const metrics = ref<DashboardMetrics>({
  openTickets: 0,
  pendingTickets: 0,
  closedTickets: 0,
  aiHandledTickets: 0,
  totalContacts: 0,
  optOutContacts: 0,
  connectedDevices: 0,
  totalDevices: 0,
  kanbanCardsCount: 0,
  pipelineValue: 0,
  queueDistribution: [],
});

const maxQueueCount = computed(() => {
  const max = Math.max(...metrics.value.queueDistribution.map((q) => q.count), 1);
  return max > 0 ? max : 1;
});

async function loadMetrics() {
  isLoading.value = true;
  errorMsg.value = '';
  try {
    const res = await apiFetch<{ metrics: DashboardMetrics }>('/api/dashboard');
    if (res.metrics) metrics.value = res.metrics;
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao carregar métricas do dashboard';
  } finally {
    isLoading.value = false;
  }
}

onMounted(loadMetrics);
</script>
