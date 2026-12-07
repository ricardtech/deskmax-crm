# Changelog — DeskMax CRM

Todas as alterações notáveis deste projeto serão documentadas neste arquivo.

O formato é baseado no [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/),
e este projeto adere ao [Versionamento Semântico](https://semver.org/lang/pt-BR/).

---

## [v1.0.1] - 06/12/2026

### Adicionado
- **Telemetria Web com `Referrer` e `Página` (`app/plugins/aptabase.client.ts`):** Registro automático do evento `Acesso ao DeskMax CRM` com `Página` (`window.location.pathname`) e `Referrer` (`document.referrer || ''`) para alimentar o card **Fontes de tráfego** no Aptabase.

### 📊 Métricas de Código
- **Total**: **8.064 linhas** de código em **56 arquivos-fonte** (`53` `.ts` · `1` `.vue` · `1` `.js` · `1` `.css`).
