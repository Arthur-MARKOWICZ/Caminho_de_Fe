# Tasks

## 1. Pacote de conteúdo

- [x] 1.1 Criar `content/lessons/explorar-o-catalogo.md` com frontmatter `id: explorar-o-catalogo`, `title` não vazio e corpo Markdown de fumaça (sem doutrina), e verificar no arquivo que os três campos estão presentes e que `primeira-licao.md` permanece inalterado.
- [x] 1.2 Criar `content/catalog.yaml` com duas trilhas (`esboco` → `primeira-licao` e `explorar-o-catalogo` no mesmo módulo, nesta ordem; `navegacao` → `explorar-o-catalogo`), cada nó com `id` e `title` não vazios, e verificar no arquivo a hierarquia trilha → curso → módulo → ids de lição sem corpo Markdown duplicado.

## 2. Content Runtime

- [x] 2.1 Estender `Load` para ler `catalog.yaml`, resolver títulos de lição a partir dos Markdown e expor `GetCatalog`, e verificar com `go test ./backend/internal/contentruntime` que a fixture do repo devolve as duas trilhas, cursos, módulos e as lições `primeira-licao` e `explorar-o-catalogo` com `ID` e `Title`.
- [x] 2.2 Cobrir ordem do catálogo com fixture temporária de duas lições e verificar com `go test ./backend/internal/contentruntime` que `GetCatalog` preserva a ordem declarada no YAML.
- [x] 2.3 Fazer `Load` falhar de forma distinguível quando o catálogo aponta para um id de lição inexistente, e verificar com `go test ./backend/internal/contentruntime` o caso `unknown-lesson` no índice (não devolve catálogo de sucesso).
- [x] 2.4 Ajustar testes de temp dir que só tinham `lessons/` para incluir um `catalog.yaml` mínimo, e verificar com `go test ./backend/internal/contentruntime` que `GetLesson` da fixture e o caso de chaves YAML extras continuam passando.

## 3. Contrato HTTP

- [x] 3.1 Acrescentar em `openapi/openapi.yaml` o `GET /api/v1/catalog` (`200` com a árvore `trails[].courses[].modules[].lessons[]` contendo `id` e `title` em cada nó) e verificar que o path e o schema estão descritos no arquivo; `GET /api/v1/lessons/{id}` permanece.
- [x] 3.2 Regenerar tipos Go, adaptar o handler chi a `GetCatalog` e verificar `GET /api/v1/catalog` → 200 com as duas trilhas e os ids das lições, e `GET /api/v1/lessons/primeira-licao` → 200 com os três campos.

## 4. SPA

- [x] 4.1 Adicionar `react-router` e as rotas aninhadas (`/`, `/trilhas/:trailId`, `.../cursos/:courseId`, `.../modulos/:moduleId`, `.../licoes/:lessonId`), e verificar que `pnpm --dir web build` passa.
- [x] 4.2 Na home e nas telas de trilha/curso/módulo, buscar `GET /api/v1/catalog` via TanStack Query e listar os filhos do nível, e verificar que `web/` não lê arquivos de `content/` (só a API) e que `pnpm --dir web build` passa.
- [x] 4.3 Na rota de lição, buscar `GET /api/v1/lessons/{id}` e reusar `LessonArticle`, e verificar que um id ausente na árvore ou na API mostra estado de não encontrado (não um corpo vazio como sucesso).
- [x] 4.4 Gerar tipos TypeScript a partir de `openapi/openapi.yaml` (`openapi-typescript`) e usar esses tipos no cliente HTTP, e verificar que o artefato gerado inclui o schema do catálogo e que `pnpm --dir web build` passa.

## 5. Documentação

- [x] 5.1 Atualizar o `README.md` da raiz: home lista trilhas; pacote inclui `content/catalog.yaml`; o React não lê o filesystem editorial, e verificar que os comandos de subida documentados continuam os do modo canônico e do Vite.

## 6. Integração

- [x] 6.1 Abrir o app no navegador a partir do processo local, confirmar que a home mostra as duas trilhas, navegar `esboco` até `primeira-licao` e abrir `explorar-o-catalogo` sem abrir a primeira, e verificar título e corpo legíveis sem servidor remoto.

## Workflow follow-up

- Aplicar a change com `/openspec-apply-change` depois da revisão dos artefatos.
- Arquivar a change depois que a implementação for aceita.
