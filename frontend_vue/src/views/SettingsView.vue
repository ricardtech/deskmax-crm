<template>
  <main class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-8 space-y-6">
    <header class="pb-4 border-b border-slate-800">
      <h1 class="text-2xl font-bold text-slate-100">Configurações do Sistema</h1>
      <p class="text-xs text-slate-400 mt-1">Gerencie parâmetros da empresa, filas de atendimento, equipe de operadores, respostas rápidas e tags</p>
    </header>

    <!-- 6 Abas de Configurações -->
    <div class="flex flex-wrap p-1 bg-slate-900 border border-slate-800 rounded-xl w-fit text-xs font-semibold gap-1">
      <button
        v-for="stab in subTabs"
        :key="stab.key"
        type="button"
        @click="settingsSubTab = stab.key"
        :class="[
          'px-4 py-2 rounded-lg transition-colors',
          settingsSubTab === stab.key ? 'bg-emerald-500 text-slate-950 shadow-sm' : 'text-slate-400 hover:text-slate-200'
        ]"
      >
        {{ stab.label }}
      </button>
    </div>

    <div v-if="statusMsg" class="p-3 rounded-xl text-xs" :class="isError ? 'bg-red-950/30 border border-red-500/40 text-red-300' : 'bg-emerald-950/30 border border-emerald-500/40 text-emerald-300'">
      {{ statusMsg }}
    </div>

    <!-- Aba 1: Empresa & Geral -->
    <div v-if="settingsSubTab === 'company'" class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 max-w-3xl space-y-4">
      <div class="flex items-center justify-between">
        <h3 class="text-base font-bold text-slate-100">Informações Cadastrais da Empresa / Operador</h3>
        <div class="flex p-1 bg-slate-950 rounded-xl border border-slate-800 text-xs font-semibold">
          <button
            type="button"
            @click="companyDocType = 'cpf'"
            :class="['px-3 py-1 rounded-lg transition-colors', companyDocType === 'cpf' ? 'bg-emerald-500 text-slate-950 font-bold' : 'text-slate-400 hover:text-slate-200']"
          >
            Pessoa Física (CPF)
          </button>
          <button
            type="button"
            @click="companyDocType = 'cnpj'"
            :class="['px-3 py-1 rounded-lg transition-colors', companyDocType === 'cnpj' ? 'bg-emerald-500 text-slate-950 font-bold' : 'text-slate-400 hover:text-slate-200']"
          >
            Pessoa Jurídica (CNPJ)
          </button>
        </div>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 text-xs">
        <div>
          <label class="text-slate-400 block mb-1">Nome Fantasia / Marca</label>
          <input type="text" v-model="companySettings.fantasyName" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200" />
        </div>
        <div>
          <label class="text-slate-400 block mb-1">{{ companyDocType === 'cpf' ? 'Nome Completo do Titular' : 'Razão Social' }}</label>
          <input type="text" v-model="companySettings.legalName" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200" />
        </div>
        <div>
          <label class="text-slate-400 block mb-1">{{ companyDocType === 'cpf' ? 'CPF do Responsável' : 'CNPJ da Empresa' }}</label>
          <input
            type="text"
            v-model="companySettings.docNumber"
            :placeholder="companyDocType === 'cpf' ? '000.000.000-00' : '00.000.000/0001-00'"
            class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200 font-mono"
          />
        </div>
        <div>
          <label class="text-slate-400 block mb-1">Horário de Atendimento</label>
          <input type="text" v-model="companySettings.businessHours" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200" />
        </div>
      </div>
      <button type="button" @click="saveCompanySettings" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 font-bold text-xs hover:bg-emerald-400">
        Salvar Alterações
      </button>
    </div>

    <!-- Aba 2: Filas & Departamentos (CRUD Completo com Editar e Excluir) -->
    <div v-else-if="settingsSubTab === 'queues'" class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
      <div class="flex items-center justify-between">
        <div>
          <h3 class="text-base font-bold text-slate-100">Filas de Atendimento</h3>
          <p class="text-xs text-slate-400">Departamentos para roteamento de chamados e divisão de operadores</p>
        </div>
        <button type="button" @click="openNewQueue" class="px-3.5 py-1.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs flex items-center gap-1.5">
          <Plus class="w-4 h-4" /> Nova Fila
        </button>
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <div
          v-for="q in queues"
          :key="q.id"
          class="p-4 rounded-xl bg-slate-950 border border-slate-800 hover:border-slate-700 transition-all space-y-3 flex flex-col justify-between"
        >
          <div class="space-y-1.5">
            <div class="flex items-center justify-between">
              <span class="text-xs px-2 py-0.5 rounded-full font-bold border" :style="{ backgroundColor: `${q.color}20`, borderColor: `${q.color}40`, color: q.color }">
                ● {{ q.name }}
              </span>
              <span class="text-[10px] text-slate-500 font-mono">Ordem #{{ q.order }}</span>
            </div>
            <p class="text-xs text-slate-400 leading-relaxed">{{ q.greetingMessage || 'Sem mensagem de saudação' }}</p>
          </div>
          <div class="pt-2 border-t border-slate-800/80 flex items-center justify-end gap-2 text-xs">
            <button type="button" @click="editQueue(q)" class="px-2.5 py-1 rounded-lg bg-slate-900 hover:bg-slate-800 text-slate-300 hover:text-emerald-400 border border-slate-700 flex items-center gap-1 font-medium">
              <Edit class="w-3 h-3" /> Editar
            </button>
            <button type="button" @click="deleteQueue(q.id)" class="px-2.5 py-1 rounded-lg bg-slate-900 hover:bg-rose-950/40 text-slate-400 hover:text-rose-400 border border-slate-700 flex items-center gap-1 font-medium">
              <Trash2 class="w-3 h-3" /> Excluir
            </button>
          </div>
        </div>
        <p v-if="queues.length === 0" class="col-span-full text-xs text-slate-500 py-4">Nenhuma fila cadastrada.</p>
      </div>
    </div>

    <!-- Aba 3: Usuários & Atendentes (Criação real via /api/v1/users) -->
    <div v-else-if="settingsSubTab === 'users'" class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
      <div class="flex items-center justify-between">
        <div>
          <h3 class="text-base font-bold text-slate-100">Equipe de Atendentes</h3>
          <p class="text-xs text-slate-400">Usuários autorizados a responder chats e transferir tickets</p>
        </div>
        <button type="button" @click="showUserModal = true" class="px-3.5 py-1.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs flex items-center gap-1.5">
          <Plus class="w-4 h-4" /> Novo Atendente
        </button>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead>
            <tr class="border-b border-slate-800 text-slate-400">
              <th class="py-3 px-4">Nome</th>
              <th class="py-3 px-4">Email</th>
              <th class="py-3 px-4">Perfil</th>
              <th class="py-3 px-4">Status</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-800/60">
            <tr v-for="u in users" :key="u.id" class="hover:bg-slate-800/40">
              <td class="py-3 px-4 font-semibold text-slate-200">{{ u.name }}</td>
              <td class="py-3 px-4 text-slate-400">{{ u.email }}</td>
              <td class="py-3 px-4 text-emerald-400 font-medium uppercase">{{ u.role }}</td>
              <td class="py-3 px-4">
                <span :class="['px-2 py-0.5 rounded-full text-[10px] font-semibold flex items-center gap-1 w-fit', u.online ? 'bg-emerald-500/15 text-emerald-400' : 'bg-slate-800 text-slate-500']">
                  <span class="w-1.5 h-1.5 rounded-full" :class="u.online ? 'bg-emerald-400' : 'bg-slate-500'"></span>
                  {{ u.online ? 'Online' : 'Offline' }}
                </span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Aba 4: Respostas Rápidas (CRUD completo com Editar e Excluir) -->
    <div v-else-if="settingsSubTab === 'quick'" class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
      <div class="flex items-center justify-between">
        <h3 class="text-base font-bold text-slate-100">Atalhos de Respostas Rápidas</h3>
        <button type="button" @click="openNewQuickReply" class="px-3 py-1.5 rounded-xl bg-emerald-500 text-slate-950 font-bold text-xs flex items-center gap-1.5">
          <Plus class="w-4 h-4" /> Nova Resposta
        </button>
      </div>
      <div class="space-y-2">
        <div v-for="qr in quickReplies" :key="qr.id" class="p-3 rounded-xl bg-slate-950 border border-slate-800 flex justify-between items-center text-xs gap-4">
          <span class="font-mono text-emerald-400 font-bold shrink-0">{{ qr.shortcut }}</span>
          <div class="flex-1 min-w-0">
            <strong class="text-slate-200 block">{{ qr.title }}</strong>
            <span class="text-slate-400 block truncate">{{ qr.message }}</span>
          </div>
          <div class="flex items-center gap-2 shrink-0">
            <button type="button" @click="editQuickReply(qr)" class="px-2.5 py-1 rounded-lg bg-slate-900 text-slate-300 hover:text-emerald-400 border border-slate-700 inline-flex items-center gap-1">
              <Edit class="w-3 h-3" /> Editar
            </button>
            <button type="button" @click="deleteQuickReply(qr.id)" class="px-2.5 py-1 rounded-lg bg-slate-900 text-slate-400 hover:text-rose-400 border border-slate-700 inline-flex items-center gap-1">
              <Trash2 class="w-3 h-3" /> Excluir
            </button>
          </div>
        </div>
        <p v-if="quickReplies.length === 0" class="text-xs text-slate-500 py-4">Nenhuma resposta rápida cadastrada.</p>
      </div>
    </div>

    <!-- Aba 5: Tags & Etiquetas -->
    <div v-else-if="settingsSubTab === 'tags'" class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
      <div class="flex items-center justify-between">
        <h3 class="text-base font-bold text-slate-100">Etiquetas / Tags Comerciais</h3>
      </div>
      <div class="flex flex-wrap gap-2">
        <span v-for="tg in ['Lead Quente', 'Proposta Enviada', 'VIP', 'Cobrança', 'Suporte Crítico', 'Fechado']" :key="tg" class="px-3 py-1 rounded-full bg-slate-950 border border-slate-800 text-xs text-slate-200">
          🏷️ {{ tg }}
        </span>
      </div>
    </div>

    <!-- Aba 6: Integrações & APIs -->
    <div v-else class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 max-w-3xl space-y-4 text-xs">
      <h3 class="text-base font-bold text-slate-100">Servidores &amp; Webhooks Conectados</h3>
      <div class="space-y-3">
        <div class="p-3 rounded-xl bg-slate-950 border border-slate-800">
          <span class="text-slate-400 block mb-0.5">Webhook Evolution API (protegido por EVOLUTION_WEBHOOK_SECRET):</span>
          <code class="text-emerald-400">{{ originUrl }}/api/webhook/evolution</code>
        </div>
        <div class="p-3 rounded-xl bg-slate-950 border border-slate-800">
          <span class="text-slate-400 block mb-0.5">Streaming Tempo Real (SSE Multi-Tenant):</span>
          <code class="text-emerald-400">{{ originUrl }}/api/events/sse</code>
        </div>
        <div class="p-3 rounded-xl bg-slate-950 border border-slate-800">
          <span class="text-slate-400 block mb-0.5">Healthcheck &amp; Readiness:</span>
          <code class="text-emerald-400">{{ originUrl }}/healthz · {{ originUrl }}/readyz</code>
        </div>
      </div>
    </div>

    <!-- Modal Fila (Criar/Editar) -->
    <div v-if="showQueueModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4">
      <form @submit.prevent="saveQueue" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h3 class="text-base font-bold text-white">{{ editingQueueId ? 'Editar Fila' : 'Nova Fila' }}</h3>
        <input v-model="queueForm.name" required placeholder="Nome da fila" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <div class="flex items-center gap-3">
          <label class="text-xs text-slate-400">Cor:</label>
          <input v-model="queueForm.color" type="color" class="h-9 w-16 rounded bg-slate-950 border border-slate-800" />
        </div>
        <textarea v-model="queueForm.greetingMessage" placeholder="Mensagem de saudação" rows="3" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <div class="flex justify-end gap-2">
          <button type="button" @click="showQueueModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">Salvar</button>
        </div>
      </form>
    </div>

    <!-- Modal Resposta Rápida (Criar/Editar) -->
    <div v-if="showQuickModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4">
      <form @submit.prevent="saveQuickReply" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h3 class="text-base font-bold text-white">{{ editingQuickId ? 'Editar Resposta Rápida' : 'Nova Resposta Rápida' }}</h3>
        <input v-model="quickForm.shortcut" required placeholder="/atalho" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white font-mono" />
        <input v-model="quickForm.title" required placeholder="Título" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <textarea v-model="quickForm.message" required placeholder="Texto da mensagem" rows="3" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <div class="flex justify-end gap-2">
          <button type="button" @click="showQuickModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">Salvar</button>
        </div>
      </form>
    </div>

    <!-- Modal Novo Atendente -->
    <div v-if="showUserModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4">
      <form @submit.prevent="createUser" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h3 class="text-base font-bold text-white">Novo Atendente</h3>
        <input v-model="userForm.name" required placeholder="Nome completo" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <input v-model="userForm.email" type="email" required placeholder="email@empresa.com" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <input v-model="userForm.password" type="password" minlength="8" required placeholder="Senha inicial (mín. 8 caracteres)" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <select v-model="userForm.role" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white">
          <option value="agent">Atendente (agent)</option>
          <option value="supervisor">Supervisor (supervisor)</option>
          <option value="admin">Administrador (admin)</option>
        </select>
        <div class="flex justify-end gap-2">
          <button type="button" @click="showUserModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">Criar Usuário</button>
        </div>
      </form>
    </div>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { Edit, Plus, Trash2 } from '@lucide/vue';
