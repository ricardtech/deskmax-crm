export default defineEventHandler(async (event) => {
  const rawCep = getRouterParam(event, 'cep') || '';
  const cep = rawCep.replace(/\D/g, '');

  if (cep.length !== 8) {
    throw createError({ statusCode: 400, message: 'CEP deve conter 8 dígitos' });
  }

  try {
    const data = await $fetch<{
      cep: string;
      logradouro: string;
      bairro: string;
      localidade: string;
      uf: string;
      erro?: boolean;
    }>(`https://viacep.com.br/ws/${cep}/json/`);

    if (data.erro) {
      throw createError({ statusCode: 404, message: 'CEP não encontrado' });
    }

    return {
      cep: data.cep,
      logradouro: data.logradouro,
      bairro: data.bairro,
      cidade: data.localidade,
      estado: data.uf,
    };
  } catch (error) {
    throw createError({ statusCode: 502, message: 'Falha ao consultar serviço de CEP' });
  }
});
