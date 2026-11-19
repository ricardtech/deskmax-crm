---
name: "deskmax-setup-evolution"
description: "Guia de gestão de instâncias multi-canal e Evolution API v2.3.7 no DeskMax CRM sem WAHA e sem Supabase"
---

# DeskMax CRM - Gestão de Conexões Evolution API v2.3.7

Este guia documenta o padrão arquitetural do DeskMax CRM para comunicação multi-números e multi-canal usando a Evolution API v2.3.7 instalada no Dokploy (`srv01br`).

## Diretrizes de Infraestrutura
- **Zero WAHA:** O DeskMax CRM não utiliza WAHA. Todas as operações de mensageria utilizam a Evolution API v2.
- **Zero Supabase:** O armazenamento de dados e sessões reside exclusivamente no PostgreSQL Central do `srv01br` (`ricardtech_chat`).
- **Runtime Exclusivo:** O servidor e as rotas de webhook rodam sob **Bun 1.4.4**.

## Endpoints e Parâmetros
- **Servidor Evolution API:** `https://evolution.ricardtech.top`
- **Instância Primária:** `RicardTech-Principal`
- **Webhook do DeskMax CRM:** `https://deskmax.ricardtech.top/api/webhook/evolution`
- **Eventos Monitorados:**
  - `MESSAGES_UPSERT` (novas mensagens recebidas/enviadas)
  - `CONNECTION_UPDATE` (leitura de QR Code, conexão ou desconexão)
  - `CHATS_UPSERT` (novas conversas abertas)