import { apiFetch } from '../api/client';
import type { QueueRecord, QuickReplyRecord } from '../types/crm';

const subTabs = [
  { key: 'company', label: 'Empresa & Geral' },
  { key: 'queues', label: 'Filas & Departamentos' },
  { key: 'users', label: 'Usuários & Atendentes' },
  { key: 'quick', label: 'Respostas Rápidas' },
  { key: 'tags', label: 'Tags & Etiquetas' },
  { key: 'integrations', label: 'Integrações & APIs' },
] as const;

const settingsSubTab = ref<(typeof subTabs)[number]['key']>('company');
const companyDocType = ref<'cpf' | 'cnpj'>('cnpj');
const companySettings = ref({
  fantasyName: 'DeskMax CRM',
  legalName: 'RicardTech Tecnologia Ltda',
  docNumber: '',
  businessHours: '08:00 - 20:00 (Seg a Sáb)',
});

const queues = ref<QueueRecord[]>([]);
const quickReplies = ref<QuickReplyRecord[]>([]);
const users = ref<Array<{ id: string; name: string; email: string; role: string; online: boolean }>>([]);
const statusMsg = ref('');
const isError = ref(false);
const originUrl = typeof window !== 'undefined' ? window.location.origin : '';

const showQueueModal = ref(false);
const editingQueueId = ref<string | null>(null);
const queueForm = ref({ name: '', color: '#10b981', greetingMessage: '' });

