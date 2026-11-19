# Multi-stage Dockerfile otimizado para DeskMax CRM com Bun e Nuxt 4
FROM oven/bun:latest AS builder
WORKDIR /app

# Instalar dependências com Bun
COPY package.json bun.lock ./
RUN bun install --frozen-lockfile

# Copiar arquivos do projeto
COPY . .

# Build de produção com Bun
ENV NODE_ENV=production
RUN bun run build

# Runtime de Produção ultra-leve
FROM oven/bun:latest AS runner
WORKDIR /app

ENV NODE_ENV=production
ENV PORT=3000
ENV HOST=0.0.0.0

# Copiar bundle compilado pelo Nitro (.output)
COPY --from=builder /app/.output /app/.output
COPY --from=builder /app/package.json /app/package.json

EXPOSE 3000

# Execução nativa com Bun
CMD ["bun", "run", ".output/server/index.mjs"]
