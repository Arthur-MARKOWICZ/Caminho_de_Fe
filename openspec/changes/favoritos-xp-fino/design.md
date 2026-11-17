# Design

## Context

Estado atual:
- `contentruntime.Load(contentDir, dbPath)` carrega lições, catálogo, quizzes, biblioteca, glossário e linha do tempo em memória. Abre o SQLite (`modernc.org/sqlite`) via `db.Open`, que aplica as migrações goose embutidas (`00001_learner_progress`, `00002_quiz_attempts`).
- `CompleteLesson` faz um único `INSERT OR IGNORE` em `lesson_completion`, fora de transação.
- `SubmitQuizAttempt` já abre uma transação (`BeginTx` + `queries.WithTx`) para gravar a tentativa, as respostas e a conclusão.
- `Progress()` monta conclusões, última atividade, frações e estados de quiz. O contrato fica em `openapi/openapi.yaml`, com tipos gerados para Go (`types.gen.go`) e TS (`web/src/api/schema.d.ts`).
- Os ids são únicos por tipo, não entre tipos. No glossário, cada termo já tem âncora `id={term.id}`. A SPA já tem `firstLessonLocation` para achar o primeiro caminho de uma lição no catálogo.

Motivação: `proposal.md`. Requisitos: os deltas `favorites`, `gamification`, `content-runtime` e `local-web-app`.

Restrições:
- O Content Runtime continua sendo o seam único.
- Catálogo e lição continuam sendo só conteúdo.
- Não há dependências novas.

## Goals / Non-Goals

**Goals:**
- XP determinístico, gravado como ledger append-only na mesma transação da ação.
- O ledger se basta: a regra do quiz não precisa reler as tentativas.
- Bancos em uso ganham o XP histórico uma única vez, na migração.
- O link de cada favorito é resolvido no runtime, contra o pacote atual.

**Non-Goals:**
- Recalcular o XP quando as regras mudarem. Regras novas valem só para ações novas.
- Um endpoint próprio de gamificação. O XP vai junto com o progresso.
- Guardar no favorito o título ou o caminho da época.

## Decisions

### 1. Schema v3: `favorite` e `xp_event`

```sql
-- 00003_favorites_xp.sql
CREATE TABLE favorite (
    kind     TEXT NOT NULL CHECK (kind IN ('lesson', 'library', 'glossary', 'timeline')),
    item_id  TEXT NOT NULL,
    added_at TEXT NOT NULL,
    PRIMARY KEY (kind, item_id)
);

CREATE TABLE xp_event (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    kind       TEXT NOT NULL CHECK (kind IN ('lesson', 'quiz')),
    source_id  TEXT NOT NULL,             -- lesson_id ou quiz_id
    attempt_id INTEGER REFERENCES quiz_attempt (id),
    xp         INTEGER NOT NULL CHECK (xp > 0),
    created_at TEXT NOT NULL,
    CHECK ((kind = 'lesson') = (attempt_id IS NULL))
);
CREATE UNIQUE INDEX xp_event_lesson ON xp_event (source_id) WHERE kind = 'lesson';
CREATE UNIQUE INDEX xp_event_attempt ON xp_event (attempt_id) WHERE attempt_id IS NOT NULL;
CREATE INDEX xp_event_quiz ON xp_event (source_id) WHERE kind = 'quiz';
```

Como o schema garante as regras:
- O índice único parcial `xp_event_lesson` garante "+30 uma vez por lição" no banco. A escrita é `INSERT OR IGNORE`, e o número de linhas afetadas diz se houve ganho.
- Só entram linhas com `xp > 0`. Uma tentativa que não melhora a nota não gera linha, e o ledger guarda só ganhos.
- O `added_at` dá a ordem da lista de favoritos (mais novo primeiro). Em empate, o desempate é por `(kind, item_id)`, para a ordem ser estável.

Alternativas consideradas:
- XP derivado, sem tabela: descartado na exploração. O usuário escolheu o ledger.
- Uma linha de 0 XP para cada tentativa: deixaria o histórico de XP mais completo, mas duplicaria o `quiz_attempt`. O próprio `quiz_attempt` já guarda o histórico de tentativas.
- `favorite.kind` sem CHECK: a validação ficaria só no Go. O CHECK custa pouco e protege o arquivo.

### 2. Regra do quiz pelo próprio ledger: soma dos ganhos = melhor nota

Os ganhos de um quiz são as diferenças entre melhores notas sucessivas. Por isso, a soma das linhas `kind='quiz'` de um quiz é exatamente a melhor nota anterior:

```
oldBest = SELECT COALESCE(SUM(xp), 0) FROM xp_event WHERE kind = 'quiz' AND source_id = ?
pct     = (200*correct + total) / (2*total)      -- inteiro; arredonda meio para cima
gain    = max(0, pct - oldBest)                  -- só insere quando gain > 0
```

