<script setup lang="ts">
import { ref, onMounted } from 'vue';
import DeskMaxWorkspace from './DeskMaxWorkspace.vue';
import { apiFetch } from './api/client';

interface AuthSession {
  user: { id: string; name: string; email: string; role: string };
  tenant: { id: string; name: string; plan: string };
}

const session = ref<AuthSession | null>(null);
const checking = ref(true);
const email = ref('');
const password = ref('');
const loading = ref(false);
const errorMsg = ref('');

async function checkSession() {
  checking.value = true;
  try {
    session.value = await apiFetch<AuthSession>('/api/v1/auth/me');
  } catch {
    session.value = null;
  } finally {
    checking.value = false;
  }
}

async function handleLogin() {
  errorMsg.value = '';
  loading.value = true;
  try {
    const res = await apiFetch<AuthSession>('/api/v1/auth/login', {
      method: 'POST',
      body: { email: email.value, password: password.value },
    });
    session.value = { user: res.user, tenant: res.tenant };
  } catch (err: any) {
    errorMsg.value = err?.message || 'Credenciais inválidas';
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  checkSession();
});
</script>

<template>
  <div v-if="checking" class="min-h-screen bg-[#07090f] flex items-center justify-center text-slate-400 text-sm">
    Carregando DeskMax CRM...
  </div>

  <div v-else-if="!session" class="min-h-screen bg-[#07090f] flex items-center justify-center p-4">
    <div class="w-full max-w-md bg-[#0f131f] border border-white/10 rounded-2xl p-8 shadow-2xl">
      <div class="text-center mb-6">
        <img src="/branding/deskmax-logo.svg" alt="DeskMax CRM" class="w-14 h-14 mx-auto mb-3 rounded-2xl" />
        <h1 class="text-2xl font-bold text-white tracking-tight">DeskMax CRM</h1>
        <p class="text-xs text-slate-400 mt-1">Central de Atendimento Multi-Tenant &amp; Automação</p>
      </div>

      <div v-if="errorMsg" class="mb-4 p-3 rounded-xl bg-red-500/10 border border-red-500/30 text-red-400 text-xs text-center">
        {{ errorMsg }}
      </div>

      <form class="space-y-4" @submit.prevent="handleLogin">
        <div>
          <label class="block text-xs font-medium text-slate-300 mb-1.5">E-mail</label>
          <input
            v-model="email"
            type="email"
            required
            placeholder="seu@email.com"
            class="w-full px-3.5 py-2.5 bg-[#07090f] border border-white/10 rounded-xl text-sm text-white placeholder-slate-500 focus:outline-none focus:border-indigo-500"
          />
        </div>
        <div>
          <label class="block text-xs font-medium text-slate-300 mb-1.5">Senha</label>
          <input
            v-model="password"
            type="password"
            required
            placeholder="••••••••"
            class="w-full px-3.5 py-2.5 bg-[#07090f] border border-white/10 rounded-xl text-sm text-white placeholder-slate-500 focus:outline-none focus:border-indigo-500"
          />
        </div>
        <button
          type="submit"
          :disabled="loading"
          class="w-full py-2.5 bg-indigo-600 hover:bg-indigo-500 disabled:opacity-60 text-white font-semibold rounded-xl text-sm transition-colors cursor-pointer"
        >
          {{ loading ? 'Autenticando...' : 'Entrar no DeskMax CRM' }}
        </button>
      </form>
    </div>
  </div>

  <DeskMaxWorkspace v-else :session="session" />
</template>
