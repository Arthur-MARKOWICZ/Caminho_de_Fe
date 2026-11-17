# Proposal

## Why

O ciclo de aprendizado do MVP já funciona: trilha → lição → quiz → progresso. Duas histórias do SPEC continuam abertas. A 12 pede XP e níveis básicos ligados ao progresso educacional, sem valor espiritual. A 17 pede favoritos locais para voltar a itens importantes. A issue 08 fecha as duas antes do pacote real (issue 09), aproveitando o SQLite das issues 03 e 04, onde conclusões e tentativas já ficam registradas.

## What Changes

- **Favoritos:**
  - O aprendiz favorita e desfavorita lições, entradas da biblioteca, termos do glossário e eventos da linha do tempo.
  - O favorito é identificado por `(tipo, id)` e fica no SQLite deste aparelho.
  - Uma lição favoritada guarda só o id da lição. O link usa o primeiro caminho em que ela aparece no catálogo.
  - Um favorito cujo id saiu do pacote continua gravado e aparece como "indisponível", com um botão para remover.
- **XP em ledger:** cada ganho é uma linha append-only em `xp_event`, gravada na mesma transação da ação que o gerou.
  - Concluir uma lição, por qualquer caminho, dá **+30 XP**, uma vez por lição.
  - Uma tentativa de quiz paga o **ganho sobre a melhor nota anterior**. A nota é `round(100 × acertos / total)`, com meio arredondado para cima (2/3 → 67). Cada quiz rende no máximo 100 XP. Tentativas reprovadas também pagam, e repetir uma nota igual ou menor paga 0.
  - Uma tentativa aprovada também conclui a lição, então o +30 da lição entra na mesma operação. Uma lição com quiz rende até 130 XP.
  - O XP nunca diminui: editar ou remover conteúdo não reescreve o ledger.
- **Nível:** chegar ao nível _n_ exige `50·n·(n−1)` de XP acumulado (N2 = 100, N3 = 300, N4 = 600, N5 = 1000…). O nível é calculado a partir do total do ledger, sem estado próprio.
- **Progresso:** `GET /api/v1/progress` ganha o bloco `xp` (total, nível, limiar do nível atual e do próximo). O resultado de uma tentativa informa o XP ganho naquele envio.
- **SPA:**
  - Um controle de favoritar nas telas de lição, entrada da biblioteca e evento da linha do tempo, e em cada termo do glossário.
  - A página `/favoritos`, com link no header.
  - Na home, o nível e o XP, com quanto falta para o próximo nível.
  - No resultado do quiz, o XP ganho.
  - A UI mostra os níveis só como "Nível N". Não há títulos nem termos religiosos ligados à pontuação.
- **Backfill:** a migração preenche o ledger a partir das conclusões e tentativas que já existem, com as mesmas regras, para o XP não começar zerado num banco em uso.

Fora deste recorte:
- Conquistas/achievements e a tabela `UserAchievement` do modelo conceitual.
- XP por abrir conteúdos, ler a biblioteca, sequências diárias (streaks) ou tempo de estudo.
- Rankings, comparações e qualquer coisa multiusuário.
- Pastas, notas ou ordenação manual de favoritos.
- Ajustar as regras de XP retroativamente (o ledger congela os ganhos).

## Capabilities

### New Capabilities

- `favorites`: o que pode ser favoritado, a identidade `(tipo, id)`, a idempotência de favoritar e desfavoritar, a persistência local, e como fica um favorito cujo item saiu do pacote.
- `gamification`: as regras determinísticas de XP (lição, quiz pelo ganho sobre a melhor nota), o ledger append-only, a curva de níveis e a regra de que a pontuação só reflete progresso educacional, sem valor espiritual.

### Modified Capabilities

- `content-runtime`: o seam passa a expor favoritar, desfavoritar e listar favoritos (com título, link resolvido e disponibilidade). Também grava o XP de forma atômica junto com a conclusão e a tentativa, inclui o XP no progresso e no resultado da tentativa, e preserva tudo isso no reload.
- `local-web-app`: o controle de favoritar nas telas de detalhe e no glossário, a página de favoritos, o nível/XP na home, o XP ganho no resultado do quiz, e a regra de linguagem neutra ("Nível N").

## Impact

- **Go:**
  - Migração goose `00003` com as tabelas `favorite` e `xp_event`, mais o backfill a partir de `lesson_completion` e `quiz_attempt`.
  - Queries sqlc novas.
  - No `contentruntime`: `AddFavorite`, `RemoveFavorite`, `ListFavorites`, o `XP` em `Progress`, e `XPAwarded` em `AttemptResult`. `CompleteLesson` e `SubmitQuizAttempt` passam a gravar no ledger dentro da transação.
- **HTTP (`openapi/openapi.yaml`):**
  - `GET /api/v1/favorites`.
  - `PUT /api/v1/favorites/{kind}/{id}` e `DELETE /api/v1/favorites/{kind}/{id}`.
  - `Progress.xp` e `AttemptResult.xpAwarded`.
  - Os tipos Go e TS são regenerados.
- **SPA:**
  - O componente `FavoriteToggle`, usado em `LessonPage`, `LibraryEntryPage`, `TimelineEventPage` e `GlossaryPage`.
  - A rota `/favoritos` e o link no header.
  - O bloco de nível na `HomePage` e o XP ganho na `QuizPage`.
- **Conteúdo:** nenhum arquivo do pacote muda.
- **Dependências:** nenhuma nova.
- **Testes:**
  - `go test ./backend/internal/contentruntime ./backend/internal/httpapi`.
  - `pnpm --dir web test` e `pnpm --dir web build`.
