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
        <p class="text-xs text-slate-400 mt-1">Base RAG, Multi-Agentes especializados (Vendas/Suporte) e Follow-ups automáticos</p>
      </div>

      <div class="flex p-1 bg-slate-900 border border-slate-800 rounded-xl text-xs font-semibold gap-1">
        <button type="button" @click="subTab = 'rag'" :class="['px-3 py-1.5 rounded-lg', subTab === 'rag' ? 'bg-emerald-500 text-slate-950' : 'text-slate-400 hover:text-white']">Simulador &amp; RAG</button>
        <button type="button" @click="subTab = 'agents'" :class="['px-3 py-1.5 rounded-lg', subTab === 'agents' ? 'bg-emerald-500 text-slate-950' : 'text-slate-400 hover:text-white']">Multi-Agentes</button>
        <button type="button" @click="subTab = 'followups'" :class="['px-3 py-1.5 rounded-lg', subTab === 'followups' ? 'bg-emerald-500 text-slate-950' : 'text-slate-400 hover:text-white']">Follow-ups Auto</button>
      </div>
    </header>

    <div v-if="errorMsg" class="p-3 rounded-xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">{{ errorMsg }}</div>

    <!-- ABA 1: RAG + Simulador -->
    <template v-if="subTab === 'rag'">
      <section class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-base font-bold text-slate-100 flex items-center gap-2">
              <Bot class="w-4 h-4 text-emerald-400" /> Testar Conexão &amp; Simulador Brain.IA
            </h3>
            <p class="text-xs text-slate-400 mt-0.5">Chave protegida no servidor (GEMINI_API_KEY)</p>
          </div>
          <button type="button" @click="openCreate" class="px-3.5 py-2 rounded-xl bg-emerald-500 text-slate-950 font-bold text-xs flex items-center gap-1.5">
            <Plus class="w-4 h-4" /> Novo Documento RAG
          </button>
        </div>

        <form @submit.prevent="askAi" class="flex flex-col sm:flex-row gap-3">
          <input v-model="question" required placeholder="Digite uma pergunta de cliente para testar o Brain.IA + RAG..." class="flex-1 px-4 py-2.5 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          <button type="submit" :disabled="isAsking" class="px-4 py-2.5 rounded-xl bg-emerald-500/15 hover:bg-emerald-500 text-emerald-400 hover:text-slate-950 border border-emerald-500/30 text-xs font-bold flex items-center justify-center gap-1.5">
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
        <div v-if="docs.length === 0" class="col-span-full text-center text-slate-500 py-8 text-xs">Nenhum documento cadastrado ainda.</div>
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
              <button type="button" @click="openEdit(doc)" class="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-300 hover:text-emerald-400 inline-flex items-center gap-1"><Edit class="w-3 h-3" /> Editar</button>
              <button type="button" @click="deleteDoc(doc.id)" class="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-400 hover:text-rose-400 inline-flex items-center gap-1"><Trash2 class="w-3 h-3" /> Excluir</button>
            </div>
          </div>
        </article>
      </section>
    </template>

    <!-- ABA 2: Multi-Agentes -->
    <template v-else-if="subTab === 'agents'">
      <div class="flex justify-between items-center">
        <h2 class="text-base font-bold text-white">Agentes Especializados</h2>
        <button type="button" @click="showAgentModal = true" class="px-3.5 py-2 rounded-xl bg-emerald-500 text-slate-950 font-bold text-xs flex items-center gap-1.5">
          <Plus class="w-4 h-4" /> Novo Agente IA
        </button>
      </div>
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div v-if="agents.length === 0" class="col-span-full text-center text-slate-500 py-8 text-xs">Nenhum agente especializado cadastrado.</div>
        <article v-for="ag in agents" :key="ag.id" class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-2">
          <div class="flex items-center justify-between">
            <h3 class="font-bold text-white text-sm">{{ ag.name }}</h3>
            <span class="px-2 py-0.5 rounded-full bg-cyan-500/15 text-cyan-300 text-[10px] font-mono">{{ ag.roleKey }} · {{ ag.model }}</span>
          </div>
          <p class="text-xs text-slate-300 whitespace-pre-wrap">{{ ag.systemPrompt }}</p>
          <div class="flex justify-end pt-2 border-t border-slate-800">
            <button type="button" @click="deleteAgent(ag.id)" class="text-xs text-rose-400 hover:underline">Excluir</button>
          </div>
        </article>
      </div>
    </template>

    <!-- ABA 3: Follow-ups Automáticos -->
    <template v-else>
      <div class="flex justify-between items-center">
        <h2 class="text-base font-bold text-white">Regras de Follow-up por Silêncio</h2>
        <button type="button" @click="showFollowupModal = true" class="px-3.5 py-2 rounded-xl bg-emerald-500 text-slate-950 font-bold text-xs flex items-center gap-1.5">
          <Plus class="w-4 h-4" /> Novo Follow-up
        </button>
      </div>
      <div class="space-y-3">
        <div v-if="followups.length === 0" class="text-center text-slate-500 py-8 text-xs">Nenhuma regra de follow-up cadastrada.</div>
        <div v-for="fu in followups" :key="fu.id" class="p-4 rounded-2xl bg-slate-900/80 border border-slate-800 flex items-center justify-between gap-4">
          <div>
            <p class="text-sm font-bold text-white">{{ fu.name }} <span class="text-xs font-mono text-emerald-400 ml-2">após {{ fu.delayMinutes }} min</span></p>
            <p class="text-xs text-slate-300 mt-1">{{ fu.messageTemplate }}</p>
          </div>
          <button type="button" @click="deleteFollowup(fu.id)" class="text-xs text-rose-400 hover:underline shrink-0">Excluir</button>
        </div>
      </div>
    </template>

    <!-- Modais -->
    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4">
      <form @submit.prevent="saveDoc" class="w-full max-w-lg rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">{{ editingId ? 'Editar Documento RAG' : 'Novo Documento RAG' }}</h2>
        <input v-model="form.title" required placeholder="Título" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <input v-model="form.category" placeholder="Categoria" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <textarea v-model="form.content" required rows="5" placeholder="Conteúdo" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <div class="flex justify-end gap-2">
          <button type="button" @click="showModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">Salvar</button>
        </div>
      </form>
    </div>

    <div v-if="showAgentModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4">
      <form @submit.prevent="createAgent" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">Novo Agente IA</h2>
        <input v-model="agentForm.name" required placeholder="Ex: Vendedor IPTV" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <select v-model="agentForm.roleKey" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white">
          <option value="sales">Vendas &amp; Teste</option>
          <option value="support">Suporte Técnico</option>
          <option value="billing">Financeiro &amp; Renovação</option>
        </select>
        <textarea v-model="agentForm.systemPrompt" required rows="4" placeholder="Instruções do agente..." class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <div class="flex justify-end gap-2">
          <button type="button" @click="showAgentModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">Criar Agente</button>
        </div>
      </form>
    </div>

    <div v-if="showFollowupModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4">
      <form @submit.prevent="createFollowup" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">Novo Follow-up Automático</h2>
        <input v-model="followupForm.name" required placeholder="Ex: Retorno Pós-Teste 2h" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <input v-model.number="followupForm.delayMinutes" type="number" min="5" required placeholder="Minutos de silêncio" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <textarea v-model="followupForm.messageTemplate" required rows="3" placeholder="Mensagem automática..." class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <div class="flex justify-end gap-2">
          <button type="button" @click="showFollowupModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">Criar Follow-up</button>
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

