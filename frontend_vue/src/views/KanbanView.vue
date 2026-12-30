<template>
  <main class="flex flex-col flex-1 h-full overflow-hidden bg-slate-950">
    <header class="flex flex-wrap items-center justify-between gap-4 px-8 py-4 bg-slate-900/60 border-b border-slate-800 shrink-0">
      <div>
        <h1 class="text-xl font-bold text-slate-100 flex items-center gap-3">
          CRM Kanban de Vendas
          <span class="text-xs px-2.5 py-1 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-semibold">
            Pipeline Total: R$ {{ totalPipelineValue.toLocaleString('pt-BR', { minimumFractionDigits: 2 }) }}
          </span>
        </h1>
        <p class="text-xs text-slate-400 mt-0.5">Gerencie o ciclo comercial dos seus clientes do WhatsApp por etapas do funil ({{ totalDealsCount }} negócios)</p>
      </div>

      <div class="flex items-center gap-3">
        <button
          type="button"
          @click="fetchKanban"
          class="p-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 border border-slate-800 text-slate-300 text-xs font-medium flex items-center gap-1.5"
        >
          <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': isLoading }" />
          <span>Atualizar</span>
        </button>

        <button
          type="button"
          @click="showLaneModal = true"
          class="px-3.5 py-2 rounded-xl bg-slate-900 hover:bg-slate-800 border border-slate-700 text-slate-200 font-semibold text-xs flex items-center gap-1.5"
        >
          <Plus class="w-4 h-4 text-emerald-400" />
          <span>Nova Etapa</span>
        </button>

        <button
          type="button"
          @click="openNewDeal(lanes[0]?.id)"
          class="px-3.5 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs transition-colors flex items-center gap-1.5 shadow-md shadow-emerald-500/10"
        >
          <Plus class="w-4 h-4" />
          <span>Nova Oportunidade</span>
        </button>
      </div>
    </header>

    <div v-if="errorMsg" class="mx-8 mt-4 p-3 rounded-xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">
      {{ errorMsg }}
    </div>

    <div v-if="isLoading" class="flex-1 flex items-center justify-center text-sm text-slate-400">Carregando funil Kanban...</div>
    <div v-else class="flex-1 overflow-x-auto p-6 flex gap-4">
      <div
        v-for="lane in lanes"
        :key="lane.id"
        @dragover.prevent
        @drop="onDrop($event, lane.id)"
        :class="[
          'flex flex-col w-72 shrink-0 rounded-2xl bg-slate-900/80 border overflow-hidden transition-all',
          draggedSourceLaneId && draggedSourceLaneId !== lane.id
            ? 'border-dashed border-emerald-500/60 bg-emerald-950/20 shadow-lg shadow-emerald-950/30'
            : 'border-slate-800'
        ]"
      >
        <div class="p-3.5 border-b border-slate-800 flex items-center justify-between bg-slate-900">
          <div class="flex items-center gap-2">
            <span class="w-2.5 h-2.5 rounded-full" :style="{ backgroundColor: lane.color }"></span>
            <h3 class="text-xs font-semibold text-slate-200">{{ lane.title }}</h3>
            <span class="text-[10px] px-1.5 py-0.5 rounded-full bg-slate-800 text-slate-400">{{ lane.cardsCount }}</span>
          </div>
          <div class="flex items-center gap-1.5">
            <span class="text-[11px] font-bold text-emerald-400">
              R$ {{ Number(lane.totalValue || 0).toLocaleString('pt-BR', { minimumFractionDigits: 2 }) }}
            </span>
            <button type="button" @click="deleteLane(lane.id)" class="text-slate-500 hover:text-rose-400" title="Excluir etapa">
              <Trash2 class="w-3 h-3" />
            </button>
          </div>
        </div>

        <div class="flex-1 p-3 space-y-3 overflow-y-auto min-h-[220px]">
          <div
            v-for="card in lane.cards"
            :key="card.id"
            draggable="true"
            @dragstart="onDragStart($event, card.id, lane.id)"
            @dragend="onDragEnd"
            :class="[
              'p-3.5 rounded-xl bg-slate-950 border transition-all shadow-sm space-y-2.5 cursor-grab active:cursor-grabbing select-none',
              draggedCardId === card.id ? 'opacity-40 border-dashed border-emerald-500 scale-95' : 'border-slate-800 hover:border-emerald-500/40'
            ]"
          >
            <div class="flex items-start justify-between gap-2">
              <h4 class="text-xs font-bold text-slate-200">{{ card.title }}</h4>
              <span class="text-xs font-extrabold text-emerald-400 shrink-0">
                R$ {{ Number(card.value || 0).toLocaleString('pt-BR', { minimumFractionDigits: 2 }) }}
              </span>
            </div>
            <p class="text-[11px] text-slate-400 flex items-center gap-1.5">
              <Users class="w-3.5 h-3.5 text-slate-500 shrink-0" />
              <span class="truncate">{{ card.contact.name }} ({{ card.contact.number }})</span>
            </p>
            <div class="flex items-center justify-between pt-2 border-t border-slate-800/70 gap-2">
              <div class="flex items-center gap-1">
                <button type="button" @click="openEditDeal(card)" class="p-1 rounded bg-slate-900 text-slate-400 hover:text-emerald-400" title="Editar">
                  <Edit class="w-3 h-3" />
                </button>
                <button type="button" @click="deleteDeal(card.id)" class="p-1 rounded bg-slate-900 text-slate-400 hover:text-rose-400" title="Excluir">
                  <Trash2 class="w-3 h-3" />
                </button>
              </div>
              <button
                type="button"
                @click="$emit('open-chat')"
                class="text-[10px] text-emerald-400 hover:underline flex items-center gap-1 font-semibold"
              >
                Abrir Chat <ArrowRight class="w-3 h-3" />
              </button>
            </div>
          </div>

          <button
            type="button"
            @click="openNewDeal(lane.id)"
            class="w-full py-2 rounded-xl border border-dashed border-slate-800 hover:border-slate-700 text-slate-500 hover:text-slate-300 text-xs font-medium transition-colors flex items-center justify-center gap-1"
          >
            <Plus class="w-3.5 h-3.5" /> Adicionar negócio
          </button>
        </div>
      </div>
    </div>

    <div v-if="showLaneModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="createLane" class="w-full max-w-sm rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">Nova Etapa do Funil</h2>
        <input v-model="laneForm.title" required placeholder="Ex: Teste 2h Gerado" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        <div class="flex items-center gap-3 text-xs text-slate-400">
          <span>Cor:</span>
          <input v-model="laneForm.color" type="color" class="h-9 w-16 rounded bg-slate-950 border border-slate-800" />
        </div>
        <div class="flex justify-end gap-2">
          <button type="button" @click="showLaneModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">Criar Etapa</button>
        </div>
      </form>
    </div>

    <div v-if="showNewDealModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="saveDeal" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">{{ editingCardId ? 'Editar Oportunidade' : 'Nova Oportunidade no Kanban' }}</h2>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">Título *</label>
            <input v-model="form.title" required class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">Etapa *</label>
            <select v-model="form.laneId" required class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white">
              <option v-for="l in lanes" :key="l.id" :value="l.id">{{ l.title }}</option>
            </select>
          </div>
          <div v-if="!editingCardId">
            <label class="block text-slate-400 mb-1">Contato *</label>
            <select v-model="form.contactId" required class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white">
              <option value="" disabled>Selecione um contato</option>
              <option v-for="c in contacts" :key="c.id" :value="c.id">{{ c.name }} ({{ c.number }})</option>
            </select>
          </div>
          <div>
            <label class="block text-slate-400 mb-1">Valor (R$)</label>
            <input v-model="form.value" type="number" step="0.01" min="0" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
        </div>
        <div class="flex justify-end gap-2">
          <button type="button" @click="showNewDealModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" :disabled="isCreating" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">
            {{ isCreating ? 'Salvando...' : editingCardId ? 'Salvar Alterações' : 'Criar Oportunidade' }}
          </button>
        </div>
      </form>
    </div>
  </main>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { ArrowRight, Edit, Plus, RefreshCw, Trash2, Users } from '@lucide/vue';
