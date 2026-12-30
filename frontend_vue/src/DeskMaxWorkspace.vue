<template>
  <div class="flex h-screen w-screen overflow-hidden bg-slate-950 text-slate-100 font-sans antialiased">
    <!-- BARRA LATERAL PRINCIPAL (ESTILO DESKCOMM / VBSOLUTION) -->
    <aside class="flex flex-col items-center justify-between w-16 py-4 bg-slate-900 border-r border-slate-800 shrink-0 z-20">
      <div class="flex flex-col items-center gap-5">
        <!-- Logo 3D Oficial DeskMax CRM -->
        <div class="relative group cursor-pointer" @click="currentTab = 'dashboard'" title="DeskMax CRM - Ir para Dashboard">
          <img
            src="/branding/deskmax-logo-3d.jpg"
            alt="DeskMax CRM Logo 3D"
            class="w-10 h-10 rounded-xl object-cover border border-emerald-500/30 shadow-lg shadow-emerald-500/20 transition-transform group-hover:scale-105"
          />
          <span class="absolute -bottom-0.5 -right-0.5 flex h-2.5 w-2.5">
            <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span>
            <span class="relative inline-flex rounded-full h-2.5 w-2.5 bg-emerald-500"></span>
          </span>
        </div>

        <!-- Navegação Principal Oficial -->
        <nav class="flex flex-col gap-2">
          <button
            v-for="item in navItems"
            :key="item.id"
            type="button"
            @click="currentTab = item.id"
            :class="[
              'p-2.5 rounded-xl transition-all relative group cursor-pointer',
              currentTab === item.id
                ? 'bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 shadow-sm shadow-emerald-500/20'
                : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200'
            ]"
            :title="item.title"
          >
            <component :is="item.icon" class="w-5 h-5" />
            <span class="absolute left-16 px-2.5 py-1 rounded-md bg-slate-800 text-slate-200 text-xs font-medium whitespace-nowrap opacity-0 pointer-events-none group-hover:opacity-100 transition-opacity z-50 shadow-lg border border-slate-700">
              {{ item.label }}
            </span>
          </button>
        </nav>
      </div>

      <!-- Rodapé da Barra Lateral: Escudo Anti-Ban & Perfil -->
      <div class="flex flex-col items-center gap-3">
        <button
          type="button"
          @click="openAntiBanModal"
          class="p-2 rounded-xl bg-emerald-950/60 text-emerald-400 border border-emerald-800/40 hover:bg-emerald-900/50 transition-colors cursor-pointer"
          title="Blindagem Anti-Ban"
        >
          <ShieldCheck class="w-5 h-5" />
        </button>
        <button
          type="button"
          @click="openProfileModal"
          class="w-9 h-9 rounded-xl bg-gradient-to-tr from-emerald-600 to-teal-500 text-slate-950 flex items-center justify-center text-xs font-bold shadow-md cursor-pointer hover:brightness-110 transition"
          :title="`${session?.user?.name || 'Usuário'} (${session?.user?.role || 'admin'})`"
        >
          {{ userInitials }}
        </button>
      </div>
    </aside>

    <!-- View Ativa -->
    <DashboardView v-if="currentTab === 'dashboard'" />
    <ChatInboxView v-else-if="currentTab === 'chat'" />
    <KanbanView v-else-if="currentTab === 'kanban'" />
    <ContactsView v-else-if="currentTab === 'contacts'" />
    <FlowsView v-else-if="currentTab === 'flows'" />
    <ConnectionsView v-else-if="currentTab === 'connections'" />
    <AiKnowledgeView v-else-if="currentTab === 'ai'" />
    <SettingsView v-else />

    <!-- Modal Blindagem Anti-Ban -->
    <div v-if="showAntiBanModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <div class="w-full max-w-lg rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2.5">
            <ShieldCheck class="w-6 h-6 text-emerald-400" />
            <h2 class="text-lg font-bold text-white">Blindagem Anti-Ban &amp; LGPD</h2>
          </div>
          <button type="button" @click="showAntiBanModal = false" class="text-xs text-slate-400 hover:text-white">Fechar</button>
        </div>
        <div v-if="antiBanData" class="grid grid-cols-2 gap-3 text-xs">
          <div class="p-3 rounded-xl bg-slate-950 border border-slate-800">
            <p class="text-slate-400">Saúde da Operação</p>
            <p class="text-xl font-bold mt-1" :style="{ color: antiBanData.riskColor }">{{ antiBanData.healthScore }}% ({{ antiBanData.riskLevel }})</p>
          </div>
          <div class="p-3 rounded-xl bg-slate-950 border border-slate-800">
            <p class="text-slate-400">Jitter Humano</p>
            <p class="text-sm font-semibold text-white mt-1">{{ antiBanData.jitterMin }}s – {{ antiBanData.jitterMax }}s</p>
          </div>
          <div class="p-3 rounded-xl bg-slate-950 border border-slate-800">
            <p class="text-slate-400">Horário Comercial</p>
            <p class="text-sm font-semibold text-white mt-1">{{ antiBanData.businessHours?.range }}</p>
          </div>
          <div class="p-3 rounded-xl bg-slate-950 border border-slate-800">
            <p class="text-slate-400">Opt-Out LGPD</p>
            <p class="text-sm font-semibold text-white mt-1">{{ antiBanData.optOut?.totalDetected ?? 0 }} detectados</p>
          </div>
        </div>
        <p v-else class="text-xs text-slate-400 py-4 text-center">Carregando status Anti-Ban...</p>
      </div>
    </div>

    <!-- Modal Perfil, Troca de Senha & Logout -->
    <div v-if="showProfileModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="changePassword" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <div class="flex items-center justify-between">
          <div>
            <h2 class="text-lg font-bold text-white">{{ session?.user?.name || 'Perfil do Operador' }}</h2>
            <p class="text-xs text-slate-400">
              {{ session?.user?.email }} · {{ session?.tenant?.name }} ({{ session?.user?.role }})
            </p>
          </div>
          <button type="button" @click="handleLogout" class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-red-950/50 hover:bg-red-900/60 text-xs font-semibold text-red-300">
            <LogOut class="w-3.5 h-3.5" />
            Sair
          </button>
        </div>

        <div v-if="pwMsg" class="p-3 rounded-xl text-xs" :class="pwError ? 'bg-red-950/40 text-red-300 border border-red-500/40' : 'bg-emerald-950/40 text-emerald-300 border border-emerald-500/40'">
          {{ pwMsg }}
        </div>

        <div class="space-y-3 pt-2 border-t border-slate-800">
          <p class="text-xs font-semibold text-slate-300">Alterar Senha</p>
          <div>
            <label class="block text-xs text-slate-400 mb-1">Senha Atual</label>
            <input v-model="currentPassword" type="password" required class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1">Nova Senha (mín. 8 caracteres)</label>
            <input v-model="newPassword" type="password" minlength="8" required class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
        </div>

        <div class="flex justify-end gap-2">
          <button type="button" @click="showProfileModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Fechar</button>
          <button type="submit" :disabled="isSavingPw" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">
            {{ isSavingPw ? 'Salvando...' : 'Alterar Senha' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import {
  Kanban,
  LayoutDashboard,
  LogOut,
  MessageSquare,
  Radio,
  Settings,
  ShieldCheck,
  Sparkles,
  Users,
  Workflow,
} from '@lucide/vue';
import { apiFetch } from './api/client';
import DashboardView from './views/DashboardView.vue';
import ChatInboxView from './views/ChatInboxView.vue';
import KanbanView from './views/KanbanView.vue';
import ContactsView from './views/ContactsView.vue';
import FlowsView from './views/FlowsView.vue';
import ConnectionsView from './views/ConnectionsView.vue';
import AiKnowledgeView from './views/AiKnowledgeView.vue';
import SettingsView from './views/SettingsView.vue';

const props = defineProps<{
  session?: {
    user: { id: string; name: string; email: string; role: string };
    tenant: { id: string; name: string; plan: string };
  } | null;
}>();

type TabId = 'dashboard' | 'chat' | 'kanban' | 'contacts' | 'flows' | 'connections' | 'ai' | 'settings';

const currentTab = ref<TabId>('dashboard');
const showProfileModal = ref(false);
const showAntiBanModal = ref(false);
const antiBanData = ref<any>(null);
const currentPassword = ref('');
const newPassword = ref('');
const isSavingPw = ref(false);
const pwMsg = ref('');
const pwError = ref(false);

const userInitials = computed(() => {
  const name = props.session?.user?.name || 'DM';
  const parts = name.trim().split(/\s+/);
  return parts.length >= 2 ? (parts[0][0] + parts[1][0]).toUpperCase() : name.slice(0, 2).toUpperCase();
});

const navItems: Array<{ id: TabId; label: string; title: string; icon: any }> = [
  { id: 'dashboard', label: 'Dashboard', title: 'Dashboard Executivo & Métricas', icon: LayoutDashboard },
  { id: 'chat', label: 'Atendimentos', title: 'Central de Atendimento', icon: MessageSquare },
  { id: 'kanban', label: 'CRM Kanban', title: 'CRM Kanban de Oportunidades', icon: Kanban },
  { id: 'contacts', label: 'Contatos & 360', title: 'Contatos & Customer 360', icon: Users },
  { id: 'flows', label: 'Flowbuilder', title: 'Flowbuilder Visual (Chatbot)', icon: Workflow },
  { id: 'connections', label: 'Conexões', title: 'Conexões (WhatsApp, Instagram, Facebook, Telegram)', icon: Radio },
  { id: 'ai', label: 'Brain.IA', title: 'Brain.IA - Inteligência Artificial & RAG', icon: Sparkles },
  { id: 'settings', label: 'Configurações', title: 'Configurações do Sistema', icon: Settings },
];

async function openAntiBanModal() {
  showAntiBanModal.value = true;
  try {
    const res = await apiFetch<{ antiban: any }>('/api/antiban/status');
    antiBanData.value = res.antiban;
  } catch {
    antiBanData.value = null;
  }
}

function openProfileModal() {
  pwMsg.value = '';
  pwError.value = false;
  currentPassword.value = '';
  newPassword.value = '';
  showProfileModal.value = true;
}

async function changePassword() {
  isSavingPw.value = true;
  pwMsg.value = '';
  pwError.value = false;
  try {
    await apiFetch('/api/v1/auth/change-password', {
      method: 'POST',
      body: { currentPassword: currentPassword.value, newPassword: newPassword.value },
    });
    pwMsg.value = 'Senha alterada com sucesso!';
    currentPassword.value = '';
    newPassword.value = '';
  } catch (err: any) {
    pwError.value = true;
    pwMsg.value = err?.message || 'Erro ao alterar senha';
  } finally {
    isSavingPw.value = false;
  }
}

async function handleLogout() {
  try {
    await apiFetch('/api/v1/auth/logout', { method: 'POST', body: {} });
  } finally {
    window.location.reload();
  }
}
</script>
