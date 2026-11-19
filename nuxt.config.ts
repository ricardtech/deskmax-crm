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
    // Servidor
    databaseUrl: process.env.DATABASE_URL || 'postgresql://ricardchat_admin:UJDDmg8wIYa2j_5SshvQM1vOcp-afbYU@127.0.0.1:5432/ricardtech_chat',
    redisUrl: process.env.REDIS_URL || 'redis://:QRsXnQOFMh1puQHaLtil@127.0.0.1:6379/6',
    evolutionApiUrl: process.env.EVOLUTION_API_URL || 'https://evolution.ricardtech.top',
    evolutionApiKey: process.env.EVOLUTION_API_KEY || 'evo_ea102647be30653df28b7c5e7b7749e4216ed42468672021',
    aptabaseAppKey: process.env.APTABASE_APP_KEY || 'A-SH-7491729241',
    aptabaseHost: process.env.APTABASE_HOST || 'https://telemetry.ricardtech.top',

    // Público (Client)
    public: {
      aptabaseAppKey: 'A-SH-7491729241',
      aptabaseHost: 'https://telemetry.ricardtech.top',
    },
  },
});
