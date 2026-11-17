# Tasks

## 1. Persistência: schema v3 e backfill

- [x] 1.1 Adicionar a migração goose `00003_favorites_xp.sql` com:
  - as tabelas `favorite` e `xp_event`, com CHECKs e índices parciais (`xp_event_lesson`, `xp_event_attempt`, `xp_event_quiz`);
  - o backfill a partir de `lesson_completion` e `quiz_attempt` (design §4);
  - o Down com os drops.

  Verificar em `backend/internal/db/open_test.go` estes casos:
  - um banco novo migra até a v3 com o ledger vazio;
  - um banco v2 com 1 lição concluída sem quiz, e tentativas 1/2 reprovada e depois 2/2 aprovada que concluiu a outra lição, chega na v3 com `SUM(xp) = 160` e linhas quiz de 50 e 50;
  - o Down e o Up de novo funcionam.
- [x] 1.2 Adicionar as queries sqlc:
  - `InsertLessonXP` (OR IGNORE, `:execrows`), `SumQuizXP`, `InsertQuizXP` e `SumXP`;
  - `InsertFavorite` (OR IGNORE), `DeleteFavorite` e `ListFavorites` (por `added_at DESC, kind, item_id`).

  Verificar que `sqlc generate` gera o código sem diff inesperado e que `go build ./backend/...` passa.

## 2. Content Runtime: XP

- [x] 2.1 Colocar `CompleteLesson` numa transação, com a conclusão e o `InsertLessonXP` (+30). Verificar com `go test ./backend/internal/contentruntime`:
  - concluir uma lição sem quiz dá 30 XP;
  - concluir de novo não muda o total;
  - `ErrQuizRequired` e `ErrNotFound` não gravam XP.
- [x] 2.2 Em `SubmitQuizAttempt`, calcular `pct = (200c+t)/(2t)` e `gain = max(0, pct − SumQuizXP)`, inserir o XP do quiz e, se aprovado, o XP da lição, tudo na transação que já existe. Preencher `AttemptResult.XPAwarded`. Verificar com `go test`:
  - 2/3 dá nota 67;
  - a sequência 50 → 67 → 100 → 100 paga 50, 17, 33 e 0;
  - uma nota pior paga 0;
  - a primeira tentativa perfeita de um quiz com `pass` padrão reporta 130;
  - um envio inválido não grava XP.
- [x] 2.3 Adicionar `XP {Total, Level, LevelStart, NextLevelAt}` em `Progress()`. Verificar com teste de tabela:
  - os totais 0, 99, 100, 299, 300 e 1000 dão os níveis 1, 1, 2, 2, 3 e 5;
  - 130 dá início do nível em 100 e próximo nível em 300;
  - store vazio dá 0 XP no nível 1, com o próximo em 100.

## 3. Content Runtime: favoritos

- [x] 3.1 Implementar `AddFavorite`, `RemoveFavorite` e `ListFavorites`, com `ErrInvalidFavoriteKind` e `ErrFavoriteTargetNotFound`, a resolução contra o pacote, `LessonPath` pelo primeiro caminho do catálogo e `Available=false` para item ausente. Verificar com `go test` (fixtures em `t.TempDir()`):
  - favoritar duas vezes deixa uma linha;
  - desfavoritar um item que não é favorito é OK;
  - um id desconhecido e um tipo inválido falham sem gravar;
  - o mesmo id em tipos diferentes conta como favoritos distintos;
  - a lista vem do mais novo para o mais antigo;
  - uma lição em duas trilhas resolve para o primeiro caminho;
  - um item removido do pacote antes do reload fica `Available=false` e ainda pode ser removido;
  - favoritar não muda o XP.
- [x] 3.2 Escrever o cenário da issue no seam: fixture → favoritar a lição com quiz → concluir a lição sem quiz → tentativa 1/2 aprovada (`pass: 1`) → tentativa perfeita → `Close` → `Load` no mesmo SQLite. Verificar com `go test` que o favorito continua lá e que o XP é 160 no nível 2.

## 4. Contrato HTTP