import { apiFetch } from '../api/client';
import { useKanban, type KanbanCard } from '../composables/useKanban';
import type { ContactItem } from '../types/crm';

defineEmits<{ (e: 'open-chat'): void }>();

const { lanes, isLoading, totalPipelineValue, totalDealsCount, fetchKanban, moveCard } = useKanban();

const showNewDealModal = ref(false);
const editingCardId = ref<string | null>(null);
const isCreating = ref(false);
const errorMsg = ref('');
const contacts = ref<ContactItem[]>([]);
const draggedCardId = ref<string | null>(null);
const draggedSourceLaneId = ref<string | null>(null);
const showLaneModal = ref(false);
const laneForm = ref({ title: '', color: '#10b981' });
const form = ref({ title: '', laneId: '', contactId: '', value: '0' });

async function createLane() {
  await apiFetch('/api/kanban/lanes', { method: 'POST', body: { title: laneForm.value.title, color: laneForm.value.color, position: lanes.value.length + 1 } });
  laneForm.value = { title: '', color: '#10b981' };
  showLaneModal.value = false;
  await fetchKanban();
}

async function deleteLane(laneId: string) {
  await apiFetch(`/api/kanban/lanes/${laneId}`, { method: 'DELETE' });
  await fetchKanban();
}

function onDragStart(e: DragEvent, cardId: string, laneId: string) {
  draggedCardId.value = cardId;
  draggedSourceLaneId.value = laneId;
  e.dataTransfer?.setData('text/plain', cardId);
}

