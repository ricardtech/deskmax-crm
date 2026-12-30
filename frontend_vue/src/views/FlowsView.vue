<template>
  <main class="flex flex-col flex-1 h-full overflow-hidden bg-slate-950">
    <header class="flex flex-wrap items-center justify-between gap-3 px-8 py-3.5 bg-slate-900 border-b border-slate-800 shrink-0">
      <div class="flex items-center gap-3">
        <div class="flex items-center gap-2">
          <Workflow class="w-5 h-5 text-emerald-400" />
          <h1 class="text-base font-semibold text-slate-100">Flowbuilder Visual</h1>
        </div>
        <select
          v-if="flows.length > 0"
          :value="currentFlow?.id"
          @change="onSelectFlow(($event.target as HTMLSelectElement).value)"
          class="text-xs text-slate-200 px-3 py-1.5 rounded-xl bg-slate-800 border border-slate-700"
        >
          <option v-for="f in flows" :key="f.id" :value="f.id">{{ f.name }} ({{ f.active ? 'Ativo' : 'Pausado' }})</option>
        </select>
        <button type="button" @click="showNewFlowModal = true" class="px-3 py-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-xs font-semibold text-emerald-400 flex items-center gap-1">
          <Plus class="w-3.5 h-3.5" /> Novo Fluxo
        </button>
      </div>

      <div class="flex items-center gap-2">
        <button
          v-if="currentFlow"
          type="button"
          @click="toggleActiveFlow"
          class="px-3 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 text-xs font-semibold text-slate-200"
        >
          {{ currentFlow.active ? 'Pausar Fluxo' : 'Ativar Fluxo' }}
        </button>
        <button
          v-if="currentFlow"
          type="button"
          @click="deleteCurrentFlow"
          class="px-3 py-2 rounded-xl bg-rose-950/50 hover:bg-rose-900/60 text-xs font-semibold text-rose-300 border border-rose-500/30"
        >
          Excluir
        </button>
        <button
          type="button"
          @click="saveFlow"
          :disabled="isSaving || !currentFlow"
          class="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 disabled:opacity-50 text-slate-950 font-bold text-xs transition-colors flex items-center gap-1.5 shadow-md shadow-emerald-500/10"
        >
          <Save class="w-4 h-4" />
          <span>{{ isSaving ? 'Salvando...' : saveSuccess ? 'Salvo!' : 'Salvar Fluxo' }}</span>
        </button>
      </div>
    </header>

    <div class="flex flex-1 h-full overflow-hidden">
      <aside class="w-64 bg-slate-900/80 border-r border-slate-800 p-4 flex flex-col gap-2.5 shrink-0 overflow-y-auto">
        <div class="pb-2 border-b border-slate-800">
          <h3 class="text-xs font-bold text-slate-200 uppercase tracking-wider">Adicionar Blocos</h3>
          <p class="text-[11px] text-slate-400 mt-0.5">Clique em um bloco para adicioná-lo ao canvas</p>
        </div>

        <button
          v-for="b in palette"
          :key="b.type"
          type="button"
          @click="addNode(b.type)"
          :disabled="!currentFlow"
          class="p-3 rounded-xl bg-slate-950/60 hover:bg-slate-800 disabled:opacity-40 border border-slate-800 hover:border-emerald-500/40 text-left transition-all flex items-start gap-3"
        >
          <div class="p-2 rounded-lg border" :style="{ backgroundColor: `${b.color}20`, borderColor: `${b.color}40`, color: b.color }">
            <component :is="b.icon" class="w-4 h-4" />
          </div>
          <div>
            <h4 class="text-xs font-semibold text-slate-200">{{ b.title }}</h4>
            <p class="text-[10px] text-slate-400">{{ b.desc }}</p>
          </div>
        </button>
      </aside>

      <div
        class="flex-1 h-full overflow-auto relative bg-[radial-gradient(#1e293b_1px,transparent_1px)] [background-size:24px_24px] p-8 select-none"
        @mousemove="onMouseMove"
        @mouseup="draggingNode = null"
        @mouseleave="draggingNode = null"
      >
        <div v-if="isLoading" class="text-xs text-slate-400">Carregando fluxos do PostgreSQL...</div>
        <div v-else-if="!currentFlow" class="text-xs text-slate-500">Nenhum fluxo cadastrado ainda. Clique em "+ Novo Fluxo".</div>
        <div v-else class="relative min-w-[1200px] min-h-[800px]">
          <svg class="absolute inset-0 w-full h-full pointer-events-none z-0">
            <path
              v-for="edge in dynamicEdges"
              :key="edge.id"
              :d="edge.d"
              fill="none"
              stroke="#10b981"
              stroke-width="2.5"
              stroke-dasharray="6 4"
              class="opacity-75"
            />
          </svg>

          <div
            v-for="node in currentFlow.nodes"
            :key="node.id"
            @click="selectedNode = node"
            :style="{ left: `${node.position.x}px`, top: `${node.position.y}px` }"
            :class="[
              'absolute w-72 rounded-2xl bg-slate-900 border shadow-2xl p-4 transition-shadow z-10',
              selectedNode?.id === node.id ? 'border-emerald-500 ring-2 ring-emerald-500/40' : 'border-slate-800 hover:border-slate-700'
            ]"
          >
            <div
              class="flex items-center justify-between pb-2 mb-2 border-b border-slate-800 cursor-move"
              @mousedown.stop="startDrag(node, $event)"
            >
              <div class="flex items-center gap-2">
                <span class="w-2.5 h-2.5 rounded-full bg-emerald-400"></span>
                <span class="text-xs font-bold text-slate-200">{{ node.data.label }}</span>
              </div>
              <button v-if="node.type !== 'start'" type="button" @click.stop="removeNode(node.id)" class="text-slate-500 hover:text-rose-400">
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
            <p class="text-xs text-slate-300 font-mono bg-slate-950 p-2.5 rounded-lg border border-slate-800">
              {{ node.data.text || node.type }}
            </p>
          </div>
        </div>
      </div>

      <aside v-if="selectedNode" class="w-80 bg-slate-900 border-l border-slate-800 p-5 shrink-0 space-y-4">
        <div class="flex items-center justify-between pb-3 border-b border-slate-800">
          <h3 class="text-xs font-bold text-slate-200 uppercase tracking-wider">Editar Bloco</h3>
          <button type="button" @click="selectedNode = null" class="text-slate-500 hover:text-slate-300">
            <X class="w-4 h-4" />
          </button>
        </div>

        <div>
          <label class="text-[11px] font-semibold text-slate-400 block mb-1">Título do Bloco</label>
          <input v-model="selectedNode.data.label" type="text" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-200" />
        </div>

        <div>
          <label class="text-[11px] font-semibold text-slate-400 block mb-1">Conteúdo / Mensagem</label>
          <textarea v-model="selectedNode.data.text" rows="4" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-200"></textarea>
        </div>

        <button type="button" @click="selectedNode = null" class="w-full py-2 rounded-xl bg-emerald-500 text-slate-950 font-bold text-xs hover:bg-emerald-400">
          Aplicar Alterações
        </button>
      </aside>
    </div>

    <div v-if="showNewFlowModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="createFlow" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">Novo Fluxo de Automação</h2>
        <input v-model="newFlowName" required placeholder="Nome do fluxo" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <textarea v-model="newFlowDesc" placeholder="Descrição (opcional)" rows="2" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <div class="flex justify-end gap-2">
          <button type="button" @click="showNewFlowModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">Criar Fluxo</button>
        </div>
      </form>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { GitBranch, MessageSquare, Plus, Radio, Save, Trash2, Workflow, X, Zap } from '@lucide/vue';
