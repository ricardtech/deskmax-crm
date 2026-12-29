import tailwindcss from '@tailwindcss/vite';

// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  telemetry: false,
  devtools: { enabled: false },

  app: {
    head: {
      title: 'DeskMax CRM - Central Omnichannel & Inteligência de Atendimento',
      link: [
        { rel: 'icon', type: 'image/jpeg', href: '/branding/deskmax-logo-3d.jpg' },
      ],
    },
  },

  vite: {
    plugins: [
      tailwindcss(),
    ],
  },

  css: ['~/assets/css/main.css'],

  runtimeConfig: {
    // Servidor — segredos obrigatórios via ambiente, sem fallbacks hardcoded
    databaseUrl: process.env.DATABASE_URL || '',
    redisUrl: process.env.REDIS_URL || '',
    evolutionApiUrl: process.env.EVOLUTION_API_URL || 'https://evolution.ricardtech.top',
    evolutionApiKey: process.env.EVOLUTION_API_KEY || '',
    aptabaseAppKey: process.env.APTABASE_APP_KEY || '',
    aptabaseHost: process.env.APTABASE_HOST || 'https://telemetry.ricardtech.top',

    // Público (Client) — somente configuração pública, sem segredos
    public: {
      aptabaseAppKey: process.env.NUXT_PUBLIC_APTABASE_APP_KEY || '',
      aptabaseHost: process.env.NUXT_PUBLIC_APTABASE_HOST || 'https://telemetry.ricardtech.top',
    },
  },
});
