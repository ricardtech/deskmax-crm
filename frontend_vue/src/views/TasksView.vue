<template>
  <main class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-8 space-y-6">
    <header class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-800">
      <div>
        <h1 class="text-2xl font-bold text-slate-100">Tarefas &amp; Lembretes de Renovação</h1>
        <p class="text-xs text-slate-400 mt-1">Acompanhe retornos de teste, cobranças PIX e renovações agendadas</p>
      </div>
      <button type="button" @click="showModal = true" class="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs flex items-center gap-1.5">
        <Plus class="w-4 h-4" /> Nova Tarefa
      </button>
    </header>

    <div v-if="errorMsg" class="p-3 rounded-xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">{{ errorMsg }}</div>

    <div class="space-y-2.5">
      <div v-if="isLoading" class="text-xs text-slate-400 py-8 text-center">Carregando tarefas...</div>
      <div v-else-if="tasks.length === 0" class="text-xs text-slate-500 py-8 text-center">Nenhuma tarefa cadastrada.</div>
      <div
        v-for="t in tasks"
        :key="t.id"
        class="p-4 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-wrap items-center justify-between gap-4"
      >
        <div class="flex items-start gap-3">
          <button
            type="button"
            @click="toggleDone(t)"
            class="mt-0.5 w-5 h-5 rounded-md border flex items-center justify-center text-xs"
            :class="t.status === 'done' ? 'bg-emerald-500 border-emerald-500 text-slate-950 font-bold' : 'border-slate-600 text-transparent'"
          >
            ✓
          </button>
          <div>
            <p class="text-sm font-semibold" :class="t.status === 'done' ? 'line-through text-slate-500' : 'text-white'">{{ t.title }}</p>
            <p v-if="t.description" class="text-xs text-slate-400">{{ t.description }}</p>
            <div class="flex items-center gap-3 text-[11px] text-slate-500 mt-1">
              <span v-if="t.contactName" class="text-cyan-400">Contato: {{ t.contactName }}</span>
              <span v-if="t.dueAt">Prazo: {{ new Date(t.dueAt).toLocaleString('pt-BR') }}</span>
              <span class="uppercase">{{ t.priority }}</span>
            </div>
          </div>
        </div>
        <button type="button" @click="deleteTask(t.id)" class="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-400 hover:text-rose-400 text-xs inline-flex items-center gap-1">
          <Trash2 class="w-3 h-3" /> Excluir
        </button>
      </div>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="createTask" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">Nova Tarefa / Lembrete</h2>
        <div class="space-y-3 text-xs">
          <input v-model="form.title" required placeholder="Título (ex: Cobrar renovação mensal)" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          <textarea v-model="form.description" placeholder="Observações" rows="2" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          <select v-model="form.priority" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white">
            <option value="low">Baixa</option>
            <option value="normal">Normal</option>
            <option value="high">Alta</option>
          </select>
        </div>
        <div class="flex justify-end gap-2">
          <button type="button" @click="showModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">Criar Tarefa</button>
        </div>
      </form>
    </div>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { Plus, Trash2 } from '@lucide/vue';
import { apiFetch } from '../api/client';

const tasks = ref<any[]>([]);
const isLoading = ref(false);
const errorMsg = ref('');
const showModal = ref(false);
const form = ref({ title: '', description: '', priority: 'normal' });

async function loadTasks() {
  isLoading.value = true;
  try {
    const res = await apiFetch<{ tasks: any[] }>('/api/tasks');
    tasks.value = res.tasks || [];
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao carregar tarefas';
  } finally {
    isLoading.value = false;
  }
}

async function createTask() {
  await apiFetch('/api/tasks', { method: 'POST', body: form.value });
  form.value = { title: '', description: '', priority: 'normal' };
  showModal.value = false;
  await loadTasks();
}

async function toggleDone(t: any) {
  const next = t.status === 'done' ? 'pending' : 'done';
  await apiFetch(`/api/tasks/${t.id}`, { method: 'PUT', body: { status: next } });
  await loadTasks();
}

async function deleteTask(id: string) {
  await apiFetch(`/api/tasks/${id}`, { method: 'DELETE' });
  await loadTasks();
}

onMounted(loadTasks);
</script>