O Go não lê tentativas antigas nem usa ponto flutuante. O limite de 100 por quiz é consequência direta da regra (`oldBest` ≤ 100). Como a leitura e a escrita acontecem dentro da transação da tentativa, e o SQLite tem um único escritor, a soma não fica desatualizada.

Alternativa considerada: calcular a melhor nota com `MAX` sobre `quiz_attempt`. Funciona, mas acopla a regra de XP à tabela de tentativas. Isso quebra no backfill, quando o ledger e as tentativas são preenchidos em momentos diferentes.

### 3. Seam: escrita atômica e `XPAwarded`

- **`CompleteLesson(id)`:** passa a usar uma transação. A ordem é `InsertLessonCompletion` (OR IGNORE) e depois `InsertLessonXP` (OR IGNORE, +30). O `ErrQuizRequired` e o `ErrNotFound` continuam sendo checados antes de qualquer escrita. A assinatura não muda.
- **`SubmitQuizAttempt`:** dentro da transação que já existe, depois de gravar a tentativa e as respostas:
  1. `oldBest` via `SumQuizXP`, e `InsertQuizXP` se `gain > 0`.
  2. Se aprovado, `InsertLessonCompletion` e `InsertLessonXP`, ambos OR IGNORE.
  3. `AttemptResult.XPAwarded = gain + (30 se o XP da lição foi inserido agora)`.
- **`Progress()`:** ganha `XP {Total, Level, LevelStart, NextLevelAt}`. O total vem de `SELECT COALESCE(SUM(xp), 0) FROM xp_event`. O nível é calculado em Go: `n := 1; for 50*(n+1)*n <= total { n++ }`, com `LevelStart = 50*n*(n-1)` e `NextLevelAt = 50*(n+1)*n`.
- **Favoritos:**
  - `AddFavorite(ctx, kind, id) error`: o tipo precisa ser válido (senão `ErrInvalidFavoriteKind`) e o item precisa existir no pacote carregado para aquele tipo (senão `ErrFavoriteTargetNotFound`). Depois faz um `INSERT OR IGNORE`, e assim um item que já é favorito mantém o `added_at` original.
  - `RemoveFavorite(ctx, kind, id) error`: só valida o tipo e faz o `DELETE`. Não exige que o item exista, para permitir remover favoritos indisponíveis.
  - `ListFavorites(ctx) ([]Favorite, error)`: lê as linhas (mais novas primeiro) e resolve cada uma contra o pacote em memória. Para lições, `Title` vem de `lessons`, e `LessonPath *ActivityPath` vem do primeiro caminho no catálogo, numa busca em profundidade na ordem de `catalog.yaml`. Para biblioteca, glossário e linha do tempo, o título vem do item. Um item ausente fica com `Available=false`, sem título e sem caminho.
  - Uma lição que existe no pacote mas não está no catálogo fica `Available=true` com `LessonPath=nil`. A SPA lista essa lição sem link, como já faz a página "Para revisar".

Alternativas consideradas:
- Resolver os links na SPA a partir do catálogo: seriam duas fontes de verdade para "primeiro caminho", e o teste do seam não cobriria a resolução.
- Gravar o caminho no favorito: descartado na exploração (opção b).

### 4. Backfill na migração goose (SQL, uma vez)

A `00003` cria as tabelas e já preenche o ledger com as mesmas regras:

```sql
INSERT INTO xp_event (kind, source_id, attempt_id, xp, created_at)
SELECT 'lesson', lesson_id, NULL, 30, completed_at FROM lesson_completion;

INSERT INTO xp_event (kind, source_id, attempt_id, xp, created_at)
WITH scored AS (
    SELECT id, quiz_id, submitted_at, (200 * correct + total) / (2 * total) AS pct
    FROM quiz_attempt
), running AS (
    SELECT *, COALESCE(MAX(pct) OVER (
        PARTITION BY quiz_id ORDER BY id
        ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING), 0) AS prev
    FROM scored
)
SELECT 'quiz', quiz_id, id, pct - prev, submitted_at FROM running WHERE pct > prev;
```

Por que esse backfill está correto:
- O "exatamente uma vez" é garantido pela versão do goose.
- Toda conclusão gravada até aqui merece os +30. Isso vale tanto para a conclusão manual quanto para a conclusão por aprovação.
- A window function é específica deste arquivo de migração. Ela roda uma vez e não entra nas queries sqlc de runtime, que continuam portáveis. O SQLite embutido no `modernc.org/sqlite` suporta window functions.

Alternativas consideradas:
- Uma migração em Go: mais código e mais teste para a mesma regra.
- Não fazer backfill: o banco de uso do autor perderia o histórico, e o XP pareceria arbitrário.

### 5. HTTP

