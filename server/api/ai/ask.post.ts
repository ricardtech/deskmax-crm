import { defineEventHandler, readBody, createError } from 'h3';
import { generateAIResponse } from '~~/server/utils/ai';

export default defineEventHandler(async (event) => {
  const body = await readBody(event);
  if (!body.message || !body.message.trim()) {
    throw createError({ statusCode: 400, statusMessage: 'Mensagem não informada' });
  }

  const aiRes = await generateAIResponse({
    userMessage: body.message,
    contactName: body.contactName,
    conversationHistory: body.history,
  });

  return {
    success: true,
    response: aiRes,
  };
});
