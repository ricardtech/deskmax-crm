<template>
  <main class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-6 md:p-8 space-y-6">
    <header class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">Configurações do Tenant</h1>
        <p class="text-sm text-slate-400">Filas de atendimento, equipe e respostas rápidas persistidas no PostgreSQL</p>
      </div>
      <div class="flex gap-2 bg-slate-900 p-1 rounded-xl border border-slate-800">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          type="button"
          @click="subTab = tab.id"
          class="px-3 py-1.5 rounded-lg text-xs font-semibold transition"
          :class="subTab === tab.id ? 'bg-emerald-500 text-slate-950' : 'text-slate-300 hover:text-white'"
        >
          {{ tab.label }}
        </button>
      </div>
    </header>

    <div v-if="errorMsg" class="p-3 rounded-xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">
      {{ errorMsg }}
    </div>

    <!-- Filas -->
    <section v-if="subTab === 'queues'" class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-base font-semibold text-white">Filas de Atendimento (/api/queues)</h2>
        <button type="button" @click="showQueueModal = true" class="px-3 py-1.5 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">+ Nova Fila</button>
      </div>
      <div class="space-y-2">
        <div v-for="q in queues" :key="q.id" class="flex items-center justify-between p-3 rounded-xl bg-slate-950/70 border border-slate-800">
          <div class="flex items-center gap-3">
            <span class="w-3 h-3 rounded-full" :style="{ backgroundColor: q.color }" />
            <div>
              <p class="text-sm font-semibold text-white">{{ q.name }}</p>
              <p class="text-xs text-slate-400">{{ q.greetingMessage || 'Sem saudação configurada' }}</p>
            </div>
          </div>
          <button type="button" @click="deleteQueue(q.id)" class="text-xs text-red-400 hover:underline">Excluir</button>
        </div>
        <p v-if="queues.length === 0" class="text-xs text-slate-500 py-4">Nenhuma fila cadastrada.</p>
      </div>
    </section>

    <!-- Respostas Rápidas -->
    <section v-else-if="subTab === 'quick'" class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-base font-semibold text-white">Respostas Rápidas (/api/quick-replies)</h2>
        <button type="button" @click="showQuickModal = true" class="px-3 py-1.5 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">+ Nova Resposta</button>
      </div>
      <div class="space-y-2">
        <div v-for="qr in quickReplies" :key="qr.id" class="flex items-center justify-between p-3 rounded-xl bg-slate-950/70 border border-slate-800">
          <div>
            <p class="text-sm font-semibold text-white">
              <span class="font-mono text-emerald-400 mr-2">{{ qr.shortcut }}</span>{{ qr.title }}
            </p>
            <p class="text-xs text-slate-400 mt-0.5">{{ qr.message }}</p>
          </div>
          <button type="button" @click="deleteQuickReply(qr.id)" class="text-xs text-red-400 hover:underline">Excluir</button>
        </div>
        <p v-if="quickReplies.length === 0" class="text-xs text-slate-500 py-4">Nenhuma resposta rápida cadastrada.</p>
      </div>
    </section>

    <!-- Usuários -->
    <section v-else class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-base font-semibold text-white">Atendentes do Tenant (/api/users)</h2>
      </div>
      <div class="space-y-2">
        <div v-for="u in users" :key="u.id" class="flex items-center justify-between p-3 rounded-xl bg-slate-950/70 border border-slate-800">
          <div>
            <p class="text-sm font-semibold text-white">{{ u.name }}</p>
            <p class="text-xs text-slate-400">{{ u.email }} · {{ u.role }}</p>
          </div>
          <span class="px-2 py-0.5 rounded-full text-[11px]" :class="u.online ? 'bg-emerald-500/20 text-emerald-300' : 'bg-slate-800 text-slate-400'">
            {{ u.online ? 'Online' : 'Offline' }}
          </span>
        </div>
      </div>
    </section>

    <div v-if="showQueueModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4">
      <form @submit.prevent="createQueue" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h3 class="text-base font-bold text-white">Nova Fila</h3>
        <input v-model="queueForm.name" required placeholder="Nome da fila" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <input v-model="queueForm.color" type="color" class="h-10 w-20 rounded bg-slate-950 border border-slate-800" />
        <textarea v-model="queueForm.greetingMessage" placeholder="Mensagem de saudação (opcional)" rows="3" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <div class="flex justify-end gap-2">
          <button type="button" @click="showQueueModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">Salvar</button>
        </div>
      </form>
    </div>

    <div v-if="showQuickModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4">
      <form @submit.prevent="createQuickReply" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h3 class="text-base font-bold text-white">Nova Resposta Rápida</h3>
        <input v-model="quickForm.shortcut" required placeholder="/atalho" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <input v-model="quickForm.title" required placeholder="Título" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <textarea v-model="quickForm.message" required placeholder="Texto da mensagem" rows="3" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <div class="flex justify-end gap-2">
          <button type="button" @click="showQuickModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">Salvar</button>
        </div>
      </form>
    </div>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { apiFetch } from '../api/client';
import type { QueueRecord, QuickReplyRecord } from '../types/crm';

const tabs = [
  { id: 'queues', label: 'Filas' },
  { id: 'quick', label: 'Respostas Rápidas' },
  { id: 'users', label: 'Equipe' },
] as const;

const subTab = ref<'queues' | 'quick' | 'users'>('queues');
const queues = ref<QueueRecord[]>([]);
const quickReplies = ref<QuickReplyRecord[]>([]);
const users = ref<Array<{ id: string; name: string; email: string; role: string; online: boolean }>>([]);
const errorMsg = ref('');

const showQueueModal = ref(false);
const queueForm = ref({ name: '', color: '#10b981', greetingMessage: '' });

const showQuickModal = ref(false);
const quickForm = ref({ shortcut: '', title: '', message: '' });

async function loadAll() {
  errorMsg.value = '';
  try {
    const [qRes, qrRes, uRes] = await Promise.all([
      apiFetch<{ queues: QueueRecord[] }>('/api/queues'),
      apiFetch<{ quickReplies: QuickReplyRecord[] }>('/api/quick-replies'),
      apiFetch<{ users: any[] }>('/api/users'),
    ]);
    queues.value = qRes.queues || [];
    quickReplies.value = qrRes.quickReplies || [];
    users.value = uRes.users || [];
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao carregar configurações';
  }
}

async function createQueue() {
  try {
    await apiFetch('/api/queues', { method: 'POST', body: queueForm.value });
    queueForm.value = { name: '', color: '#10b981', greetingMessage: '' };
    showQueueModal.value = false;
    await loadAll();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao criar fila';
  }
}

async function deleteQueue(id: string) {
  try {
    await apiFetch(`/api/queues/${id}`, { method: 'DELETE' });
    await loadAll();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao excluir fila';
  }
}

async function createQuickReply() {
  try {
    await apiFetch('/api/quick-replies', { method: 'POST', body: quickForm.value });
    quickForm.value = { shortcut: '', title: '', message: '' };
    showQuickModal.value = false;
    await loadAll();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao criar resposta rápida';
  }
}

async function deleteQuickReply(id: string) {
  try {
    await apiFetch(`/api/quick-replies/${id}`, { method: 'DELETE' });
    await loadAll();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao excluir resposta rápida';
  }
}

onMounted(loadAll);
</script>