| Operação | Sucesso | Erros |
|---|---|---|
| `GET /api/v1/favorites` | 200 `{favorites: [{kind, id, title?, available, addedAt, lessonPath?: ActivityPath}]}` | — |
| `PUT /api/v1/favorites/{kind}/{id}` | 204 | 400 `invalid_favorite_kind`, 404 `favorite_target_not_found` |
| `DELETE /api/v1/favorites/{kind}/{id}` | 204 (também se não era favorito) | 400 `invalid_favorite_kind` |
| `GET /api/v1/progress` | `+ xp: {total, level, levelStart, nextLevelAt}` | — |
| `POST /api/v1/quizzes/{id}/attempts` | `AttemptResult + xpAwarded` | — |

Notas sobre o contrato:
- `kind` é um enum `FavoriteKind` no OpenAPI.
- O PUT e o DELETE seguem a semântica idempotente de recurso.
- `POST /lessons/{id}/complete` continua respondendo 204 sem corpo. Depois dele, a SPA reinvalida o `['progress']`, o que já atualiza o XP.

Alternativa considerada: um `POST /favorites` com corpo. Descartado porque o PUT/DELETE no recurso `(kind, id)` torna a idempotência explícita no contrato.

### 6. UI

- **`FavoriteToggle({kind, id})`:**
  - Lê a query `['favorites']` para saber o estado e alterna com PUT/DELETE.
  - Depois de alternar, invalida `['favorites']`.
  - É um botão de alternância (`<button aria-pressed>`) com ícone de estrela (lucide). O nome do botão é fixo, "Favorito", e o estado fica só no `aria-pressed`, como pede o padrão WAI-ARIA para toggles. Trocar o nome junto com o estado faria o leitor de tela anunciar a mudança duas vezes. Nas listas, como o glossário, uma prop `label` acrescenta o nome do item em `sr-only` ("Favorito: Trilha"), para os botões não ficarem todos com o mesmo nome.
  - Aparece na `LessonPage`, na `LibraryEntryPage` e na `TimelineEventPage` (ao lado do título) e em cada `<dt>` da `GlossaryPage`.
- **`/favoritos` (`FavoritesPage`):**
  - A lista mostra o título, o rótulo do tipo (Lição, Biblioteca, Glossário, Linha do tempo) e o link.
  - Os links são: lição em `lessonPath(...)`, biblioteca em `/biblioteca/:id`, linha do tempo em `/linha-do-tempo/:id` e glossário em `/glossario#id`.
  - Um item indisponível mostra "Indisponível" e o botão "Remover".
  - Quando não há favoritos, a página mostra "Nenhum favorito ainda".
  - O header ganha o link "Favoritos".
- **Rolagem até a âncora:** o React Router não rola até a âncora sozinho. A `GlossaryPage` ganha um efeito que, quando os dados carregam, rola até o `location.hash` e move o foco para lá.
- **Home:** um card mostra "Nível N · X XP", com uma barra de progresso de `levelStart` até `nextLevelAt` e o texto "faltam Y XP para o Nível N+1".
- **`QuizPage`:** o resultado mostra "+X XP" e também mostra "+0 XP", deixando explícito que repetir não rende.
- **Linguagem:** o texto da UI usa só "Nível", "XP" e "Favoritos". Revisar com a skill `editorial` antes de fechar.

Alternativa considerada: uma atualização otimista no toggle. Não é preciso para uma API local, e a invalidação simples basta.

## Risks / Trade-offs

- **[Mudar a regra de XP não reescreve o passado]**
  - Impacto: dois aprendizes (no futuro) com o mesmo histórico podem ter totais diferentes.
  - Mitigação: aceito. É a contrapartida do ledger, escolhida na exploração. Se for preciso, uma migração futura pode recompor o ledger de forma explícita.
- **[Editar o número de perguntas de um quiz muda o percentual possível]**
  - Impacto: a nota de uma tentativa nova é calculada sobre o total novo, mas o `oldBest` vem do ledger. O teto continua 100.
  - Mitigação: nada a fazer. A regra continua coerente.
- **[O backfill depende de window functions no SQLite]**
  - Impacto: uma versão antiga de SQLite falharia no `goose up`.
  - Mitigação: o driver é embutido (`modernc`), com versão fixada no `go.mod`. O teste de migração roda o backfill num banco v2 com dados.
- **[Favorito de lição fora do catálogo não tem link]**
  - Mitigação: listar como disponível e sem link, como na página "Para revisar".
- **[`CompleteLesson` agora faz duas escritas]**
  - Mitigação: as duas ficam numa única transação.

## Migration Plan

- O goose aplica a `00003` no start: cria `favorite` e `xp_event` e faz o backfill a partir de `lesson_completion` e `quiz_attempt`. Num banco novo, o backfill não insere nada.
- O rollback é o Down da `00003` (drop dos índices e das duas tabelas) mais a reversão do código. As conclusões e as tentativas não são tocadas.
