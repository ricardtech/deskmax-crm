<template>
  <main class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-8 space-y-6">
    <!-- Cabeçalho do Dashboard -->
    <header class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-800">
      <div>
        <h1 class="text-2xl font-bold text-slate-100 flex items-center gap-2.5">
          Dashboard Executivo
          <span class="text-xs px-2.5 py-1 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-medium">
            Tempo Real
          </span>
        </h1>
        <p class="text-xs text-slate-400 mt-1">Visão geral consolidada de atendimentos, operadores, canais e pipeline do PostgreSQL</p>
      </div>

      <div class="flex items-center gap-3">
        <div class="flex items-center p-1 bg-slate-900 border border-slate-800 rounded-xl text-xs">
          <button
            v-for="p in (['Hoje', 'Esta Semana', 'Este Mês'] as const)"
            :key="p"
            type="button"
            @click="dashboardPeriod = p"
            :class="[
              'px-3 py-1.5 rounded-lg font-medium transition-colors',
              dashboardPeriod === p
                ? 'bg-emerald-500 text-slate-950 font-semibold shadow-sm'
                : 'text-slate-400 hover:text-slate-200'
            ]"
          >
            {{ p }}
          </button>
        </div>

        <button
          type="button"
          @click="loadDashboard"
          :disabled="isLoading"
          class="p-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 border border-slate-800 text-slate-300 transition-colors flex items-center gap-2 text-xs font-medium"
          title="Atualizar dados"
        >
          <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': isLoading }" />
          <span>Atualizar</span>
        </button>
      </div>
    </header>

    <div v-if="errorMsg" class="p-4 rounded-2xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">
      {{ errorMsg }}
    </div>

    <!-- 8 Cards de KPIs Principais -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-blue-500/40 transition-all">
        <div class="flex items-start justify-between">
          <div>
            <p class="text-xs text-slate-400 font-medium">Atendimentos Acontecendo</p>
            <h3 class="text-3xl font-extrabold text-blue-400 mt-1">{{ metrics.openTickets }}</h3>
          </div>
          <div class="p-2.5 rounded-xl bg-blue-500/15 text-blue-400 border border-blue-500/30">
            <MessageSquare class="w-5 h-5" />
          </div>
        </div>
        <p class="text-[11px] text-slate-500 mt-3">Tickets abertos no tenant</p>
      </div>

      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-amber-500/40 transition-all">
        <div class="flex items-start justify-between">
          <div>
            <p class="text-xs text-slate-400 font-medium">Aguardando na Fila</p>
            <h3 class="text-3xl font-extrabold text-amber-400 mt-1">{{ metrics.pendingTickets }}</h3>
          </div>
          <div class="p-2.5 rounded-xl bg-amber-500/15 text-amber-400 border border-amber-500/30">
            <Clock class="w-5 h-5" />
          </div>
        </div>
        <p class="text-[11px] text-slate-500 mt-3">Tickets pendentes de triagem</p>
      </div>

      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-emerald-500/40 transition-all">
        <div class="flex items-start justify-between">
          <div>
            <p class="text-xs text-slate-400 font-medium">Atendimentos Concluídos</p>
            <h3 class="text-3xl font-extrabold text-emerald-400 mt-1">{{ metrics.closedTickets }}</h3>
          </div>
          <div class="p-2.5 rounded-xl bg-emerald-500/15 text-emerald-400 border border-emerald-500/30">
            <CheckCheck class="w-5 h-5" />
          </div>
        </div>
        <p class="text-[11px] text-slate-500 mt-3">Total de tickets finalizados</p>
      </div>

      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-purple-500/40 transition-all">
        <div class="flex items-start justify-between">
          <div>
            <p class="text-xs text-slate-400 font-medium">Negócios no Kanban</p>
            <h3 class="text-3xl font-extrabold text-purple-400 mt-1">{{ metrics.kanbanCardsCount }}</h3>
          </div>
          <div class="p-2.5 rounded-xl bg-purple-500/15 text-purple-400 border border-purple-500/30">
            <TrendingUp class="w-5 h-5" />
          </div>
        </div>
        <p class="text-[11px] text-slate-500 mt-3">
          Pipeline: <strong class="text-purple-400 font-semibold">R$ {{ metrics.pipelineValue.toLocaleString('pt-BR', { minimumFractionDigits: 2 }) }}</strong>
        </p>
      </div>

      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-cyan-500/40 transition-all">
        <div class="flex items-start justify-between">
          <div>
            <p class="text-xs text-slate-400 font-medium">Atendidos por Brain.IA</p>
            <h3 class="text-3xl font-extrabold text-cyan-400 mt-1">{{ metrics.aiHandledTickets }}</h3>
          </div>
          <div class="p-2.5 rounded-xl bg-cyan-500/15 text-cyan-400 border border-cyan-500/30">
            <Sparkles class="w-5 h-5" />
          </div>
        </div>
        <p class="text-[11px] text-slate-500 mt-3">Automação Gemini + RAG ativa</p>
      </div>

      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-teal-500/40 transition-all">
        <div class="flex items-start justify-between">
          <div>
            <p class="text-xs text-slate-400 font-medium">Base de Contatos</p>
            <h3 class="text-3xl font-extrabold text-teal-400 mt-1">{{ metrics.totalContacts }}</h3>
          </div>
          <div class="p-2.5 rounded-xl bg-teal-500/15 text-teal-400 border border-teal-500/30">
            <Users class="w-5 h-5" />
          </div>
        </div>
        <p class="text-[11px] text-slate-500 mt-3">Opt-out LGPD: {{ metrics.optOutContacts }}</p>
      </div>

      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-emerald-500/40 transition-all">
        <div class="flex items-start justify-between">
          <div>
            <p class="text-xs text-slate-400 font-medium">Atendentes Online</p>
            <h3 class="text-3xl font-extrabold text-emerald-400 mt-1">{{ onlineUsersCount }} / {{ users.length }}</h3>
          </div>
          <div class="p-2.5 rounded-xl bg-emerald-500/15 text-emerald-400 border border-emerald-500/30">
            <UserCheck class="w-5 h-5" />
          </div>
        </div>
        <p class="text-[11px] text-slate-500 mt-3">{{ metrics.queueDistribution.length }} filas cadastradas</p>
      </div>

      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-rose-500/40 transition-all">
        <div class="flex items-start justify-between">
          <div>
            <p class="text-xs text-slate-400 font-medium">Conexões WhatsApp</p>
            <h3 class="text-3xl font-extrabold text-rose-400 mt-1">{{ metrics.connectedDevices }} / {{ metrics.totalDevices }}</h3>
          </div>
          <div class="p-2.5 rounded-xl bg-rose-500/15 text-rose-400 border border-rose-500/30">
            <Zap class="w-5 h-5" />
          </div>
        </div>
        <p class="text-[11px] text-slate-500 mt-3">Instâncias Evolution API v2</p>
      </div>
    </div>

    <!-- Seção de Gráficos e Distribuição -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- Distribuição por Fila -->
      <div class="lg:col-span-2 p-6 rounded-2xl bg-slate-900/80 border border-slate-800">
        <div class="flex items-center justify-between mb-6">
          <div>
            <h3 class="text-base font-semibold text-slate-100">Volume por Fila de Atendimento</h3>
            <p class="text-xs text-slate-400">Distribuição em tempo real dos tickets ativos por setor</p>
          </div>
          <span class="text-xs text-slate-400 px-3 py-1 rounded-lg bg-slate-800 border border-slate-700">{{ metrics.queueDistribution.length }} filas</span>
        </div>

        <div v-if="metrics.queueDistribution.length === 0" class="h-44 flex items-center justify-center text-xs text-slate-500">
          Nenhuma fila cadastrada ainda para este tenant.
        </div>
        <div v-else class="h-52 flex items-end justify-between gap-4 pt-6 px-2">
          <div
            v-for="q in metrics.queueDistribution"
            :key="q.queueId"
            class="flex flex-col items-center gap-2 flex-1 group"
          >
            <span class="text-[11px] font-bold text-slate-300">{{ q.count }}</span>
            <div class="w-full max-w-20 bg-slate-800 rounded-t-xl overflow-hidden h-36 flex items-end">
              <div
                class="w-full rounded-t-xl transition-all duration-500"
                :style="{ height: `${Math.max(8, (q.count / maxQueueCount) * 100)}%`, backgroundColor: q.color }"
              ></div>
            </div>
            <span class="text-xs text-slate-400 font-medium truncate max-w-24">{{ q.queueName }}</span>
          </div>
        </div>
      </div>

      <!-- Status dos Tickets -->
      <div class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between">
        <div>
          <h3 class="text-base font-semibold text-slate-100 mb-1">Status dos Tickets</h3>
          <p class="text-xs text-slate-400 mb-6">Divisão real dos atendimentos por estágio</p>

          <div class="space-y-4">
            <div>
              <div class="flex justify-between text-xs mb-1.5 font-medium">
                <span class="text-emerald-400">Finalizados ({{ pct(metrics.closedTickets) }}%)</span>
                <span class="text-slate-300">{{ metrics.closedTickets }}</span>
              </div>
              <div class="w-full h-2.5 rounded-full bg-slate-800 overflow-hidden">
                <div class="h-full bg-emerald-500 rounded-full" :style="{ width: `${pct(metrics.closedTickets)}%` }"></div>
              </div>
            </div>

            <div>
              <div class="flex justify-between text-xs mb-1.5 font-medium">
                <span class="text-blue-400">Em Atendimento ({{ pct(metrics.openTickets) }}%)</span>
                <span class="text-slate-300">{{ metrics.openTickets }}</span>
              </div>
              <div class="w-full h-2.5 rounded-full bg-slate-800 overflow-hidden">
                <div class="h-full bg-blue-500 rounded-full" :style="{ width: `${pct(metrics.openTickets)}%` }"></div>
              </div>
            </div>

            <div>
              <div class="flex justify-between text-xs mb-1.5 font-medium">
                <span class="text-amber-400">Pendentes na Fila ({{ pct(metrics.pendingTickets) }}%)</span>
                <span class="text-slate-300">{{ metrics.pendingTickets }}</span>
              </div>
              <div class="w-full h-2.5 rounded-full bg-slate-800 overflow-hidden">
                <div class="h-full bg-amber-500 rounded-full" :style="{ width: `${pct(metrics.pendingTickets)}%` }"></div>
              </div>
            </div>
          </div>
        </div>

        <div class="pt-4 border-t border-slate-800 mt-6 flex justify-between items-center text-xs text-slate-400">
          <span>Total consolidado:</span>
          <strong class="text-slate-100 text-sm font-bold">{{ totalTickets }} tickets</strong>
        </div>
      </div>
    </div>

    <!-- Tabela de Equipe -->
    <div class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800">
      <div class="flex items-center justify-between mb-4">
        <div>
          <h3 class="text-base font-semibold text-slate-100">Equipe de Atendimento</h3>
          <p class="text-xs text-slate-400">Operadores cadastrados no tenant e status em tempo real</p>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead>
            <tr class="border-b border-slate-800 text-slate-400">
              <th class="py-3 px-4 font-semibold">Atendente</th>
              <th class="py-3 px-4 font-semibold">Status</th>
              <th class="py-3 px-4 font-semibold">Papel</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-800/60">
            <tr v-if="users.length === 0">
              <td colspan="3" class="py-6 text-center text-slate-500">Nenhum operador encontrado.</td>
            </tr>
            <tr v-for="agent in users" :key="agent.id" class="hover:bg-slate-800/40 transition-colors">
              <td class="py-3 px-4 flex items-center gap-3">
                <div class="w-8 h-8 rounded-full bg-slate-800 border border-slate-700 flex items-center justify-center font-bold text-slate-300">
                  {{ agent.name.slice(0, 2).toUpperCase() }}
                </div>
                <div>
                  <strong class="text-slate-200 block">{{ agent.name }}</strong>
                  <span class="text-[11px] text-slate-500">{{ agent.email }}</span>
                </div>
              </td>
              <td class="py-3 px-4">
                <span
                  :class="[
                    'px-2 py-0.5 rounded-full text-[10px] font-semibold border flex items-center gap-1.5 w-fit',
                    agent.online
                      ? 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30'
                      : 'bg-slate-800 text-slate-400 border-slate-700'
                  ]"
                >
                  <span class="w-1.5 h-1.5 rounded-full" :class="agent.online ? 'bg-emerald-400 animate-pulse' : 'bg-slate-500'"></span>
                  {{ agent.online ? 'Online' : 'Offline' }}
                </span>
              </td>
              <td class="py-3 px-4 text-slate-300 uppercase">{{ agent.role }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import {
  CheckCheck,
  Clock,
  MessageSquare,
  RefreshCw,
  Sparkles,
  TrendingUp,
  UserCheck,
  Users,
  Zap,
} from '@lucide/vue';
import { apiFetch } from '../api/client';
import type { DashboardMetrics } from '../types/crm';

const dashboardPeriod = ref<'Hoje' | 'Esta Semana' | 'Este Mês'>('Hoje');
const isLoading = ref(false);
const errorMsg = ref('');
const users = ref<Array<{ id: string; name: string; email: string; role: string; online: boolean }>>([]);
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

const totalTickets = computed(() => metrics.value.openTickets + metrics.value.pendingTickets + metrics.value.closedTickets);
const onlineUsersCount = computed(() => users.value.filter((u) => u.online).length);
const maxQueueCount = computed(() => Math.max(...metrics.value.queueDistribution.map((q) => q.count), 1));

function pct(val: number): string {
  if (totalTickets.value === 0) return '0.0';
  return ((val / totalTickets.value) * 100).toFixed(1);
}

async function loadDashboard() {
  isLoading.value = true;
  errorMsg.value = '';
  try {
    const [dRes, uRes] = await Promise.all([
      apiFetch<{ metrics: DashboardMetrics }>('/api/dashboard'),
      apiFetch<{ users: any[] }>('/api/users'),
    ]);
    if (dRes.metrics) metrics.value = dRes.metrics;
    users.value = uRes.users || [];
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao carregar dados do dashboard';
  } finally {
    isLoading.value = false;
  }
}

onMounted(loadDashboard);
</script>
