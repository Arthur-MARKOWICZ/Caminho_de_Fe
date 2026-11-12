# Tasks

## 1. Pacote de conteúdo fixture

- [x] 1.1 Criar `content/lessons/primeira-licao.md` com frontmatter YAML `id: primeira-licao`, `title` não vazio e corpo Markdown de boas-vindas (sem ensinar doutrina), e verificar no arquivo que os três campos estão presentes e versionados.

## 2. Content Runtime

- [x] 2.1 Criar o módulo Go em `backend/` e o pacote `internal/contentruntime` que carrega `*.md` com frontmatter (id, title, corpo; chaves YAML extras ignoradas) de um diretório configurável, e verificar com `go test ./internal/contentruntime` que a fixture `primeira-licao` fica visível na seam (`ID`, `Title`, `BodyMarkdown`).
- [x] 2.2 Fazer `GetLesson` de identificador inexistente retornar erro distinguível (não uma lição vazia) e verificar com `go test ./internal/contentruntime` o caso `unknown-lesson`.

## 3. Contrato HTTP

- [x] 3.1 Escrever `openapi/openapi.yaml` com `GET /api/v1/lessons/{id}` (`200` com `id`, `title`, `bodyMarkdown`; `404` distinguível, ex. `lesson_not_found`) e verificar que esses dois casos estão descritos no arquivo.
- [x] 3.2 Implementar `cmd/server` + chi adaptando `GetLesson` à rota (tipos gerados com oapi-codegen se couber no esqueleto) e verificar `GET /api/v1/lessons/primeira-licao` → 200 com os três campos e `GET /api/v1/lessons/unknown-lesson` → 404.

## 4. SPA local

- [x] 4.1 Inicializar `web/` com pnpm, Vite, React, TypeScript, Tailwind CSS e shadcn/ui, e verificar que `pnpm install` e `pnpm build` concluem nesse diretório.
- [x] 4.2 Na rota `/`, buscar `primeira-licao` via TanStack Query, renderizar título e corpo com `react-markdown` sanitizado, e verificar que `pnpm build` passa e que `web/` não lê arquivos do pacote `content/` (só a API).

## 5. Binário local e registro da stack

- [x] 5.1 Fazer o processo Go servir `web/dist` além da API, com path de `content/` configurável (default relativo ao cwd), e verificar que um único processo em `localhost` entrega a SPA e o `GET` da lição.
- [x] 5.2 Escrever `README.md` na raiz registrando a stack do MVP (Go + Vite/React, browser local, sem backend remoto) e os comandos de modo canônico (build + `go run`) e de dev (Vite com proxy `/api`), e verificar que os comandos documentados correspondem aos alvos do repo.

## 6. Integração

- [x] 6.1 Abrir o app no navegador a partir do processo local e verificar que o título e o corpo da lição fixture aparecem como texto legível, sem depender de servidor remoto.

## Workflow follow-up

- Aplicar a change com `/openspec-apply-change` depois da revisão dos artefatos.
- Arquivar a change depois que a implementação for aceita.
