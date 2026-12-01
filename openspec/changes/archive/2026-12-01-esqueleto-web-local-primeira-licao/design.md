# Design

## Context

Não há código de aplicação no repositório (`backend/`, `web/`, `content/` e `openapi/` ainda não existem). A stack já está acordada em `stack_tecnologica.md`; esta change só a materializa no recorte da issue 01. Motivação: ver `proposal.md`. Requisitos observáveis: specs `local-web-app`, `content-package` e `content-runtime`.

Restrições que moldam o desenho:

- MVP offline, audiência = autor; um processo local no browser, sem auth.
- Content Runtime vive no Go; o React não parseia o pacote editorial.
- Contrato HTTP via OpenAPI; clientes futuros (Wails, Android) reutilizam o mesmo contrato.
- Schema editorial amplo, catálogo, SQLite e quiz ficam em issues seguintes.

## Goals / Non-Goals

**Goals:**

- Deixar um monorepo que sobe localmente: binário Go servindo API + estáticos da SPA, e modo dev com Vite fazendo proxy da API.
- Isolar o Content Runtime atrás de uma API de lição, testável com fixture em disco.
- Congelar só o subconjunto de pacote necessário para **uma** lição (id, título, corpo Markdown), com parser tolerante a chaves extras de frontmatter.

**Non-Goals:**

- Recarregar conteúdo sem reiniciar o processo.
- Persistência SQLite, migrações goose/sqlc, ou qualquer estado do aprendiz.
- Catálogo (trilhas/cursos/módulos), roteamento rico, quizzes, glossário, timeline, XP.
- Exibir metadados editoriais na UI (issue 07), mesmo que o fixture já possa carregar chaves ignoradas.
- Empacotar desktop (Wails), Docker, CI, ou gerar o cliente TypeScript completo (Orval) nesta change.

## Decisions

### 1. Layout do monorepo e um binário local

```text
backend/          # módulo Go: API, Content Runtime, servir estáticos
web/              # Vite + React + TypeScript
content/          # pacote editorial versionado
openapi/          # contrato OpenAPI (fonte)
README.md         # stack + como abrir no browser
```

O critério de produto offline é `go run` (ou o binário) em `localhost`, servindo `/api/*` e o `web/dist`. Em desenvolvimento, Vite em `5173` com proxy `/api` → Go em `8080`.

**Alternativas:** Next.js (rejeitado na stack); dois processos obrigatórios em “prod local” (rejeitado — o autor precisa de um caminho único sem remoto).

### 2. Pacote: Markdown com frontmatter YAML, um arquivo por lição

```text
content/lessons/primeira-licao.md
```

Campos exigidos neste recorte:

```yaml
---
id: primeira-licao
title: Bem-vindo ao Caminhos da Fé
---
corpo em Markdown
```

O runtime lista `content/lessons/*.md`. Não há manifesto nem árvore trilha→curso→módulo (issue 02 adiciona isso sem invalidar estes arquivos). Chaves YAML desconhecidas são **ignoradas**, para a issue 07 poder acrescentar `natureza`, referências e revisão sem quebrar o parser.

O corpo da fixture é pedagógico de fumaça (boas-vindas / como usar o esboço), não doutrina — evita inventar ensino católico neste ticket.

**Alternativas:** JSON sidecar + `.md`; um `package.yaml` índice. Sidecar duplica id/título; índice é necessário quando existir catálogo, não agora.

### 3. Content Runtime como pacote Go, HTTP só como adaptador

Pacote `backend/internal/contentruntime`:

- Carrega o diretório `content/` (path configurável; default relativo ao cwd).
- Expõe `GetLesson(id) (Lesson, error)` com `Lesson{ID, Title, BodyMarkdown}`.
- Erro sentinela/tipo para lição inexistente (não devolve lição vazia).

Handlers HTTP em `backend/internal/httpapi` traduzem isso para REST. Testes da seam chamam `GetLesson` contra fixture em disco (`content/` ou `testdata/`), **não** chi nem React.

**Alternativas:** runtime no React lendo `/content` estático (quebra o seam e o caminho Wails/Android); embed de `content/` no binário (força rebuild a cada edição editorial).

### 4. Contrato mínimo OpenAPI

`GET /api/v1/lessons/{id}`

- `200`: `{ "id", "title", "bodyMarkdown" }`
- `404`: `{ "error": "lesson_not_found" }` (ou problem-details equivalente, desde que distinguível de 200)

OpenAPI em `openapi/openapi.yaml` é a fonte. Go gera tipos (e, se couber sem inflar o esqueleto, a interface do servidor) com `oapi-codegen`. A SPA consome com `fetch` + tipo TypeScript alinhado ao contrato; Orval/openapi-typescript fica para quando o catálogo crescer.

A SPA, ao abrir `/`, pede a lição fixture `primeira-licao` e renderiza `title` + `bodyMarkdown` com `react-markdown` e sanitização (ex.: `rehype-sanitize`). Sem React Router neste recorte.

**Alternativas:** RPC/Wails bindings como API principal (rejeitado na stack); GraphQL (overhead).

### 5. UI e ferramenta, no mínimo da stack

- `pnpm` em `web/`; Vite, React, TypeScript, Tailwind CSS, shadcn/ui.
- Uma tela: cabeçalho do produto + artigo da lição. TanStack Query para o GET único, para o padrão de dados já nascer certo.
- Sem Redux, sem SSR, sem E2E.

O README na raiz registra: MVP = Go + Vite/React no browser local; comandos para API, build estático e modo dev.

### 6. Sem SQLite nesta change

O Content Runtime lê só arquivos. Introdução de sqlc/goose/SQLite na issue 03, junto com progresso, para não haver banco sem caso de uso.

## Risks / Trade-offs

- **[Schema de pacote ainda incompleto]** → O parser aceita só id/title/body e ignora o resto; issue 02/07 estendem o formato em vez de migrar arquivos.
- **[Dois modos de subida (Vite vs binário)]** → README deixa o binário como caminho canônico; Vite é atalho de UI.
- **[SPA sem tipos gerados do OpenAPI]** → Drift possível entre Go e TS; mitigado por um único endpoint e payload mínimo. Geração TS entra com o catálogo.
- **[Fixture raso vs política editorial]** → Corpo não ensina doutrina; metadados completos ficam para a issue 07.

## Migration Plan

Greenfield: não há sistema anterior. Entrega = código no repo + README para subir em `localhost`. Não há rollback além de não usar o esqueleto. Conteúdo fixture pode ser substituído depois sem mudar a seam `GetLesson`.

## Open Questions

Nenhuma que altere specs, abordagem ou tasks: stack, seam e recorte da issue 01 estão fechados. Formato completo do catálogo, schema SQLite e metadados na UI permanecem nas issues 02, 03 e 07.
