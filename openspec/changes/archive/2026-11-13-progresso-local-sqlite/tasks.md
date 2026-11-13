# Tasks

## 1. Persistência

- [x] 1.1 Adicionar `modernc.org/sqlite`, goose, `sqlc.yaml`, a migração v1 (`lesson_completion`, `last_activity`) e as queries sqlc em `backend/internal/db`, e verificar que `sqlc generate` produz o pacote Go e que os arquivos de schema listam as duas tabelas.
- [x] 1.2 Incluir `data/*.sqlite*` (e `-wal`/`-shm`) no `.gitignore` e verificar que essas entradas estão no arquivo.

## 2. Content Runtime

- [x] 2.1 Estender `Load(contentDir, dbPath)` para abrir o SQLite, aplicar goose, expor `Close`, e ajustar os testes existentes de catálogo/lição (e os de `httpapi` que chamam `Load`) para um arquivo temporário, e verificar com `go test ./backend/internal/contentruntime ./backend/internal/httpapi` que GetCatalog/GetLesson continuam passando.
- [x] 2.2 Implementar `CompleteLesson` e verificar com `go test ./backend/internal/contentruntime` que concluir → `Close` → `Load` no mesmo arquivo ainda mostra a lição concluída, que `unknown-lesson` falha de forma distinguível sem gravar, e que a segunda conclusão é idempotente.
- [x] 2.3 Implementar `RecordActivity` e verificar com `go test ./backend/internal/contentruntime` que gravar um path listado → reload → o mesmo path, que um path que não lista a lição falha e não substitui a atividade anterior, e que `CompleteLesson` não altera last activity.
- [x] 2.4 Implementar `Progress` (ids concluídos, last activity, frações por trilha/curso/módulo com lições únicas) e verificar com `go test ./backend/internal/contentruntime` o store vazio (sem atividade nem conclusões), a fixture do repo após concluir `explorar-o-catalogo` (esboço 1/2, navegação 1/1), e que os arquivos em `content/` permanecem inalterados.

## 3. Contrato HTTP

- [x] 3.1 Acrescentar em `openapi/openapi.yaml` `GET /api/v1/progress`, `POST /api/v1/lessons/{id}/complete` e `PUT /api/v1/activity` (204 nas mutações; 404 com `lesson_not_found` / `activity_path_not_found`), e verificar que catálogo e lição não ganharam campos de progresso.
- [x] 3.2 Regenerar tipos Go, adaptar os handlers chi, acrescentar `-db` em `cmd/server`, e verificar `GET /api/v1/progress` vazio → 200 sem last activity, `POST .../complete` → 204 e 404, `PUT /api/v1/activity` → 204 e 404, e `GET /api/v1/catalog` após concluir ainda só com ids/títulos (`go test ./backend/internal/httpapi`).

## 4. SPA

- [x] 4.1 Regenerar `web/src/api/schema.d.ts` e acrescentar fetch de progresso/complete/activity no cliente HTTP, e verificar que o artefato gerado inclui os schemas novos e que `pnpm --dir web build` passa.
- [x] 4.2 Na tela de lição listada, enviar `PUT /api/v1/activity` ao abrir e um controle explícito que envia `POST .../complete` (abrir não conclui), e verificar que `pnpm --dir web build` passa e que `web/` não lê `content/` nem o arquivo SQLite.
- [x] 4.3 Na home, mostrar o card Continuar só quando há last activity (link para o path, sem redirect) e, nas listas, fração `completed/total` em trilha/curso/módulo e marca na lição concluída, e verificar que `pnpm --dir web build` passa.

## 5. Documentação

- [x] 5.1 Atualizar o `README.md` da raiz: flag `-db` e default `data/caminho-de-fe.sqlite`; progresso é recurso HTTP próprio; home lista trilhas e pode mostrar Continuar, e verificar que os comandos de subida documentados continuam os do modo canônico e do Vite.

## 6. Integração

- [x] 6.1 Abrir o app no navegador a partir do processo local, confirmar home sem Continuar e frações 0/n, abrir `explorar-o-catalogo` pela trilha `esboco` (não conclui), voltar à home e ver Continuar para esse path, recarregar a página e ver o mesmo Continuar, concluir a lição e ver check + esboço 1/2 e navegação 1/1, e abrir `primeira-licao` sem ela estar concluída.

## Workflow follow-up

- Aplicar a change com `/openspec-apply-change` depois da revisão dos artefatos.
- Arquivar a change depois que a implementação for aceita.
