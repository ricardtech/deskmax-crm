<template>
  <main class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-8 space-y-6">
    <header class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-800">
      <div>
        <h1 class="text-2xl font-bold text-slate-100 flex items-center gap-3">
          Brain.IA - Central de Inteligência Autônoma
          <span class="text-xs px-2.5 py-1 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-semibold">
            Gemini 2.5 Flash + RAG
          </span>
        </h1>
        <p class="text-xs text-slate-400 mt-1">Base de conhecimento RAG multi-tenant e simulador de respostas conectada ao backend Go</p>
      </div>

      <button
        type="button"
        @click="openCreate"
        class="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs transition-colors flex items-center gap-1.5 shadow-md shadow-emerald-500/10"
      >
        <Plus class="w-4 h-4" /> Novo Documento RAG
      </button>
    </header>

    <div v-if="errorMsg" class="p-3 rounded-xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">
      {{ errorMsg }}
    </div>

    <section class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
      <div>
        <h3 class="text-base font-bold text-slate-100 flex items-center gap-2">
          <Bot class="w-4 h-4 text-emerald-400" />
          Testar Conexão &amp; Simulador Brain.IA
        </h3>
        <p class="text-xs text-slate-400 mt-0.5">As chaves de API ficam protegidas exclusivamente no servidor (`GEMINI_API_KEY`)</p>
      </div>

      <form @submit.prevent="askAi" class="flex flex-col sm:flex-row gap-3">
        <input
          v-model="question"
          required
          placeholder="Digite uma pergunta de cliente para testar o Brain.IA + RAG..."
          class="flex-1 px-4 py-2.5 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white"
        />
        <button
          type="submit"
          :disabled="isAsking"
          class="px-4 py-2.5 rounded-xl bg-emerald-500/15 hover:bg-emerald-500 text-emerald-400 hover:text-slate-950 border border-emerald-500/30 text-xs font-bold transition-all flex items-center justify-center gap-1.5"
        >
          <RefreshCw v-if="isAsking" class="w-3.5 h-3.5 animate-spin" />
          <Sparkles v-else class="w-3.5 h-3.5" />
          <span>{{ isAsking ? 'Consultando...' : 'Testar Brain.IA' }}</span>
        </button>
      </form>

      <div v-if="aiResponse" class="p-4 rounded-xl bg-emerald-950/30 border border-emerald-500/40 text-xs text-emerald-200 space-y-1.5">
        <div class="flex items-center justify-between text-[11px] text-emerald-400 font-mono">
          <span>Engine: {{ aiResponse.engine || 'rag' }}</span>
          <span v-if="aiResponse.source">Fonte RAG: {{ aiResponse.source }}</span>
        </div>
        <p class="text-sm text-slate-100 whitespace-pre-wrap">{{ aiResponse.reply }}</p>
      </div>
    </section>

    <section class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <div v-if="isLoading" class="col-span-full text-center text-slate-400 py-8 text-xs">Carregando base RAG...</div>
      <div v-else-if="docs.length === 0" class="col-span-full text-center text-slate-500 py-8 text-xs">
        Nenhum documento cadastrado na base de conhecimento deste tenant.
      </div>
      <article v-for="doc in docs" :key="doc.id" class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-3 flex flex-col justify-between">
        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <h4 class="font-bold text-sm text-white">{{ doc.title }}</h4>
            <span class="px-2.5 py-0.5 rounded-full bg-slate-800 text-[11px] text-emerald-400 border border-slate-700">{{ doc.category }}</span>
          </div>
          <p class="text-xs text-slate-300 whitespace-pre-wrap">{{ doc.content }}</p>
        </div>
        <div class="flex items-center justify-between pt-2 border-t border-slate-800/80 text-xs">
          <span class="text-[11px] text-slate-500 font-mono">Hits RAG: {{ doc.hitCount }}</span>
          <div class="flex items-center gap-2">
            <button type="button" @click="openEdit(doc)" class="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-300 hover:text-emerald-400 inline-flex items-center gap-1">
              <Edit class="w-3 h-3" /> Editar
            </button>
            <button type="button" @click="deleteDoc(doc.id)" class="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-400 hover:text-rose-400 inline-flex items-center gap-1">
              <Trash2 class="w-3 h-3" /> Excluir
            </button>
          </div>
        </div>
      </article>
    </section>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="saveDoc" class="w-full max-w-lg rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">{{ editingId ? 'Editar Documento RAG' : 'Novo Documento de Conhecimento (RAG)' }}</h2>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">Título *</label>
            <input v-model="form.title" required class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">Categoria</label>
            <input v-model="form.category" placeholder="geral, comercial, suporte" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">Conteúdo *</label>
            <textarea v-model="form.content" required rows="5" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
        </div>
        <div class="flex justify-end gap-2">
          <button type="button" @click="showModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" :disabled="isSaving" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">
            {{ isSaving ? 'Salvando...' : 'Salvar Documento' }}
          </button>
        </div>
      </form>
    </div>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { Bot, Edit, Plus, RefreshCw, Sparkles, Trash2 } from '@lucide/vue';
import { apiFetch } from '../api/client';
import type { KnowledgeDoc } from '../types/crm';

const docs = ref<KnowledgeDoc[]>([]);
const isLoading = ref(false);
const isSaving = ref(false);
const isAsking = ref(false);
const errorMsg = ref('');
const showModal = ref(false);
const editingId = ref<string | null>(null);
const form = ref({ title: '', category: 'geral', content: '' });
const question = ref('');
const aiResponse = ref<{ reply: string; source?: string; engine?: string } | null>(null);

async function loadDocs() {
  isLoading.value = true;
  errorMsg.value = '';
  try {
    const res = await apiFetch<{ documents: KnowledgeDoc[] }>('/api/knowledge');
    docs.value = res.documents || [];
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao carregar base de conhecimento';
  } finally {
    isLoading.value = false;
  }
}

function openCreate() {
  editingId.value = null;
  form.value = { title: '', category: 'geral', content: '' };
  showModal.value = true;
}

function openEdit(doc: KnowledgeDoc) {
  editingId.value = doc.id;
  form.value = { title: doc.title, category: doc.category, content: doc.content };
  showModal.value = true;
}

async function saveDoc() {
  isSaving.value = true;
  errorMsg.value = '';
  try {
    if (editingId.value) {
      await apiFetch(`/api/knowledge/${editingId.value}`, { method: 'PUT', body: form.value });
    } else {
      await apiFetch('/api/knowledge', { method: 'POST', body: form.value });
    }
    showModal.value = false;
    await loadDocs();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao salvar documento';
  } finally {
    isSaving.value = false;
  }
}

async function deleteDoc(id: string) {
  try {
    await apiFetch(`/api/knowledge/${id}`, { method: 'DELETE' });
    await loadDocs();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao excluir documento';
  }
}

async function askAi() {
  isAsking.value = true;
  errorMsg.value = '';
  try {
    const res = await apiFetch<{ response: { reply: string; source?: string; engine?: string } }>('/api/ai/ask', {
      method: 'POST',
      body: { message: question.value },
    });
    aiResponse.value = res.response;
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao consultar IA';
  } finally {
    isAsking.value = false;
  }
}

onMounted(loadDocs);
</script>
