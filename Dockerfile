# Caminhos da Fé — imagem única: binário Go + SPA buildada + pacote de conteúdo.
# O Docker é opcional (ver stack_tecnologica.md); o modo canônico continua sendo
# `go run ./backend/cmd/server`. Esta imagem reproduz esse mesmo processo.

# 1. SPA (React + Vite)
FROM node:24-alpine AS web
RUN corepack enable && corepack prepare pnpm@11.24.0 --activate
WORKDIR /src/web
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
# O build roda `tsc -b`, que lê os tipos gerados em src/api/schema.d.ts (versionados).
RUN pnpm build

# 2. Servidor Go (SQLite em Go puro, sem CGO)
FROM golang:1.26-alpine AS server
WORKDIR /src
COPY go.work ./
COPY backend/go.mod backend/go.sum ./backend/
RUN cd backend && go mod download
COPY backend/ ./backend/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./backend/cmd/server \
    && mkdir -p /out/data

# 3. Runtime mínimo, sem shell, usuário sem privilégios
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=server /out/server /app/server
COPY --from=web /src/web/dist /app/web/dist
COPY content/ /app/content/
# Diretório do SQLite: precisa pertencer ao usuário nonroot para o volume herdar o dono.
COPY --from=server --chown=nonroot:nonroot /out/data /app/data

ENV CONTENT_DIR=/app/content \
    DB_PATH=/app/data/caminho-de-fe.sqlite \
    WEB_DIR=/app/web/dist
EXPOSE 8080
VOLUME ["/app/data"]
ENTRYPOINT ["/app/server"]
# Dentro do container escuta em todas as interfaces; o compose publica só em 127.0.0.1.
CMD ["-addr", "0.0.0.0:8080"]
