export default defineEventHandler(async (event) => {
  const rawCnpj = getRouterParam(event, 'cnpj') || '';
  const cnpj = rawCnpj.replace(/\D/g, '');

  if (cnpj.length !== 14) {
    throw createError({ statusCode: 400, message: 'CNPJ deve conter 14 dígitos' });
  }

  try {
    const data = await $fetch<{
      razao_social?: string;
      nome_fantasia?: string;
      situacao_cadastral?: string;
      cnae_fiscal_descricao?: string;
      logradouro?: string;
      numero?: string;
      bairro?: string;
      municipio?: string;
      uf?: string;
      cep?: string;
      ddd_telefone_1?: string;
    }>(`https://brasilapi.com.br/api/cnpj/v1/${cnpj}`);

    return {
      cnpj,
      razaoSocial: data.razao_social || '',
      nomeFantasia: data.nome_fantasia || data.razao_social || '',
      situacao: data.situacao_cadastral || 'ATIVA',
      atividadePrincipal: data.cnae_fiscal_descricao || '',
      endereco: {
        logradouro: data.logradouro || '',
        numero: data.numero || '',
        bairro: data.bairro || '',
        cidade: data.municipio || '',
        estado: data.uf || '',
        cep: data.cep || '',
      },
      telefone: data.ddd_telefone_1 || '',
    };
  } catch (error) {
    throw createError({ statusCode: 502, message: 'Falha ao consultar CNPJ na base oficial' });
  }
});
