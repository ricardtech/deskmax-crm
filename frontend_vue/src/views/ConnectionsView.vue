<template>
  <main class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-8 space-y-6">
    <header class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-800">
      <div>
        <h1 class="text-2xl font-bold text-slate-100 flex items-center gap-3">
          Canais &amp; Conexões Omnichannel
          <span class="text-xs px-2.5 py-1 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-semibold">
            Evolution API v2
          </span>
        </h1>
        <p class="text-xs text-slate-400 mt-1">Conecte múltiplas instâncias de WhatsApp com pareamento por QR Code e proteção Anti-Ban</p>
      </div>

      <button
        type="button"
        @click="showCreateModal = true"
        class="px-4 py-2.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs transition-colors flex items-center gap-2 shadow-lg shadow-emerald-500/20"
      >
        <Plus class="w-4 h-4" /> Adicionar Nova Conexão
      </button>
    </header>

    <div v-if="errorMsg" class="p-3 rounded-xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">
      {{ errorMsg }}
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      <div v-if="isLoading" class="col-span-full text-center text-slate-400 py-8 text-xs">Carregando conexões...</div>
      <div v-else-if="instances.length === 0" class="col-span-full text-center text-slate-500 py-8 text-xs">
        Nenhuma conexão cadastrada ainda. Clique em "Adicionar Nova Conexão".
      </div>

      <div
        v-for="inst in instances"
        :key="inst.id"
        class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 shadow-sm flex flex-col justify-between hover:border-slate-700 transition-all space-y-4"
      >
        <div>
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center gap-3">
              <div class="w-11 h-11 rounded-xl flex items-center justify-center font-bold text-lg bg-emerald-500/15 text-emerald-400">
                <Smartphone class="w-5 h-5" />
              </div>
              <div>
                <h3 class="text-sm font-bold text-slate-100">{{ inst.name }}</h3>
                <p class="text-xs text-slate-400">WhatsApp (Evolution API)</p>
              </div>
            </div>

            <span
              :class="[
                'px-2.5 py-1 rounded-full text-[10px] font-semibold border flex items-center gap-1.5',
                inst.status === 'open'
                  ? 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30'
                  : 'bg-amber-500/15 text-amber-400 border-amber-500/30'
              ]"
            >
              <span class="w-1.5 h-1.5 rounded-full" :class="inst.status === 'open' ? 'bg-emerald-400 animate-pulse' : 'bg-amber-400 animate-ping'"></span>
              {{ inst.status === 'open' ? 'Conectado' : inst.status }}
            </span>
          </div>

          <div class="mt-4 p-3 rounded-xl bg-slate-950 border border-slate-800 space-y-1.5 text-xs">
            <div class="flex justify-between">
              <span class="text-slate-500">Identificador:</span>
              <span class="text-slate-300 font-mono font-medium">{{ inst.instanceKey }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-slate-500">Telefone:</span>
              <span class="text-slate-300 font-mono">{{ inst.phone || 'Aguardando QR Code' }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-slate-500">Brain.IA:</span>
              <span class="text-emerald-400 font-medium">{{ inst.isAiEnabled ? 'Ativo' : 'Manual' }}</span>
            </div>
          </div>
        </div>

        <div class="pt-4 border-t border-slate-800 flex items-center justify-between">
          <button
            type="button"
            @click="openQr(inst)"
            class="px-3.5 py-1.5 rounded-xl bg-emerald-500 text-slate-950 font-bold text-xs hover:bg-emerald-400 transition-colors flex items-center gap-1.5"
          >
            <QrCode class="w-3.5 h-3.5" />
            <span>Escanear QR Code</span>
          </button>

          <button type="button" @click="deleteInstance(inst.id)" class="text-slate-500 hover:text-rose-400 p-1.5 rounded-lg" title="Excluir conexão">
            <Trash2 class="w-4 h-4" />
          </button>
        </div>
      </div>
    </div>

    <div v-if="showCreateModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="createInstance" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">Adicionar Nova Conexão WhatsApp</h2>
        <div>
          <label class="block text-xs text-slate-400 mb-1">Nome da Conexão *</label>
          <input v-model="newName" required placeholder="Ex: WhatsApp Comercial" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        </div>
        <label class="flex items-center gap-2 text-xs text-slate-300">
          <input v-model="newAiEnabled" type="checkbox" class="rounded bg-slate-950 border-slate-700" />
          Habilitar auto-resposta Brain.IA (Gemini + RAG) nesta instância
        </label>
        <div class="flex justify-end gap-2">
          <button type="button" @click="showCreateModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" :disabled="isCreating" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">
            {{ isCreating ? 'Criando...' : 'Provisionar Instância' }}
          </button>
        </div>
      </form>
    </div>

    <div v-if="qrModal.open" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <div class="w-full max-w-sm rounded-2xl bg-slate-900 border border-slate-800 p-6 text-center space-y-4">
        <h2 class="text-lg font-bold text-white">Parear {{ qrModal.name }}</h2>
        <div v-if="qrModal.qrcode" class="bg-white p-3 rounded-xl inline-block">
          <img :src="qrModal.qrcode.startsWith('data:') ? qrModal.qrcode : `data:image/png;base64,${qrModal.qrcode}`" alt="QR Code WhatsApp" class="w-56 h-56 object-contain" />
        </div>
        <p v-else class="text-xs text-slate-400 py-8">QR Code ainda não retornado pela Evolution API. Verifique `EVOLUTION_API_URL` e `EVOLUTION_API_KEY`.</p>
        <p class="text-xs text-slate-400">Status: <span class="text-emerald-400 font-semibold">{{ qrModal.status }}</span></p>
        <button type="button" @click="qrModal.open = false" class="w-full py-2 rounded-xl bg-slate-800 text-xs font-semibold text-white">Fechar</button>
      </div>
    </div>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { Plus, QrCode, Smartphone, Trash2 } from '@lucide/vue';
import { apiFetch } from '../api/client';
import type { InstanceItem } from '../types/crm';

const instances = ref<InstanceItem[]>([]);
const isLoading = ref(false);
const isCreating = ref(false);
const errorMsg = ref('');
const showCreateModal = ref(false);
const newName = ref('');
const newAiEnabled = ref(true);
const qrModal = ref({ open: false, name: '', qrcode: '', status: '' });

async function loadData() {
  isLoading.value = true;
  errorMsg.value = '';
  try {
    const res = await apiFetch<{ instances: InstanceItem[] }>('/api/instances');
    instances.value = res.instances || [];
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao carregar conexões';
  } finally {
    isLoading.value = false;
  }
}

async function createInstance() {
  isCreating.value = true;
  errorMsg.value = '';
  try {
    await apiFetch('/api/instances', {
      method: 'POST',
      body: { name: newName.value, isAiEnabled: newAiEnabled.value },
    });
    newName.value = '';
    showCreateModal.value = false;
    await loadData();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao criar instância';
  } finally {
    isCreating.value = false;
  }
}

async function openQr(inst: InstanceItem) {
  qrModal.value = { open: true, name: inst.name, qrcode: inst.qrcode || '', status: inst.status };
  try {
    const res = await apiFetch<{ qrcode: string; status: string }>(`/api/instances/${inst.id}/qrcode`);
    qrModal.value.qrcode = res.qrcode || qrModal.value.qrcode;
    qrModal.value.status = res.status || qrModal.value.status;
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao buscar QR Code';
  }
}

async function deleteInstance(id: string) {
  try {
    await apiFetch(`/api/instances/${id}`, { method: 'DELETE' });
    await loadData();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao remover instância';
  }
}

onMounted(loadData);
</script>