- [x] 4.1 Atualizar `openapi/openapi.yaml` com:
  - o enum `FavoriteKind` e os schemas `Favorite` e `FavoriteList`;
  - `GET /api/v1/favorites`;
  - `PUT` e `DELETE /api/v1/favorites/{kind}/{id}`;
  - `Progress.xp` (`XPProgress`);
  - `AttemptResult.xpAwarded`.

  Regenerar `types.gen.go` e `web/src/api/schema.d.ts`. Verificar que os dois artefatos incluem os schemas novos e que `Catalog` e `Lesson` não mudaram.
- [x] 4.2 Adaptar os handlers chi (`handler_favorites.go`). Verificar com `go test ./backend/internal/httpapi`:
  - o PUT dá 204 e é idempotente;
  - um id desconhecido dá 404 `favorite_target_not_found`;
  - um tipo inválido dá 400 `invalid_favorite_kind`;
  - o DELETE dá 204 mesmo quando o item não era favorito;
  - o GET lista com `lessonPath` e `available`;
  - o `/progress` inclui `xp`;
  - o POST da tentativa inclui `xpAwarded`.
- [x] 4.3 Documentar no `README.md` da raiz:
  - as regras de XP (lição +30, quiz pelo ganho sobre a melhor nota, curva de nível);
  - que o ledger não é recalculado quando as regras mudam;
  - os tipos de favorito.

  Verificar que os números do README batem com os testes da seção 2.

## 5. SPA

- [x] 5.1 Acrescentar no `lib/api.ts` as funções `fetchFavorites`, `addFavorite` e `removeFavorite`. Criar o componente `FavoriteToggle` (`aria-pressed`, rótulo `sr-only`, invalida `['favorites']`) e usá-lo em `LessonPage`, `LibraryEntryPage`, `TimelineEventPage` e em cada termo da `GlossaryPage`. Verificar com um teste vitest do toggle (estado e chamadas PUT/DELETE) e com `pnpm --dir web build`.
- [x] 5.2 Criar a rota `/favoritos` com a `FavoritesPage`:
  - rótulo do tipo e link por tipo;
  - lição sem caminho listada sem link;
  - item "Indisponível" com o botão "Remover";
  - texto para quando a lista está vazia.

  Acrescentar o link "Favoritos" no header, e na `GlossaryPage` a rolagem e o foco até o `location.hash` quando os dados carregam. Verificar com testes vitest (lista com os quatro tipos, indisponível removível, vazio) e com `pnpm --dir web build`.
- [x] 5.3 Adicionar o card de nível na `HomePage` ("Nível N · X XP", barra de `levelStart` até `nextLevelAt`, "faltam Y XP para o Nível N+1") e o "+X XP" no resultado da `QuizPage`, incluindo "+0 XP". Revisar o texto com a skill `editorial` (linguagem neutra, sem títulos religiosos). Verificar com testes vitest para o nível 1 com 30 XP (falta 70) e para o +0 XP, e com `pnpm --dir web build`.

## 6. Integração

- [x] 6.1 Subir o app local num SQLite novo e seguir este roteiro:
  1. A home mostra "Nível 1 · 0 XP".
  2. Concluir `explorar-o-catalogo` leva a home para 30 XP.
  3. Fazer o quiz da `primeira-licao` com um erro mostra "+50 XP" no resultado.
  4. Refazer acertando tudo mostra "+80 XP" (50 do quiz + 30 da lição), e a home passa para o Nível 2 com 160 XP.
  5. Refazer de novo mostra "+0 XP".
  6. Favoritar uma lição, uma entrada da biblioteca, um termo e um evento faz os quatro aparecerem em `/favoritos` com os links funcionando, e o termo abre rolado no glossário.
  7. Recarregar a página mantém os favoritos e o XP.
  8. Repetir o roteiro num cópia de um banco v2 com progresso e confirmar que o XP do backfill aparece.

## Workflow follow-up

- Aplicar a change com `/openspec-apply-change` depois da revisão dos artefatos.
- Arquivar a change depois que a implementação for aceita, e marcar a issue 08 como concluída em `.scratch/arquitetura-mvp-offline/issues/`.
