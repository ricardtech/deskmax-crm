<template>
  <main class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-6 md:p-8 space-y-6">
    <header class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">IA Gemini &amp; Base de Conhecimento (RAG)</h1>
        <p class="text-sm text-slate-400">Documentos indexados por tenant e simulador de respostas Gemini 2.5 Flash + RAG</p>
      </div>
      <button
        type="button"
        @click="showModal = true"
        class="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 text-xs font-bold transition"
      >
        <Plus class="w-4 h-4" />
        Novo Documento RAG
      </button>
    </header>

    <div v-if="errorMsg" class="p-3 rounded-xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">
      {{ errorMsg }}
    </div>

    <section class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
      <h2 class="text-base font-semibold text-white flex items-center gap-2">
        <Sparkles class="w-4 h-4 text-cyan-400" />
        Testar Resposta da IA (Gemini + RAG)
      </h2>
      <form @submit.prevent="askAi" class="flex flex-col sm:flex-row gap-3">
        <input
          v-model="question"
          required
          placeholder="Digite uma dúvida de cliente para testar o RAG..."
          class="flex-1 px-4 py-2.5 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white"
        />
        <button
          type="submit"
          :disabled="isAsking"
          class="px-5 py-2.5 rounded-xl bg-cyan-500 hover:bg-cyan-400 text-slate-950 text-xs font-bold disabled:opacity-50"
        >
          {{ isAsking ? 'Consultando...' : 'Perguntar à IA' }}
        </button>
      </form>
      <div v-if="aiResponse" class="p-4 rounded-xl bg-emerald-950/20 border border-emerald-500/30 space-y-2">
        <div class="flex items-center justify-between text-[11px] text-emerald-300">
          <span>Engine: {{ aiResponse.engine || 'rag' }}</span>
          <span v-if="aiResponse.source">Fonte RAG: {{ aiResponse.source }}</span>
        </div>
        <p class="text-sm text-slate-100 whitespace-pre-wrap">{{ aiResponse.reply }}</p>
      </div>
    </section>

    <section class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <div v-if="isLoading" class="col-span-full text-center text-slate-400 py-8">Carregando documentos...</div>
      <div v-else-if="docs.length === 0" class="col-span-full text-center text-slate-500 py-8">
        Nenhum documento cadastrado na base de conhecimento deste tenant.
      </div>
      <article v-for="doc in docs" :key="doc.id" class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-2">
        <div class="flex items-center justify-between">
          <h3 class="font-bold text-white">{{ doc.title }}</h3>
          <span class="px-2 py-0.5 rounded-full bg-slate-800 text-[11px] text-cyan-300">{{ doc.category }}</span>
        </div>
        <p class="text-xs text-slate-300 whitespace-pre-wrap line-clamp-4">{{ doc.content }}</p>
        <p class="text-[11px] text-slate-500">Acessos RAG: {{ doc.hitCount }}</p>
      </article>
    </section>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="createDoc" class="w-full max-w-lg rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">Novo Documento de Conhecimento</h2>
        <div class="space-y-3">
          <div>
            <label class="block text-xs text-slate-400 mb-1">Título *</label>
            <input v-model="form.title" required class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1">Categoria</label>
            <input v-model="form.category" placeholder="geral, financeiro, suporte" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1">Conteúdo *</label>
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
import { Plus, Sparkles } from '@lucide/vue';
import { apiFetch } from '../api/client';
import type { KnowledgeDoc } from '../types/crm';

const docs = ref<KnowledgeDoc[]>([]);
const isLoading = ref(false);
const isSaving = ref(false);
const isAsking = ref(false);
const errorMsg = ref('');
const showModal = ref(false);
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

async function createDoc() {
  isSaving.value = true;
  errorMsg.value = '';
  try {
    await apiFetch('/api/knowledge', { method: 'POST', body: form.value });
    form.value = { title: '', category: 'geral', content: '' };
    showModal.value = false;
    await loadDocs();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao cadastrar documento';
  } finally {
    isSaving.value = false;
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
