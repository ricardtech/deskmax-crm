<template>
  <main class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-8 space-y-6">
    <header class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-800">
      <div>
        <h1 class="text-2xl font-bold text-slate-100 flex items-center gap-3">
          Campanhas &amp; Disparos em Massa
          <span class="text-xs px-2.5 py-1 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-semibold">
            Proteção Anti-Ban Ativa
          </span>
        </h1>
        <p class="text-xs text-slate-400 mt-1">Crie campanhas segmentadas respeitando Opt-Out LGPD e jitter humano da Evolution API</p>
      </div>

      <button
        type="button"
        @click="openModal"
        class="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs flex items-center gap-1.5 shadow-md shadow-emerald-500/10"
      >
        <Plus class="w-4 h-4" /> Nova Campanha
      </button>
    </header>

    <div v-if="errorMsg" class="p-3 rounded-xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">
      {{ errorMsg }}
    </div>

    <div class="bg-slate-900/80 border border-slate-800 rounded-2xl overflow-hidden">
      <table class="w-full text-left text-xs">
        <thead>
          <tr class="border-b border-slate-800 text-slate-400 bg-slate-900">
            <th class="py-3.5 px-4 font-semibold">Campanha</th>
            <th class="py-3.5 px-4 font-semibold">Status</th>
            <th class="py-3.5 px-4 font-semibold">Alcance</th>
            <th class="py-3.5 px-4 font-semibold">Mensagem</th>
            <th class="py-3.5 px-4 font-semibold text-right">Ações</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/60">
          <tr v-if="isLoading">
            <td colspan="5" class="py-8 text-center text-slate-400">Carregando campanhas...</td>
          </tr>
          <tr v-else-if="campaigns.length === 0">
            <td colspan="5" class="py-8 text-center text-slate-500">Nenhuma campanha criada ainda.</td>
          </tr>
          <tr v-for="c in campaigns" :key="c.id" class="hover:bg-slate-800/40">
            <td class="py-3.5 px-4 font-semibold text-slate-200">{{ c.name }}</td>
            <td class="py-3.5 px-4">
              <span class="px-2 py-0.5 rounded-full text-[10px] font-semibold bg-slate-800 text-emerald-400 border border-slate-700 uppercase">
                {{ c.status }}
              </span>
            </td>
            <td class="py-3.5 px-4 font-mono text-slate-300">{{ c.sentContacts }} / {{ c.totalContacts }}</td>
            <td class="py-3.5 px-4 text-slate-400 max-w-xs truncate">{{ c.messageTemplate }}</td>
            <td class="py-3.5 px-4 text-right">
              <button
                type="button"
                @click="deleteCampaign(c.id)"
                class="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-400 hover:text-rose-400 hover:bg-rose-950/30 inline-flex items-center gap-1"
              >
                <Trash2 class="w-3 h-3" /> Excluir
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="createCampaign" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">Nova Campanha WhatsApp</h2>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">Nome da Campanha *</label>
            <input v-model="form.name" required class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">Instância WhatsApp *</label>
            <select v-model="form.whatsappId" required class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white">
              <option value="" disabled>Selecione uma instância</option>
              <option v-for="inst in instances" :key="inst.id" :value="inst.id">{{ inst.name }} ({{ inst.status }})</option>
            </select>
          </div>
          <div>
            <label class="block text-slate-400 mb-1">Mensagem *</label>
            <textarea v-model="form.messageTemplate" required rows="4" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
        </div>
        <div class="flex justify-end gap-2">
          <button type="button" @click="showModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" :disabled="isSaving" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">
            {{ isSaving ? 'Criando...' : 'Criar Campanha' }}
          </button>
        </div>
      </form>
    </div>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { Plus, Trash2 } from '@lucide/vue';
import { apiFetch } from '../api/client';
import type { InstanceItem } from '../types/crm';

interface CampaignItem {
  id: string;
  whatsappId: string;
  name: string;
  messageTemplate: string;
  status: string;
  totalContacts: number;
  sentContacts: number;
}

const campaigns = ref<CampaignItem[]>([]);
const instances = ref<InstanceItem[]>([]);
const isLoading = ref(false);
const isSaving = ref(false);
const errorMsg = ref('');
const showModal = ref(false);
const form = ref({ name: '', whatsappId: '', messageTemplate: '' });

async function loadCampaigns() {
  isLoading.value = true;
  errorMsg.value = '';
  try {
    const res = await apiFetch<{ campaigns: CampaignItem[] }>('/api/campaigns');
    campaigns.value = res.campaigns || [];
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao carregar campanhas';
  } finally {
    isLoading.value = false;
  }
}

async function openModal() {
  form.value = { name: '', whatsappId: '', messageTemplate: '' };
  showModal.value = true;
  try {
    const res = await apiFetch<{ instances: InstanceItem[] }>('/api/instances');
    instances.value = res.instances || [];
    if (instances.value.length > 0) form.value.whatsappId = instances.value[0].id;
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao carregar instâncias';
  }
}

async function createCampaign() {
  isSaving.value = true;
  errorMsg.value = '';
  try {
    await apiFetch('/api/campaigns', { method: 'POST', body: form.value });
    showModal.value = false;
    await loadCampaigns();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao criar campanha';
  } finally {
    isSaving.value = false;
  }
}

async function deleteCampaign(id: string) {
  try {
    await apiFetch(`/api/campaigns/${id}`, { method: 'DELETE' });
    await loadCampaigns();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao excluir campanha';
  }
}

onMounted(loadCampaigns);
</script>
