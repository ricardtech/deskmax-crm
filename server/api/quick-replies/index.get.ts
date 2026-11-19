import { defineEventHandler } from 'h3';

export interface QuickReply {
  id: string;
  shortcut: string; // ex: "/ola", "/pix", "/suporte"
  title: string;
  message: string;
}

export default defineEventHandler(async () => {
  // Respostas rápidas pré-configuradas para ganho imediato de produtividade do atendente
  const replies: QuickReply[] = [
    {
      id: 'qr-1',
      shortcut: '/ola',
      title: 'Saudação Padrão',
      message: 'Olá! Sou atendente da DeskMax. Como posso te ajudar hoje?',
    },
    {
      id: 'qr-2',
      shortcut: '/pix',
      title: 'Chave PIX e Pagamento',
      message: 'Nossa chave PIX oficial é o CNPJ ou e-mail cadastrado. Por favor, envie o comprovante por aqui assim que efetuar!',
    },
    {
      id: 'qr-3',
      shortcut: '/horario',
      title: 'Horário de Atendimento',
      message: 'Nosso expediente é de segunda a sexta-feira, das 08h às 18h. Se precisar de algo fora desse horário, deixe sua mensagem que responderemos no próximo turno!',
    },
    {
      id: 'qr-4',
      shortcut: '/suporte',
      title: 'Solicitação de Dados de Suporte',
      message: 'Para agilizar seu suporte, por favor informe seu e-mail de cadastro e envie um print ou descrição detalhada do que ocorreu.',
    },
    {
      id: 'qr-5',
      shortcut: '/encerrar',
      title: 'Encerramento de Atendimento',
      message: 'Foi um prazer te atender! Caso precise de mais alguma informação, basta nos chamar novamente. Tenha um excelente dia!',
    },
  ];

  return {
    success: true,
    quickReplies: replies,
  };
});
