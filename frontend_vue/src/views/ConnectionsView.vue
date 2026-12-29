<template>
  <main class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-6 md:p-8 space-y-6">
    <header class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">Conexões WhatsApp &amp; Anti-Ban</h1>
        <p class="text-sm text-slate-400">Instâncias reais gerenciadas via Evolution API v2 e proteção LGPD</p>
      </div>
      <button
        type="button"
        @click="showCreateModal = true"
        class="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 text-xs font-bold transition"
      >
        <Plus class="w-4 h-4" />
        Nova Instância
      </button>
    </header>

    <div v-if="errorMsg" class="p-3 rounded-xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">
      {{ errorMsg }}
    </div>

    <section v-if="antiBan" class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 grid grid-cols-1 md:grid-cols-4 gap-4">
      <div>
        <p class="text-xs text-slate-400">Score Anti-Ban</p>
        <p class="text-2xl font-bold" :style="{ color: antiBan.riskColor }">{{ antiBan.healthScore }}/100 ({{ antiBan.riskLevel }})</p>
      </div>
      <div>
        <p class="text-xs text-slate-400">Jitter Humano</p>
        <p class="text-sm font-semibold text-white">{{ antiBan.jitterMin }}s – {{ antiBan.jitterMax }}s</p>
      </div>
      <div>
        <p class="text-xs text-slate-400">Janela Comercial</p>
        <p class="text-sm font-semibold text-white">{{ antiBan.businessHours.range }}</p>
      </div>
      <div>
        <p class="text-xs text-slate-400">Opt-Out LGPD Detectados</p>
        <p class="text-sm font-semibold text-white">{{ antiBan.optOut.totalDetected }} contatos</p>
      </div>
    </section>

    <section class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      <div v-if="isLoading" class="col-span-full text-center text-slate-400 py-8">Carregando instâncias...</div>
      <div v-else-if="instances.length === 0" class="col-span-full text-center text-slate-500 py-8">
        Nenhuma instância WhatsApp cadastrada ainda.
      </div>
      <article
        v-for="inst in instances"
        :key="inst.id"
        class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4 flex flex-col justify-between"
      >
        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <h3 class="font-bold text-white">{{ inst.name }}</h3>
            <span
              class="px-2.5 py-0.5 rounded-full text-[11px] font-semibold"
              :class="inst.status === 'open' ? 'bg-emerald-500/20 text-emerald-300' : 'bg-amber-500/20 text-amber-300'"
            >
              {{ inst.status === 'open' ? 'Conectado' : inst.status }}
            </span>
          </div>
          <p class="text-xs font-mono text-slate-400">Key: {{ inst.instanceKey }}</p>
          <p class="text-xs text-slate-400">Telefone: {{ inst.phone || 'Aguardando pareamento' }}</p>
        </div>

        <div class="flex items-center gap-2 pt-2 border-t border-slate-800">
          <button
            type="button"
            @click="openQr(inst)"
            class="flex-1 inline-flex items-center justify-center gap-1.5 px-3 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 text-xs font-semibold text-white"
          >
            <QrCode class="w-4 h-4 text-emerald-400" />
            QR Code
          </button>
          <button
            type="button"
            @click="deleteInstance(inst.id)"
            class="px-3 py-2 rounded-xl bg-red-950/40 hover:bg-red-900/50 text-xs font-semibold text-red-300"
          >
            Remover
          </button>
        </div>
      </article>
    </section>

    <div v-if="showCreateModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="createInstance" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">Nova Instância Evolution API</h2>
        <div>
          <label class="block text-xs text-slate-400 mb-1">Nome da Conexão *</label>
          <input v-model="newName" required placeholder="Ex: WhatsApp Comercial" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        </div>
        <label class="flex items-center gap-2 text-xs text-slate-300">
          <input v-model="newAiEnabled" type="checkbox" class="rounded bg-slate-950 border-slate-700" />
          Habilitar atendimento automático por IA (Gemini + RAG)
        </label>
        <div class="flex justify-end gap-2">
          <button type="button" @click="showCreateModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" :disabled="isCreating" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">
            {{ isCreating ? 'Criando...' : 'Criar Instância' }}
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
        <p v-else class="text-xs text-slate-400 py-8">QR Code ainda não disponível. Verifique se a Evolution API está configurada no ambiente.</p>
        <p class="text-xs text-slate-400">Status: <span class="text-emerald-400 font-semibold">{{ qrModal.status }}</span></p>
        <button type="button" @click="qrModal.open = false" class="w-full py-2 rounded-xl bg-slate-800 text-xs font-semibold text-white">Fechar</button>
      </div>
    </div>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { Plus, QrCode } from '@lucide/vue';
import { apiFetch } from '../api/client';
import type { InstanceItem } from '../types/crm';

const instances = ref<InstanceItem[]>([]);
const antiBan = ref<any>(null);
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
    const [instRes, abRes] = await Promise.all([
      apiFetch<{ instances: InstanceItem[] }>('/api/instances'),
      apiFetch<{ antiban: any }>('/api/antiban/status'),
    ]);
    instances.value = instRes.instances || [];
    antiBan.value = abRes.antiban || null;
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
