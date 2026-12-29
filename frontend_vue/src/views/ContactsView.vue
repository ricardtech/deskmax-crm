<template>
  <main class="flex flex-col flex-1 h-full overflow-hidden bg-slate-950 p-6 md:p-8 space-y-6">
    <header class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">Contatos &amp; Leads</h1>
        <p class="text-sm text-slate-400">CRM multi-tenant sincronizado com PostgreSQL</p>
      </div>
      <div class="flex items-center gap-3">
        <div class="relative">
          <Search class="w-4 h-4 text-slate-400 absolute left-3 top-2.5" />
          <input
            v-model="search"
            @keyup.enter="loadContacts"
            type="text"
            placeholder="Buscar nome, telefone ou CPF/CNPJ..."
            class="pl-9 pr-3 py-2 rounded-xl bg-slate-900 border border-slate-800 text-xs text-slate-200 w-64 focus:outline-none focus:border-emerald-500/50"
          />
        </div>
        <button
          type="button"
          @click="openCreate"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 text-xs font-bold transition"
        >
          <Plus class="w-4 h-4" />
          Novo Contato
        </button>
      </div>
    </header>

    <div v-if="errorMsg" class="p-3 rounded-xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">
      {{ errorMsg }}
    </div>

    <div class="flex-1 overflow-auto rounded-2xl border border-slate-800 bg-slate-900/60">
      <table class="w-full text-left border-collapse">
        <thead class="bg-slate-900 text-[11px] uppercase text-slate-400 border-b border-slate-800">
          <tr>
            <th class="px-4 py-3">Nome</th>
            <th class="px-4 py-3">WhatsApp</th>
            <th class="px-4 py-3">E-mail</th>
            <th class="px-4 py-3">Documento</th>
            <th class="px-4 py-3">Status LGPD</th>
            <th class="px-4 py-3 text-right">Ações</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/70 text-sm">
          <tr v-if="isLoading">
            <td colspan="6" class="px-4 py-8 text-center text-slate-400">Carregando contatos...</td>
          </tr>
          <tr v-else-if="contacts.length === 0">
            <td colspan="6" class="px-4 py-8 text-center text-slate-500">Nenhum contato encontrado.</td>
          </tr>
          <tr v-for="c in contacts" :key="c.id" class="hover:bg-slate-800/30">
            <td class="px-4 py-3 font-medium text-white">{{ c.name }}</td>
            <td class="px-4 py-3 font-mono text-xs text-slate-300">{{ c.number }}</td>
            <td class="px-4 py-3 text-xs text-slate-400">{{ c.email || '—' }}</td>
            <td class="px-4 py-3 font-mono text-xs text-slate-400">{{ c.document || '—' }}</td>
            <td class="px-4 py-3">
              <span
                class="px-2 py-0.5 rounded-full text-[11px] font-semibold"
                :class="c.optOut ? 'bg-red-500/20 text-red-300' : 'bg-emerald-500/20 text-emerald-300'"
              >
                {{ c.optOut ? 'Opt-Out' : 'Ativo' }}
              </span>
            </td>
            <td class="px-4 py-3 text-right space-x-2">
              <button type="button" @click="openEdit(c)" class="text-xs text-cyan-400 hover:underline">Editar</button>
              <button type="button" @click="removeContact(c.id)" class="text-xs text-red-400 hover:underline">Excluir</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="saveContact" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">{{ editingId ? 'Editar Contato' : 'Novo Contato' }}</h2>
        <div class="space-y-3">
          <div>
            <label class="block text-xs text-slate-400 mb-1">Nome *</label>
            <input v-model="form.name" required class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1">WhatsApp / Telefone *</label>
            <input v-model="form.number" required placeholder="5511999999999" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1">E-mail</label>
            <input v-model="form.email" type="email" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1">CPF / CNPJ</label>
            <input v-model="form.document" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <button type="button" @click="showModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" :disabled="isSaving" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">
            {{ isSaving ? 'Salvando...' : 'Salvar' }}
          </button>
        </div>
      </form>
    </div>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { Plus, Search } from '@lucide/vue';
import { apiFetch } from '../api/client';
import type { ContactItem } from '../types/crm';

const contacts = ref<ContactItem[]>([]);
const search = ref('');
const isLoading = ref(false);
const isSaving = ref(false);
const errorMsg = ref('');
const showModal = ref(false);
const editingId = ref<string | null>(null);
const form = ref({ name: '', number: '', email: '', document: '' });

async function loadContacts() {
  isLoading.value = true;
  errorMsg.value = '';
  try {
    const res = await apiFetch<{ contacts: ContactItem[] }>('/api/contacts', { query: { q: search.value } });
    contacts.value = res.contacts || [];
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao carregar contatos';
  } finally {
    isLoading.value = false;
  }
}

function openCreate() {
  editingId.value = null;
  form.value = { name: '', number: '', email: '', document: '' };
  showModal.value = true;
}

function openEdit(c: ContactItem) {
  editingId.value = c.id;
  form.value = {
    name: c.name,
    number: c.number,
    email: c.email || '',
    document: c.document || '',
  };
  showModal.value = true;
}

async function saveContact() {
  isSaving.value = true;
  errorMsg.value = '';
  try {
    const body = {
      name: form.value.name,
      number: form.value.number,
      email: form.value.email || null,
      document: form.value.document || null,
    };
    if (editingId.value) {
      await apiFetch(`/api/contacts/${editingId.value}`, { method: 'PUT', body });
    } else {
      await apiFetch('/api/contacts', { method: 'POST', body });
    }
    showModal.value = false;
    await loadContacts();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao salvar contato';
  } finally {
    isSaving.value = false;
  }
}

async function removeContact(id: string) {
  try {
    await apiFetch(`/api/contacts/${id}`, { method: 'DELETE' });
    await loadContacts();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao excluir contato';
  }
}

onMounted(loadContacts);
</script>
