<template>
  <main class="flex flex-col flex-1 h-full overflow-hidden bg-slate-950 p-6 md:p-8 space-y-6">
    <header class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">Funil Kanban de Vendas</h1>
        <p class="text-sm text-slate-400">
          {{ totalDealsCount }} negócios · Pipeline total:
          <span class="text-emerald-400 font-semibold">R$ {{ totalPipelineValue.toLocaleString('pt-BR', { minimumFractionDigits: 2 }) }}</span>
        </p>
      </div>
      <div class="flex items-center gap-2">
        <button type="button" @click="fetchKanban" class="px-3 py-2 rounded-xl bg-slate-900 border border-slate-800 text-xs text-slate-300 hover:border-emerald-500/40">
          Atualizar
        </button>
        <button type="button" @click="openNewDeal" class="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 text-xs font-bold">
          <Plus class="w-4 h-4" />
          Novo Negócio
        </button>
      </div>
    </header>

    <div v-if="errorMsg" class="p-3 rounded-xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">
      {{ errorMsg }}
    </div>

    <div v-if="isLoading" class="text-slate-400 text-sm py-8 text-center">Carregando funil Kanban...</div>

    <div v-else class="flex-1 flex gap-4 overflow-x-auto pb-4">
      <section
        v-for="lane in lanes"
        :key="lane.id"
        @dragover.prevent
        @drop="onDrop($event, lane.id)"
        class="w-80 shrink-0 rounded-2xl bg-slate-900/70 border border-slate-800 flex flex-col max-h-full"
      >
        <div class="p-4 border-b border-slate-800 flex items-center justify-between">
          <div class="flex items-center gap-2">
            <span class="w-2.5 h-2.5 rounded-full" :style="{ backgroundColor: lane.color }" />
            <h2 class="font-bold text-sm text-white">{{ lane.title }}</h2>
          </div>
          <span class="text-xs font-mono text-slate-400">{{ lane.cardsCount }}</span>
        </div>

        <div class="flex-1 overflow-y-auto p-3 space-y-3">
          <article
            v-for="card in lane.cards"
            :key="card.id"
            draggable="true"
            @dragstart="onDragStart($event, card.id)"
            class="p-4 rounded-xl bg-slate-950/80 border border-slate-800 hover:border-emerald-500/40 cursor-grab space-y-2"
          >
            <h3 class="text-sm font-semibold text-white">{{ card.title }}</h3>
            <p class="text-xs text-slate-400">{{ card.contact.name }} · {{ card.contact.number }}</p>
            <div class="flex items-center justify-between pt-1">
              <span class="text-xs font-bold text-emerald-400">R$ {{ Number(card.value || 0).toLocaleString('pt-BR', { minimumFractionDigits: 2 }) }}</span>
              <span v-if="card.user" class="text-[11px] text-slate-500">{{ card.user.name }}</span>
            </div>
          </article>
          <p v-if="lane.cards.length === 0" class="text-xs text-slate-600 text-center py-6">Arraste um negócio para cá</p>
        </div>
      </section>
    </div>

    <div v-if="showNewDealModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="createDeal" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">Novo Negócio no Kanban</h2>
        <div class="space-y-3">
          <div>
            <label class="block text-xs text-slate-400 mb-1">Título *</label>
            <input v-model="form.title" required class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1">Etapa *</label>
            <select v-model="form.laneId" required class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white">
              <option v-for="l in lanes" :key="l.id" :value="l.id">{{ l.title }}</option>
            </select>
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1">Contato *</label>
            <select v-model="form.contactId" required class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white">
              <option value="" disabled>Selecione um contato</option>
              <option v-for="c in contacts" :key="c.id" :value="c.id">{{ c.name }} ({{ c.number }})</option>
            </select>
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1">Valor (R$)</label>
            <input v-model="form.value" type="number" step="0.01" min="0" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
        </div>
        <div class="flex justify-end gap-2">
          <button type="button" @click="showNewDealModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" :disabled="isCreating" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">
            {{ isCreating ? 'Salvando...' : 'Criar Negócio' }}
          </button>
        </div>
      </form>
    </div>
  </main>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { Plus } from '@lucide/vue';
import { apiFetch } from '../api/client';
import { useKanban } from '../composables/useKanban';
import type { ContactItem } from '../types/crm';

const { lanes, isLoading, totalPipelineValue, totalDealsCount, fetchKanban, moveCard } = useKanban();

const showNewDealModal = ref(false);
const isCreating = ref(false);
const errorMsg = ref('');
const contacts = ref<ContactItem[]>([]);
const form = ref({ title: '', laneId: '', contactId: '', value: '0' });

function onDragStart(e: DragEvent, cardId: string) {
  e.dataTransfer?.setData('text/plain', cardId);
}

async function onDrop(e: DragEvent, targetLaneId: string) {
  const cardId = e.dataTransfer?.getData('text/plain');
  if (cardId) await moveCard(cardId, targetLaneId);
}

async function openNewDeal() {
  errorMsg.value = '';
  form.value = { title: '', laneId: lanes.value[0]?.id || '', contactId: '', value: '0' };
  showNewDealModal.value = true;
  try {
    const res = await apiFetch<{ contacts: ContactItem[] }>('/api/contacts');
    contacts.value = res.contacts || [];
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao carregar contatos';
  }
}

async function createDeal() {
  isCreating.value = true;
  errorMsg.value = '';
  try {
    await apiFetch('/api/kanban/cards', {
      method: 'POST',
      body: {
        title: form.value.title,
        laneId: form.value.laneId,
        contactId: form.value.contactId,
        value: String(form.value.value || '0'),
      },
    });
    showNewDealModal.value = false;
    await fetchKanban();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao criar negócio';
  } finally {
    isCreating.value = false;
  }
}
</script>
