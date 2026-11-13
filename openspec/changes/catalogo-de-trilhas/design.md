# Design

## Context

O esqueleto da issue 01 já está no repositório: `content/lessons/*.md` com frontmatter `id`/`title`, `contentruntime.Load` + `GetLesson`, `GET /api/v1/lessons/{id}`, SPA sem router que na home pede `primeira-licao`. Não há specs principais arquivadas; os contratos vigentes estão em `openspec/changes/esqueleto-web-local-primeira-licao/`. Motivação: `proposal.md`. Requisitos: deltas `content-package`, `content-runtime`, `local-web-app`.

Restrições que moldam o desenho:

- Content Runtime continua o único leitor do pacote; o React não parseia YAML/Markdown editorial.
- A issue 01 já reservou o índice do catálogo para esta change, **sem invalidar** os `.md` atuais.
- SQLite, progresso, quizzes e metadados na UI ficam nas issues seguintes.
- O fallback SPA do Go já devolve `index.html` para paths desconhecidos — rotas de catálogo no cliente não exigem mudança de servidor além da API nova.

## Goals / Non-Goals

**Goals:**

- Introduzir um índice versionado da árvore trilha → curso → módulo → lição ao lado dos arquivos de lição.
- Expor essa árvore na seam Go e num `GET` HTTP, com títulos de lição no catálogo e corpo só via `GetLesson`.
- Trocar a home da SPA por navegação hierárquica, com duas lições de fumaça para exploração livre.
- Manter `GetLesson` e o arquivo `primeira-licao.md` sem migração.

**Non-Goals:**

- Recarregar o pacote sem reiniciar o processo.
- Indicadores de progresso, trava de sequência, “próxima lição”, SQLite.
- Trilhas reais de Introdução / História / Sacramentos (issue 09).
- Nested REST (`/trails/{id}/courses/{id}`): um documento de catálogo basta neste volume.
- E2E de browser (ainda adiado na stack).

## Decisions

### 1. Um `content/catalog.yaml` como índice; lições continuam em `content/lessons/*.md`

```yaml
trails:
  - id: esboco
    title: Esboço do aplicativo
    courses:
      - id: primeiros-passos
        title: Primeiros passos
        modules:
          - id: bem-vindo
            title: Bem-vindo
            lessons:
              - primeira-licao
              - explorar-o-catalogo
```

O índice declara ids e títulos de trilha/curso/módulo e **só ids** de lição. Título e corpo da lição vêm do Markdown, para não duplicar a fonte da verdade.

Fixture pedagógica (sem doutrina): duas lições no mesmo módulo, em ordem fixa, para o teste de ordem e para abrir a segunda sem a primeira. Uma segunda trilha mínima (um curso, um módulo, podendo reusar a mesma forma) deixa a home listar mais de um caminho. Não usar os nomes das trilhas do MVP (issue 09).

`Load` passa a exigir `catalog.yaml`. Referência a id de lição inexistente, id vazio ou título vazio de nó falham de forma distinguível (`ErrInvalidCatalog` ou equivalente). Ids de trilha/curso/módulo repetidos no arquivo também falham. Lição órfã (arquivo sem entrada no catálogo) permanece `GetLesson`-ável; não entra na navegação.

**Alternativas:** diretórios aninhados (`content/trails/.../lessons/`) — moveria `primeira-licao.md`. Frontmatter `trail`/`course`/`module` em cada lição — a árvore fica implícita e a ordem das trilhas espalhada. Um YAML por trilha — cedo para duas entradas de fumaça.

### 2. Seam: `GetCatalog` devolve a árvore já resolvida

Pacote `backend/internal/contentruntime`:

- `GetCatalog() (Catalog, error)` — trilhas em ordem do YAML; em cada lição, `{ID, Title}` preenchidos a partir do mapa de lições.
- `GetLesson(id)` inalterado (`Lesson{ID, Title, BodyMarkdown}`).
- Testes da seam chamam `GetCatalog` / `GetLesson` contra fixture em disco (`content/` e `testdata/` / temp), **não** chi nem React.

Handlers HTTP só adaptam. `GET /api/v1/catalog` → 200 com o documento da árvore. Sem 404 de catálogo vazio: pacote inválido nem sobe. `GET /api/v1/lessons/{id}` permanece.

OpenAPI em `openapi/openapi.yaml` é a fonte; regenerar tipos Go (`oapi-codegen`). Na web, gerar tipos com `openapi-typescript` (adiado na issue 01) e manter `fetch` + TanStack Query; Orval continua fora — só dois GETs.

**Alternativas:** vários endpoints por nível (overhead, a UI precisaria N round-trips). Embutir `bodyMarkdown` no catálogo (payload inútil na listagem).

### 3. Rotas aninhadas no React Router; lição ainda por id

```text
/                                              lista de trilhas
/trilhas/:trailId                              cursos da trilha
/trilhas/:trailId/cursos/:courseId             módulos
/trilhas/:trailId/cursos/:courseId/modulos/:moduleId
/trilhas/:trailId/cursos/:courseId/modulos/:moduleId/licoes/:lessonId
```

Um `GET /api/v1/catalog` alimenta as telas de lista (Query). A tela de lição reusa `GET /api/v1/lessons/{id}` e `LessonArticle`. Cabeçalho liga à home. Id desconhecido na árvore → estado “não encontrado” na UI; id de lição ausente na API → 404 já existente.

Não há trava: qualquer lição listada é um link. Completar / XP não existem.

**Alternativas:** `/licoes/:id` plano (perde o contexto da trilha na URL). Manter a home na lição fixture (quebra o spec de catálogo).

### 4. UI no mínimo da stack já escolhida

`react-router` na SPA. Listas com os componentes shadcn já usados (card/links), tipografia do header atual. Sem Redux, sem indicadores de progresso, sem Vitest obrigatório nesta change (a stack põe o teste principal no Go).

## Risks / Trade-offs

- **[Home deixa de abrir a lição fixture]** → Comportamento intencional; `primeira-licao` segue acessível pelo catálogo. README menciona a home como lista de trilhas.
- **[Catálogo inteiro num GET]** → Adequado ao volume do MVP (~30–50 lições na issue 09). Se crescer, a issue futura pode fatiar; não antecipar cache.
- **[Load agora exige `catalog.yaml`]** → Testes de temp dir que só tinham `lessons/` precisam de um índice mínimo. Mitigação: helper de fixture nos testes Go.
- **[Mesma lição em dois módulos]** → Permitido no parser (dois ponteiros, um `GetLesson`); o fixture não usa. Modelo muitos-para-muitos fica para se a issue 09 precisar.

## Migration Plan

Pacote atual: acrescentar `catalog.yaml` e mais um `.md`; não converter `primeira-licao.md`. API só adiciona rota. SPA: quem tinha `/` como lição passa a ver trilhas. Rollback = reverter a change; não há estado SQLite. Runtime continua carregando no start do processo.

## Open Questions

Nenhuma que altere specs, abordagem ou tasks: formato do índice, um GET de catálogo e rotas aninhadas estão fechados. Campos opcionais (descrição da trilha, capa) podem entrar depois sem quebrar ids.
