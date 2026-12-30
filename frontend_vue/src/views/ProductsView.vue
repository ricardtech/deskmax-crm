<template>
  <main class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-8 space-y-6">
    <header class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-800">
      <div>
        <h1 class="text-2xl font-bold text-slate-100 flex items-center gap-3">
          Planos IPTV &amp; Catálogo de Serviços
          <span class="text-xs px-2.5 py-1 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-semibold">
            {{ products.length }} planos
          </span>
        </h1>
        <p class="text-xs text-slate-400 mt-1">Tabela oficial de planos, telas e valores para consulta rápida da equipe e da IA</p>
      </div>
      <button type="button" @click="openCreate" class="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs flex items-center gap-1.5">
        <Plus class="w-4 h-4" /> Novo Plano / Serviço
      </button>
    </header>

    <div v-if="errorMsg" class="p-3 rounded-xl bg-red-950/30 border border-red-500/40 text-xs text-red-300">{{ errorMsg }}</div>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
      <div v-if="isLoading" class="col-span-full text-center text-slate-400 py-8 text-xs">Carregando catálogo...</div>
      <div v-else-if="products.length === 0" class="col-span-full text-center text-slate-500 py-8 text-xs">Nenhum plano cadastrado ainda.</div>
      <article v-for="p in products" :key="p.id" class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between space-y-4">
        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <span class="px-2.5 py-0.5 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 text-[10px] font-bold uppercase">
              {{ p.category }} · {{ p.billingCycle }}
            </span>
            <span class="text-xs text-slate-400 font-mono">{{ p.screens }} tela(s)</span>
          </div>
          <h3 class="text-base font-bold text-white">{{ p.name }}</h3>
          <p class="text-2xl font-extrabold text-emerald-400">R$ {{ Number(p.price || 0).toLocaleString('pt-BR', { minimumFractionDigits: 2 }) }}</p>
          <p class="text-xs text-slate-400 whitespace-pre-wrap">{{ p.description || 'Sem descrição adicional.' }}</p>
        </div>
        <div class="pt-3 border-t border-slate-800 flex justify-end gap-2 text-xs">
          <button type="button" @click="openEdit(p)" class="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-200 hover:text-emerald-400 inline-flex items-center gap-1">
            <Edit class="w-3 h-3" /> Editar
          </button>
          <button type="button" @click="removeProduct(p.id)" class="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-400 hover:text-rose-400 inline-flex items-center gap-1">
            <Trash2 class="w-3 h-3" /> Excluir
          </button>
        </div>
      </article>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <form @submit.prevent="saveProduct" class="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <h2 class="text-lg font-bold text-white">{{ editingId ? 'Editar Plano' : 'Novo Plano IPTV / Serviço' }}</h2>
        <div class="space-y-3 text-xs">
          <input v-model="form.name" required placeholder="Nome (ex: Plano Mensal Full HD)" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          <div class="grid grid-cols-2 gap-3">
            <input v-model.number="form.price" type="number" step="0.01" min="0" required placeholder="Preço (R$)" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
            <input v-model.number="form.screens" type="number" min="1" required placeholder="Telas" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <select v-model="form.billingCycle" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white">
              <option value="mensal">Mensal</option>
              <option value="trimestral">Trimestral</option>
              <option value="semestral">Semestral</option>
              <option value="anual">Anual</option>
            </select>
            <input v-model="form.category" placeholder="Categoria (iptv, revenda)" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
          </div>
          <textarea v-model="form.description" placeholder="Benefícios, apps compatíveis, observações..." rows="3" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-sm text-white" />
        </div>
        <div class="flex justify-end gap-2">
          <button type="button" @click="showModal = false" class="px-4 py-2 rounded-xl bg-slate-800 text-xs text-slate-300">Cancelar</button>
          <button type="submit" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold">Salvar Plano</button>
        </div>
      </form>
    </div>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { Edit, Plus, Trash2 } from '@lucide/vue';
import { apiFetch } from '../api/client';

const products = ref<any[]>([]);
const isLoading = ref(false);
const errorMsg = ref('');
const showModal = ref(false);
const editingId = ref<string | null>(null);
const form = ref({ name: '', category: 'iptv', price: 35, billingCycle: 'mensal', screens: 1, description: '' });

async function loadProducts() {
  isLoading.value = true;
  errorMsg.value = '';
  try {
    const res = await apiFetch<{ products: any[] }>('/api/products');
    products.value = res.products || [];
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao carregar planos';
  } finally {
    isLoading.value = false;
  }
}

function openCreate() {
  editingId.value = null;
  form.value = { name: '', category: 'iptv', price: 35, billingCycle: 'mensal', screens: 1, description: '' };
  showModal.value = true;
}

function openEdit(p: any) {
  editingId.value = p.id;
  form.value = { name: p.name, category: p.category, price: Number(p.price), billingCycle: p.billingCycle, screens: p.screens, description: p.description || '' };
  showModal.value = true;
}

async function saveProduct() {
  try {
    if (editingId.value) {
      await apiFetch(`/api/products/${editingId.value}`, { method: 'PUT', body: form.value });
    } else {
      await apiFetch('/api/products', { method: 'POST', body: form.value });
    }
    showModal.value = false;
    await loadProducts();
  } catch (err: any) {
    errorMsg.value = err?.message || 'Erro ao salvar plano';
  }
}

async function removeProduct(id: string) {
  await apiFetch(`/api/products/${id}`, { method: 'DELETE' });
  await loadProducts();
}

onMounted(loadProducts);
</script>