import { apiFetch } from '../api/client';
import { useFlowbuilder, type FlowNode } from '../composables/useFlowbuilder';

const { flows, currentFlow, selectedNode, isLoading, isSaving, saveSuccess, fetchFlows, selectFlow, addNode, removeNode, saveFlow } = useFlowbuilder();

const palette: Array<{ type: FlowNode['type']; title: string; desc: string; color: string; icon: any }> = [
  { type: 'message', title: 'Mensagem de Texto', desc: 'Envia texto ou variáveis', color: '#10b981', icon: MessageSquare },
  { type: 'menu', title: 'Menu Interativo', desc: 'Opções numéricas 1, 2, 3', color: '#3b82f6', icon: GitBranch },
  { type: 'condition', title: 'Condição SE/ENTÃO', desc: 'Horário, tag ou opt-out', color: '#f59e0b', icon: Zap },
  { type: 'transfer', title: 'Transferir Fila', desc: 'Encaminha para atendente', color: '#a855f7', icon: Radio },
];

const showNewFlowModal = ref(false);
const newFlowName = ref('');
const newFlowDesc = ref('');
const draggingNode = ref<FlowNode | null>(null);
const dragOffset = ref({ x: 0, y: 0 });

function onSelectFlow(id: string) {
  const f = flows.value.find((item) => item.id === id);
  if (f) selectFlow(f);
}

async function createFlow() {
  const res = await apiFetch<{ flow: any }>('/api/flows', {
    method: 'POST',
    body: { name: newFlowName.value, description: newFlowDesc.value || null },
  });
  newFlowName.value = '';
  newFlowDesc.value = '';
  showNewFlowModal.value = false;
  await fetchFlows();
  if (res.flow) selectFlow(res.flow);
}

async function toggleActiveFlow() {
  if (!currentFlow.value) return;
  currentFlow.value.active = !currentFlow.value.active;
  await saveFlow();
}

async function deleteCurrentFlow() {
  if (!currentFlow.value) return;
  await apiFetch(`/api/flows/${currentFlow.value.id}`, { method: 'DELETE' });
  currentFlow.value = null;
  await fetchFlows();
}

function startDrag(node: FlowNode, e: MouseEvent) {
  draggingNode.value = node;
  dragOffset.value = { x: e.clientX - node.position.x, y: e.clientY - node.position.y };
}

function onMouseMove(e: MouseEvent) {
  if (!draggingNode.value) return;
  draggingNode.value.position.x = Math.max(0, e.clientX - dragOffset.value.x);
  draggingNode.value.position.y = Math.max(0, e.clientY - dragOffset.value.y);
}

const dynamicEdges = computed(() => {
  if (!currentFlow.value) return [];
  const nodes = currentFlow.value.nodes;
  const out: Array<{ id: string; d: string }> = [];
  for (let i = 0; i < nodes.length - 1; i++) {
    const a = nodes[i];
    const b = nodes[i + 1];
    const x1 = a.position.x + 288;
    const y1 = a.position.y + 44;
    const x2 = b.position.x;
    const y2 = b.position.y + 44;
    const cx = (x1 + x2) / 2;
    out.push({ id: `${a.id}-${b.id}`, d: `M ${x1} ${y1} C ${cx} ${y1}, ${cx} ${y2}, ${x2} ${y2}` });
  }
  return out;
});

onMounted(fetchFlows);
</script>