function onDragEnd() {
  draggedCardId.value = null;
  draggedSourceLaneId.value = null;
}

async function onDrop(e: DragEvent, targetLaneId: string) {
  const cardId = e.dataTransfer?.getData('text/plain') || draggedCardId.value;
  onDragEnd();
  if (cardId) await moveCard(cardId, targetLaneId);
}

async function openNewDeal(laneId?: string) {
  editingCardId.value = null;
  errorMsg.value = '';
  form.value = { title: '', laneId: laneId || lanes.value[0]?.id || '', contactId: '', value: '0' };
  showNewDealModal.value = true;
  try {
    const res = await apiFetch<{ contacts: ContactItem[] }>('/api/contacts');
    contacts.value = res.contacts || [];
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao carregar contatos';
  }
}

function openEditDeal(card: KanbanCard) {
  editingCardId.value = card.id;
  errorMsg.value = '';
  form.value = { title: card.title, laneId: card.laneId, contactId: card.contact.id, value: String(card.value || '0') };
  showNewDealModal.value = true;
}

async function saveDeal() {
  isCreating.value = true;
  errorMsg.value = '';
  try {
    if (editingCardId.value) {
      await apiFetch(`/api/kanban/cards/${editingCardId.value}`, {
        method: 'PUT',
        body: { title: form.value.title, laneId: form.value.laneId, value: String(form.value.value || '0') },
      });
    } else {
      await apiFetch('/api/kanban/cards', {
        method: 'POST',
        body: { title: form.value.title, laneId: form.value.laneId, contactId: form.value.contactId, value: String(form.value.value || '0') },
      });
    }
    showNewDealModal.value = false;
    await fetchKanban();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao salvar oportunidade';
  } finally {
    isCreating.value = false;
  }
}

async function deleteDeal(cardId: string) {
  try {
    await apiFetch(`/api/kanban/cards/${cardId}`, { method: 'DELETE' });
    await fetchKanban();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao excluir oportunidade';
  }
}
</script>
