<template>
  <main class="flex flex-1 h-full overflow-hidden bg-slate-950">
    <aside class="w-72 border-r border-slate-800 bg-slate-900/60 p-4 flex flex-col gap-3">
      <div class="flex items-center justify-between">
        <h1 class="text-base font-bold text-white">Fluxos de Automação</h1>
        <button type="button" @click="fetchFlows" class="text-xs text-cyan-400 hover:underline">Atualizar</button>
      </div>
      <div v-if="isLoading" class="text-xs text-slate-400 py-4">Carregando fluxos...</div>
      <div v-else-if="flows.length === 0" class="text-xs text-slate-500 py-4">Nenhum fluxo cadastrado para este tenant.</div>
      <button
        v-for="flow in flows"
        :key="flow.id"
        type="button"
        @click="selectFlow(flow)"
        class="p-3 rounded-xl border text-left transition"
        :class="currentFlow?.id === flow.id ? 'bg-emerald-500/10 border-emerald-500/40 text-white' : 'bg-slate-950/60 border-slate-800 text-slate-300'"
      >
        <div class="flex items-center justify-between">
          <span class="text-sm font-semibold">{{ flow.name }}</span>
          <span class="text-[10px] px-2 py-0.5 rounded-full" :class="flow.active ? 'bg-emerald-500/20 text-emerald-300' : 'bg-slate-800 text-slate-400'">
            {{ flow.active ? 'Ativo' : 'Pausado' }}
          </span>
        </div>
        <p class="text-[11px] text-slate-400 mt-1">{{ flow.nodes.length }} nós · Gatilho: {{ flow.triggerType }}</p>
      </button>
    </aside>

    <section class="flex-1 flex flex-col overflow-hidden">
      <header v-if="currentFlow" class="px-6 py-4 border-b border-slate-800 flex flex-wrap items-center justify-between gap-3 bg-slate-900/40">
        <div>
          <h2 class="font-bold text-white">{{ currentFlow.name }}</h2>
          <p class="text-xs text-slate-400">{{ currentFlow.description || 'Editor visual persistido no PostgreSQL' }}</p>
        </div>
        <div class="flex items-center gap-2">
          <button type="button" @click="addNode('message')" class="px-3 py-1.5 rounded-xl bg-slate-800 text-xs text-slate-200 hover:bg-slate-700">+ Mensagem</button>
          <button type="button" @click="addNode('menu')" class="px-3 py-1.5 rounded-xl bg-slate-800 text-xs text-slate-200 hover:bg-slate-700">+ Menu</button>
          <button type="button" @click="addNode('transfer')" class="px-3 py-1.5 rounded-xl bg-slate-800 text-xs text-slate-200 hover:bg-slate-700">+ Transferir</button>
          <button
            type="button"
            @click="saveFlow"
            :disabled="isSaving"
            class="px-4 py-1.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 text-xs font-bold"
          >
            {{ isSaving ? 'Salvando...' : saveSuccess ? 'Salvo!' : 'Salvar Fluxo' }}
          </button>
        </div>
      </header>

      <div v-if="currentFlow" class="flex-1 flex overflow-hidden">
        <div class="flex-1 overflow-auto p-6 space-y-3">
          <div
            v-for="node in currentFlow.nodes"
            :key="node.id"
            @click="selectedNode = node"
            class="p-4 rounded-2xl border cursor-pointer max-w-xl transition"
            :class="selectedNode?.id === node.id ? 'bg-slate-900 border-emerald-500/60' : 'bg-slate-900/60 border-slate-800'"
          >
            <div class="flex items-center justify-between">
              <span class="text-xs font-bold uppercase text-cyan-400">{{ node.type }}</span>
              <button v-if="node.type !== 'start'" type="button" @click.stop="removeNode(node.id)" class="text-xs text-red-400 hover:underline">Remover</button>
            </div>
            <p class="text-sm font-semibold text-white mt-1">{{ node.data.label }}</p>
            <p v-if="node.data.text" class="text-xs text-slate-300 mt-1 whitespace-pre-wrap">{{ node.data.text }}</p>
          </div>
        </div>

        <aside v-if="selectedNode" class="w-80 bg-slate-900 border-l border-slate-800 p-5 space-y-4 overflow-y-auto">
          <h3 class="text-sm font-bold text-white">Propriedades do Nó</h3>
          <div>
            <label class="block text-xs text-slate-400 mb-1">Rótulo</label>
            <input v-model="selectedNode.data.label" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-xs text-white" />
          </div>
          <div v-if="selectedNode.data.text !== undefined">
            <label class="block text-xs text-slate-400 mb-1">Mensagem / Conteúdo</label>
            <textarea v-model="selectedNode.data.text" rows="4" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-xs text-white" />
          </div>
        </aside>
      </div>
      <div v-else class="flex-1 flex items-center justify-center text-sm text-slate-500">
        Selecione um fluxo à esquerda para editar.
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import { onMounted } from 'vue';
import { useFlowbuilder } from '../composables/useFlowbuilder';

const { flows, currentFlow, selectedNode, isLoading, isSaving, saveSuccess, fetchFlows, selectFlow, addNode, removeNode, saveFlow } = useFlowbuilder();

onMounted(fetchFlows);
</script>
