# Proposal

## Why

O app já navega o catálogo e abre qualquer lição, mas o aprendiz não tem estado: reload perde o lugar, não há como marcar o que já foi estudado nem ver progresso por trilha. Sem SQLite neste ticket, as issues 04 e 08 não têm onde persistir tentativas, favoritos nem XP.

## What Changes

- Introduzir SQLite local (goose + sqlc) só para estado do aprendiz, separado do pacote editorial em `content/`.
- Expor na seam do Content Runtime: concluir lição por `lesson_id`, gravar última atividade pelo **caminho** do catálogo, e ler conclusões + frações + última atividade.
- Acrescentar contrato HTTP próprio de progresso; `GET /api/v1/catalog` e `GET /api/v1/lessons/{id}` permanecem só conteúdo.
- Na SPA: botão explícito de concluir; ao abrir a lição, gravar o caminho; home lista trilhas **e** um cartão Continuar (sem redirect); fração `concluídas/total` nos cards de trilha/curso/módulo e check na lição concluída.
- Cobrir na seam: concluir → reload → conclusão presente; gravar atividade → reload → last activity retoma o mesmo caminho.

Fora deste recorte: quizzes (issue 04), biblioteca/glossário (05), timeline (06), metadados na UI (07), favoritos/XP (08), pacote editorial real (09), desmarcar conclusão, trava de sequência, “próxima lição”, enriquecer o `GET /catalog`, sync e auth.

## Capabilities

### New Capabilities

- `progress`: estado local do aprendiz — conclusões, última atividade e indicadores agregados — persistido neste aparelho e separado do pacote educacional. Tentativas de quiz e favoritos entram em changes futuras nesta capacidade.

### Modified Capabilities

- `content-runtime`: a seam única passa a expor progresso (completar, gravar atividade, ler progresso) além de catálogo e lição; o cliente não fala com o SQLite.
- `local-web-app`: o browser conclui lição, retoma a última atividade pela home e mostra frações/checks a partir do progresso da seam.

`content-package` não muda: o índice e os Markdown atuais continuam válidos.

## Impact

- Go: goose + sqlc + driver SQLite; `internal/contentruntime` ganha `CompleteLesson`, `RecordActivity` e `Progress`; `internal/httpapi` + `openapi/openapi.yaml` ganham `GET /api/v1/progress`, `POST /api/v1/lessons/{id}/complete` e `PUT /api/v1/activity`.
- Processo: flag `-db` (arquivo gitignorado); migrações no start.
- SPA: TanStack Query no recurso de progresso; botão na tela de lição; Continuar na home; `CatalogList` mostra fração ou check; React continua sem ler `content/` nem o arquivo SQLite.
- Testes: `go test ./backend/internal/contentruntime` cobre concluir/atividade → fechar → reabrir SQLite; handlers HTTP só adaptam.
- Dependências novas no backend: goose, sqlc, driver SQLite. Sem Redis/cache.
- Schema deixa espaço para `quiz_attempt` e XP depois, sem implementá-los.
