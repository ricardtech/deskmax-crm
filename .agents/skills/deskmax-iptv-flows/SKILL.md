---
name: "deskmax-iptv-flows"
description: "Fluxos de atendimento, automação de testes de 2h/4h e renovação de listas IPTV no DeskMax CRM"
---

# DeskMax CRM - Fluxos Especializados para IPTV & Streaming

Este guia documenta os fluxos operacionais e melhores práticas para operação de revenda de IPTV e streaming no DeskMax CRM, integrando **Play Max**, **Omni Gestor** e **Pay Hub**.

## 1. Funil de Oportunidades do Kanban IPTV
- **Novo Contato:** Lead que solicitou informações ou teste via WhatsApp ou Instagram.
- **Teste Gerado (2h/4h):** Contato que recebeu credenciais temporárias para validação de canais.
- **Aguardando Pagamento:** Contato cujo teste expirou e recebeu link/código PIX dinâmico.
- **Ativo / Renovado:** Cliente pagante com assinatura ativa e vencimento registrado.
- **Expirado:** Assinatura vencida aguardando régua de recuperação amigável.

## 2. Automação de Testes Rápidos
- Geração com 1 clique diretamente no painel lateral do chat (`CRMSidePanel`).
- Envio das credenciais com simulação de digitação humana (delay de 8s–15s).
- Mensagem padronizada contendo:
  - Usuário e Senha
  - Link de Download do **Play Max** para Smart TV e Android
  - Instruções de login e servidor DNS seguro
  - Cronômetro de expiração (2h ou 4h)

## 3. Cobrança e Renovação via Pay Hub (PIX Dinâmico)
- Geração instantânea de chave PIX Copia e Cola com QR Code pelo **Pay Hub**.
- Webhook de baixa automática: assim que o cliente paga, o status no DeskMax CRM muda para `Ativo / Renovado` e as credenciais são reativadas no **Omni Gestor**.