const showQuickModal = ref(false);
const editingQuickId = ref<string | null>(null);
const quickForm = ref({ shortcut: '', title: '', message: '' });

const showUserModal = ref(false);
const userForm = ref({ name: '', email: '', password: '', role: 'agent' });

function setStatus(msg: string, err = false) {
  statusMsg.value = msg;
  isError.value = err;
}

function saveCompanySettings() {
  localStorage.setItem('deskmax_company_settings', JSON.stringify(companySettings.value));
  setStatus('Parâmetros da empresa salvos localmente.');
}

async function loadAll() {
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
    setStatus(err?.message || 'Erro ao carregar configurações', true);
  }
}

function openNewQueue() {
  editingQueueId.value = null;
  queueForm.value = { name: '', color: '#10b981', greetingMessage: '' };
  showQueueModal.value = true;
}

function editQueue(q: QueueRecord) {
  editingQueueId.value = q.id;
  queueForm.value = { name: q.name, color: q.color, greetingMessage: q.greetingMessage || '' };
  showQueueModal.value = true;
}

async function saveQueue() {
  try {
    if (editingQueueId.value) {
      await apiFetch(`/api/queues/${editingQueueId.value}`, { method: 'PUT', body: queueForm.value });
      setStatus('Fila atualizada com sucesso!');
    } else {
      await apiFetch('/api/queues', { method: 'POST', body: queueForm.value });
      setStatus('Fila criada com sucesso!');
    }
    showQueueModal.value = false;
    await loadAll();
  } catch (err: any) {
    setStatus(err?.message || 'Erro ao salvar fila', true);
  }
}

