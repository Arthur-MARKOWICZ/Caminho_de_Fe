# Proposal

## Why

O app local só abre uma lição hardcoded (`primeira-licao`). Sem a árvore educacional do pacote, o autor não consegue escolher o que estudar nem validar exploração livre — e as issues 03–07 dependem desse catálogo para progresso, biblioteca e metadados.

## What Changes

- Estender o pacote de conteúdo com um índice versionado da hierarquia **trilha → curso → módulo → lição**, sem invalidar os Markdown já existentes em `content/lessons/`.
- Expor o catálogo pelo Content Runtime (seam único) e por um endpoint HTTP novo; `GET /api/v1/lessons/{id}` permanece.
- Trocar a home da SPA por navegação do catálogo: listar trilhas, descer até uma lição e abri-la, em qualquer ordem (sem trava linear).
- Cobrir listagem do catálogo com teste na seam do Content Runtime a partir de fixture.
- Fixture continua pedagógico de fumaça (o volume real das três trilhas do MVP é a issue 09).

Fora deste recorte: SQLite/progresso (issue 03), quizzes (04), biblioteca/glossário (05), timeline (06), metadados editoriais na UI (07), favoritos/XP (08), pacote editorial real (09).

## Capabilities

### New Capabilities

- Nenhuma. O catálogo amplia as capacidades já introduzidas em `esqueleto-web-local-primeira-licao` (ainda não arquivada; `openspec/specs/` está vazio).

### Modified Capabilities

- `content-package`: o pacote passa a declarar a árvore trilha → curso → módulo → lição; arquivos de lição atuais continuam válidos.
- `content-runtime`: além de `GetLesson`, a seam expõe o catálogo carregado da fixture, sem o cliente parsear o pacote.
- `local-web-app`: o browser navega o catálogo e abre qualquer lição a partir dele; a abertura do app não força uma única lição.

## Impact

- Pacote: novo índice YAML ao lado de `content/lessons/*.md`; `primeira-licao.md` permanece e entra na árvore.
- Go: `internal/contentruntime` carrega o índice; `internal/httpapi` + `openapi/openapi.yaml` ganham `GET /api/v1/catalog`.
- SPA: React Router (hoje a home pede só `primeira-licao`); TanStack Query consome o catálogo; o React continua sem ler `content/`.
- Testes: `go test ./backend/internal/contentruntime` cobre fixture → catálogo visível; `GetLesson` existente não regride.
- Dependência nova no front: `react-router`. Geração de tipos TS a partir do OpenAPI (adiada na issue 01) entra aqui.
- SQLite, CMS e conteúdo doutrinário real não entram.
