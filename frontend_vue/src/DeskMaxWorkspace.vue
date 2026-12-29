<template>
  <div class="flex h-screen w-screen overflow-hidden bg-slate-950 text-slate-100">
    <!-- Sidebar -->
    <aside class="w-20 md:w-60 bg-slate-900 border-r border-slate-800 flex flex-col justify-between shrink-0">
      <div class="p-4 space-y-6">
        <div class="flex items-center gap-3 px-1">
          <img src="/branding/deskmax-logo.svg" alt="DeskMax CRM" class="w-9 h-9 rounded-xl shrink-0" />
          <div class="hidden md:block overflow-hidden">
            <p class="font-bold text-sm text-white truncate">DeskMax CRM</p>
            <p class="text-[11px] text-emerald-400 truncate">v2.1.0 Multi-Tenant</p>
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

      <div class="p-4 border-t border-slate-800">
        <button
          type="button"
          @click="handleLogout"
          class="w-full flex items-center justify-center md:justify-start gap-3 px-3 py-2.5 rounded-xl text-xs font-semibold text-red-300 hover:bg-red-950/40 transition cursor-pointer"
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

type TabId = 'dashboard' | 'chat' | 'kanban' | 'contacts' | 'flows' | 'connections' | 'ai' | 'settings';

const currentTab = ref<TabId>('dashboard');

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

async function handleLogout() {
  try {
    await apiFetch('/api/v1/auth/logout', { method: 'POST', body: {} });
  } finally {
    window.location.reload();
  }
}
</script>