async function deleteQueue(id: string) {
  try {
    await apiFetch(`/api/queues/${id}`, { method: 'DELETE' });
    setStatus('Fila excluída.');
    await loadAll();
  } catch (err: any) {
    setStatus(err?.message || 'Erro ao excluir fila', true);
  }
}

function openNewQuickReply() {
  editingQuickId.value = null;
  quickForm.value = { shortcut: '', title: '', message: '' };
  showQuickModal.value = true;
}

function editQuickReply(qr: QuickReplyRecord) {
  editingQuickId.value = qr.id;
  quickForm.value = { shortcut: qr.shortcut, title: qr.title, message: qr.message };
  showQuickModal.value = true;
}

async function saveQuickReply() {
  try {
    if (editingQuickId.value) {
      await apiFetch(`/api/quick-replies/${editingQuickId.value}`, { method: 'PUT', body: quickForm.value });
      setStatus('Resposta rápida atualizada!');
    } else {
      await apiFetch('/api/quick-replies', { method: 'POST', body: quickForm.value });
      setStatus('Resposta rápida criada!');
    }
    showQuickModal.value = false;
    await loadAll();
  } catch (err: any) {
    setStatus(err?.message || 'Erro ao salvar resposta rápida', true);
  }
}

async function deleteQuickReply(id: string) {
  try {
    await apiFetch(`/api/quick-replies/${id}`, { method: 'DELETE' });
    setStatus('Resposta rápida excluída.');
    await loadAll();
  } catch (err: any) {
    setStatus(err?.message || 'Erro ao excluir resposta rápida', true);
  }
}

async function createUser() {
  try {
    await apiFetch('/api/v1/users', { method: 'POST', body: userForm.value });
    userForm.value = { name: '', email: '', password: '', role: 'agent' };
    showUserModal.value = false;
    setStatus('Atendente criado com sucesso!');
    await loadAll();
  } catch (err: any) {
    setStatus(err?.message || 'Erro ao criar atendente (requer papel admin)', true);
  }
}

onMounted(() => {
  const saved = localStorage.getItem('deskmax_company_settings');
  if (saved) {
    try {
      companySettings.value = { ...companySettings.value, ...JSON.parse(saved) };
    } catch {
      // ignore invalid storage
    }
  }
  loadAll();
});
</script>