const subTab = ref<'rag' | 'agents' | 'followups'>('rag');
const docs = ref<KnowledgeDoc[]>([]);
const agents = ref<any[]>([]);
const followups = ref<any[]>([]);
const isAsking = ref(false);
const errorMsg = ref('');
const showModal = ref(false);
const editingId = ref<string | null>(null);
const form = ref({ title: '', category: 'geral', content: '' });
const question = ref('');
const aiResponse = ref<{ reply: string; source?: string; engine?: string } | null>(null);

const showAgentModal = ref(false);
const agentForm = ref({ name: '', roleKey: 'sales', model: 'gemini-2.5-flash', temperature: 0.4, systemPrompt: '' });

const showFollowupModal = ref(false);
const followupForm = ref({ name: '', delayMinutes: 120, messageTemplate: '' });

async function loadAll() {
  try {
    const [dRes, aRes, fRes] = await Promise.all([
      apiFetch<{ documents: KnowledgeDoc[] }>('/api/knowledge'),
      apiFetch<{ agents: any[] }>('/api/ai/agents'),
      apiFetch<{ followups: any[] }>('/api/ai/followups'),
    ]);
    docs.value = dRes.documents || [];
    agents.value = aRes.agents || [];
    followups.value = fRes.followups || [];
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao carregar dados de IA';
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
  if (editingId.value) {
    await apiFetch(`/api/knowledge/${editingId.value}`, { method: 'PUT', body: form.value });
  } else {
    await apiFetch('/api/knowledge', { method: 'POST', body: form.value });
  }
  showModal.value = false;
  await loadAll();
}

async function deleteDoc(id: string) {
  await apiFetch(`/api/knowledge/${id}`, { method: 'DELETE' });
  await loadAll();
}

async function askAi() {
  isAsking.value = true;
  try {
    const res = await apiFetch<{ response: { reply: string; source?: string; engine?: string } }>('/api/ai/ask', {
      method: 'POST',
      body: { message: question.value },
    });
    aiResponse.value = res.response;
  } finally {
    isAsking.value = false;
  }
}

async function createAgent() {
  await apiFetch('/api/ai/agents', { method: 'POST', body: agentForm.value });
  agentForm.value = { name: '', roleKey: 'sales', model: 'gemini-2.5-flash', temperature: 0.4, systemPrompt: '' };
  showAgentModal.value = false;
  await loadAll();
}

async function deleteAgent(id: string) {
  await apiFetch(`/api/ai/agents/${id}`, { method: 'DELETE' });
  await loadAll();
}

async function createFollowup() {
  await apiFetch('/api/ai/followups', { method: 'POST', body: followupForm.value });
  followupForm.value = { name: '', delayMinutes: 120, messageTemplate: '' };
  showFollowupModal.value = false;
  await loadAll();
}

async function deleteFollowup(id: string) {
  await apiFetch(`/api/ai/followups/${id}`, { method: 'DELETE' });
  await loadAll();
}

onMounted(loadAll);
</script>
