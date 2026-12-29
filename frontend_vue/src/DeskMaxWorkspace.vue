<template>
  <div class="flex h-screen w-screen overflow-hidden bg-slate-950 text-slate-100">
    <!-- Sidebar -->
    <aside class="w-20 md:w-60 bg-slate-900 border-r border-slate-800 flex flex-col justify-between shrink-0">
      <div class="p-4 space-y-6">
        <div class="flex items-center gap-3 px-1">
          <img src="/branding/deskmax-logo.svg" alt="DeskMax CRM" class="w-9 h-9 rounded-xl shrink-0" />
          <div class="hidden md:block overflow-hidden">
            <p class="font-bold text-sm text-white truncate">DeskMax CRM</p>
            <p class="text-[11px] text-emerald-400 truncate">{{ session?.tenant?.name || 'v2.1.0 Multi-Tenant' }}</p>
          </div>
        </div>

        <nav class="space-y-1">
          <button
            v-for="item in navItems"
            :key="item.id"
            type="button"
            @click="currentTab = item.id"
            class="w-full flex items-center gap-3 px-3 py-2.5 rounded-xl text-xs font-semibold transition cursor-pointer"
            :class="currentTab === item.id ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30' : 'text-slate-400 hover:bg-slate-800/60 hover:text-white'"
          >
            <component :is="item.icon" class="w-4 h-4 shrink-0" />
            <span class="hidden md:inline truncate">{{ item.label }}</span>
          </button>
        </nav>
      </div>

      <div class="p-4 border-t border-slate-800 space-y-2">
        <button
          type="button"
          @click="openProfileModal"
          class="w-full flex items-center justify-center md:justify-start gap-3 px-3 py-2 rounded-xl text-xs text-slate-300 hover:bg-slate-800/60 transition cursor-pointer"
        >
          <UserCheck class="w-4 h-4 shrink-0 text-cyan-400" />
          <span class="hidden md:inline truncate">{{ session?.user?.name || 'Perfil & Senha' }}</span>
        </button>

        <button
          type="button"
          @click="handleLogout"
          class="w-full flex items-center justify-center md:justify-start gap-3 px-3 py-2 rounded-xl text-xs font-semibold text-red-300 hover:bg-red-950/40 transition cursor-pointer"
        >
          <LogOut class="w-4 h-4 shrink-0" />
          <span class="hidden md:inline">Sair</span>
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

    <!-- Modal Perfil & Alteração de Senha -->
    <div v-if="showProfileModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="changePassword" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <div>
          <h2 class="text-lg font-bold text-white">Perfil &amp; Segurança</h2>
          <p class="text-xs text-slate-400">
            {{ session?.user?.name }} ({{ session?.user?.email }}) · Papel: {{ session?.user?.role }}
          </p>
        </div>

        <div v-if="pwMsg" class="p-3 rounded-xl text-xs" :class="pwError ? 'bg-red-950/40 text-red-300 border border-red-500/40' : 'bg-emerald-950/40 text-emerald-300 border border-emerald-500/40'">
          {{ pwMsg }}
        </div>

        <div class="space-y-3">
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
import { ref } from 'vue';
import {
  Bot,
  GitBranch,
  Kanban,
  LayoutDashboard,
  LogOut,
  MessageSquare,
  Settings,
  Smartphone,
  UserCheck,
  Users,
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

defineProps<{
  session?: {
    user: { id: string; name: string; email: string; role: string };
    tenant: { id: string; name: string; plan: string };
  } | null;
}>();

type TabId = 'dashboard' | 'chat' | 'kanban' | 'contacts' | 'flows' | 'connections' | 'ai' | 'settings';

const currentTab = ref<TabId>('dashboard');
const showProfileModal = ref(false);
const currentPassword = ref('');
const newPassword = ref('');
const isSavingPw = ref(false);
const pwMsg = ref('');
const pwError = ref(false);

const navItems: Array<{ id: TabId; label: string; icon: any }> = [
  { id: 'dashboard', label: 'Dashboard', icon: LayoutDashboard },
  { id: 'chat', label: 'Atendimentos', icon: MessageSquare },
  { id: 'kanban', label: 'Funil Kanban', icon: Kanban },
  { id: 'contacts', label: 'Contatos', icon: Users },
  { id: 'flows', label: 'Fluxos & Bot', icon: GitBranch },
  { id: 'connections', label: 'Conexões & Anti-Ban', icon: Smartphone },
  { id: 'ai', label: 'IA Gemini & RAG', icon: Bot },
  { id: 'settings', label: 'Configurações', icon: Settings },
];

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
