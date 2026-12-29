import { inicializarTelemetria, registrarErroAplicativo } from '~/utils/telemetry';

export default defineNuxtPlugin((nuxtApp) => {
  const runtimeConfig = useRuntimeConfig();

  // 1. Inicializar cliente Aptabase e registrar acesso inicial com Referrer e Página
  inicializarTelemetria(
    runtimeConfig.public.aptabaseAppKey as string,
    runtimeConfig.public.aptabaseHost as string,
  );
  if (typeof window !== 'undefined') {
    import('~/utils/telemetry').then(({ registrarEvento }) => {
      registrarEvento('Acesso ao DeskMax CRM', {
        'Página': window.location.pathname,
        'Referrer': document.referrer || '',
      }).catch(() => {});
    }).catch(() => {});
  }

  // 2. Interceptar erros do Vue 3 e enviar diretamente para a aba "Erros e Falhas" do Aptabase
  nuxtApp.vueApp.config.errorHandler = (error, instance, info) => {
    console.error('[Vue ErrorHandler]', error, info);
    registrarErroAplicativo(error, {
      tela: window.location.pathname,
      severidade: 'error',
      kind: 'handled',
    });
  };

  // 3. Interceptar erros globais do navegador e rejeições de Promise não tratadas
  if (typeof window !== 'undefined') {
    window.addEventListener('error', (event) => {
      registrarErroAplicativo(event.error || event.message, {
        tela: window.location.pathname,
        severidade: 'error',
        kind: 'unhandled',
      });
    });

    window.addEventListener('unhandledrejection', (event) => {
      registrarErroAplicativo(event.reason || 'Unhandled Promise Rejection', {
        tela: window.location.pathname,
        severidade: 'error',
        kind: 'unhandled',
      });
    });
  }
});
