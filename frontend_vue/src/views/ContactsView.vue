<template>
  <main class="flex flex-col flex-1 h-full overflow-hidden bg-slate-950 p-8 space-y-6">
    <header class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-800">
      <div>
        <h1 class="text-2xl font-bold text-slate-100 flex items-center gap-3">
          Gestão de Contatos &amp; Customer 360
          <span class="text-xs px-2.5 py-1 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-semibold">
            {{ contacts.length }} contatos
          </span>
        </h1>
        <p class="text-xs text-slate-400 mt-1">Base unificada de clientes com enriquecimento cadastral automático via CNPJ (BrasilAPI) e CEP (ViaCEP)</p>
      </div>

      <div class="flex items-center gap-3">
        <button
          type="button"
          @click="showImportModal = true"
          class="px-4 py-2 rounded-xl bg-slate-900 hover:bg-slate-800 border border-slate-700 text-slate-200 font-semibold text-xs transition-colors"
        >
          Importar CSV
        </button>
        <button
          type="button"
          @click="openCreate"
          class="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs transition-colors flex items-center gap-1.5 shadow-md shadow-emerald-500/10"
        >
          <Plus class="w-4 h-4" /> Novo Contato
        </button>
      </div>
    </header>

    <div v-if="errorMsg" class="p-3 rounded-xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">
      {{ errorMsg }}
    </div>

    <div class="flex-1 bg-slate-900/80 border border-slate-800 rounded-2xl overflow-hidden flex flex-col">
      <div class="p-4 border-b border-slate-800 flex items-center justify-between gap-4">
        <div class="relative flex-1 max-w-md">
          <Search class="w-4 h-4 absolute left-3 top-2.5 text-slate-500" />
          <input
            v-model="search"
            @keyup.enter="loadContacts"
            type="text"
            placeholder="Pesquisar por nome, telefone, email ou CPF/CNPJ..."
            class="w-full pl-9 pr-3 py-1.5 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-emerald-500"
          />
        </div>
        <button type="button" @click="loadContacts" class="px-3 py-1.5 rounded-xl bg-slate-800 text-xs text-slate-200 hover:bg-slate-700">
          Buscar
        </button>
      </div>

      <div class="flex-1 overflow-y-auto">
        <table class="w-full text-left text-xs">
          <thead>
            <tr class="border-b border-slate-800 text-slate-400 bg-slate-900">
              <th class="py-3.5 px-4 font-semibold">Contato</th>
              <th class="py-3.5 px-4 font-semibold">WhatsApp / Telefone</th>
              <th class="py-3.5 px-4 font-semibold">Documento</th>
              <th class="py-3.5 px-4 font-semibold">Status LGPD</th>
              <th class="py-3.5 px-4 font-semibold text-right">Ações</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-800/60">
            <tr v-if="isLoading">
              <td colspan="5" class="py-8 text-center text-slate-400">Carregando contatos...</td>
            </tr>
            <tr v-else-if="contacts.length === 0">
              <td colspan="5" class="py-8 text-center text-slate-500">Nenhum contato cadastrado ainda.</td>
            </tr>
            <tr v-for="c in contacts" :key="c.id" class="hover:bg-slate-800/40 transition-colors">
              <td class="py-3.5 px-4 flex items-center gap-3">
                <div class="w-8 h-8 rounded-full bg-slate-800 border border-slate-700 flex items-center justify-center font-bold text-slate-300">
                  {{ c.name.slice(0, 2).toUpperCase() }}
                </div>
                <div>
                  <strong class="text-slate-200 block">{{ c.name }}</strong>
                  <span class="text-[11px] text-slate-500">{{ c.email || 'Sem e-mail' }}</span>
                </div>
              </td>
              <td class="py-3.5 px-4 font-mono text-slate-300">{{ c.number }}</td>
              <td class="py-3.5 px-4 font-mono text-slate-400">{{ c.document || '—' }}</td>
              <td class="py-3.5 px-4">
                <span
                  class="px-2 py-0.5 rounded-full text-[10px] font-semibold border"
                  :class="c.optOut ? 'bg-red-500/15 text-red-400 border-red-500/30' : 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30'"
                >
                  {{ c.optOut ? 'Opt-Out' : 'Ativo' }}
                </span>
              </td>
              <td class="py-3.5 px-4 text-right space-x-2">
                <button
                  type="button"
                  @click="openEdit(c)"
                  class="px-2.5 py-1 rounded-lg bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-semibold hover:bg-emerald-500 hover:text-slate-950 transition-colors inline-flex items-center gap-1"
                >
                  <Edit class="w-3 h-3" /> Editar / 360
                </button>
                <button
                  type="button"
                  @click="removeContact(c.id)"
                  class="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-400 hover:text-rose-400 hover:bg-rose-950/30 transition-colors inline-flex items-center gap-1"
                >
                  <Trash2 class="w-3 h-3" /> Excluir
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal Importar CSV -->
    <div v-if="showImportModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="importCsv" class="w-full max-w-lg rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">Importar Contatos (CSV / Lista)</h2>
        <p class="text-xs text-slate-400">Cole uma linha por contato no formato: <code class="text-emerald-400">Nome,5511999999999,email@dominio.com</code></p>
        <textarea v-model="csvText" required rows="6" placeholder="João Silva,5511999998888,joao@email.com" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-xs font-mono text-white" />
        <p v-if="importResult" class="text-xs text-emerald-400">{{ importResult }}</p>
        <div class="flex justify-end gap-2">
          <button type="button" @click="showImportModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Fechar</button>
          <button type="submit" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">Importar Lote</button>
        </div>
      </form>
    </div>

    <!-- Modal Novo / Editar Contato + Enriquecimento CEP/CNPJ -->
    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="saveContact" class="w-full max-w-lg rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">{{ editingId ? 'Ficha Customer 360 & Edição' : 'Novo Contato' }}</h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs">
          <div class="sm:col-span-2">
            <label class="block text-slate-400 mb-1">Nome Completo / Razão Social *</label>
            <input v-model="form.name" required class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">WhatsApp *</label>
            <input v-model="form.number" required placeholder="5511999999999" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white font-mono" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">E-mail</label>
            <input v-model="form.email" type="email" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">CPF / CNPJ (Busca BrasilAPI)</label>
            <div class="flex gap-1.5">
              <input v-model="form.document" class="flex-1 px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white font-mono" />
              <button type="button" @click="lookupCnpj" class="px-2.5 rounded-xl bg-slate-800 text-cyan-300 hover:bg-slate-700">CNPJ</button>
            </div>
          </div>
          <div>
            <label class="block text-slate-400 mb-1">CEP (Busca ViaCEP)</label>
            <div class="flex gap-1.5">
              <input v-model="cepQuery" placeholder="01001000" class="flex-1 px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white font-mono" />
              <button type="button" @click="lookupCep" class="px-2.5 rounded-xl bg-slate-800 text-cyan-300 hover:bg-slate-700">CEP</button>
            </div>
          </div>
        </div>
        <p v-if="lookupInfo" class="text-[11px] text-emerald-400 bg-emerald-950/30 border border-emerald-500/30 rounded-xl p-2.5">{{ lookupInfo }}</p>
        <div class="flex justify-end gap-2 pt-2">
          <button type="button" @click="showModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" :disabled="isSaving" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">
            {{ isSaving ? 'Salvando...' : 'Salvar Contato' }}
          </button>
        </div>
      </form>
    </div>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { Edit, Plus, Search, Trash2 } from '@lucide/vue';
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
const cepQuery = ref('');
const lookupInfo = ref('');
const showImportModal = ref(false);
const csvText = ref('');
const importResult = ref('');

async function importCsv() {
  const rows = csvText.value.split(/\r?\n/).map((line) => line.trim()).filter(Boolean).map((line) => {
    const [name, number, email] = line.split(/[;,]/).map((s) => s.trim());
    return { name: name || '', number: number || '', email: email || null };
  });
  const res = await apiFetch<{ imported: number; skipped: number }>('/api/contacts/import', { method: 'POST', body: { contacts: rows } });
  importResult.value = `Importados: ${res.imported} · Ignorados/Duplicados: ${res.skipped}`;
  await loadContacts();
}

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
  cepQuery.value = '';
  lookupInfo.value = '';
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
  cepQuery.value = '';
  lookupInfo.value = '';
  showModal.value = true;
}

async function lookupCnpj() {
  const clean = form.value.document.replace(/\D/g, '');
  if (clean.length !== 14) return;
  try {
    const res = await apiFetch<any>(`/api/utils/cnpj/${clean}`);
    const d = res.data || res;
    if (d.razao_social && !form.value.name) form.value.name = d.razao_social;
    lookupInfo.value = `${d.razao_social || ''} · ${d.municipio || ''}/${d.uf || ''}`;
  } catch {
    lookupInfo.value = 'CNPJ não encontrado';
  }
}

async function lookupCep() {
  const clean = cepQuery.value.replace(/\D/g, '');
  if (clean.length !== 8) return;
  try {
    const res = await apiFetch<any>(`/api/utils/cep/${clean}`);
    const d = res.data || res;
    lookupInfo.value = `${d.logradouro || ''}, ${d.bairro || ''} - ${d.localidade || ''}/${d.uf || ''}`;
  } catch {
    lookupInfo.value = 'CEP não encontrado';
  }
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
