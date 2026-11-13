# Design

## Context

O catálogo da issue 02 está no repositório: `content/catalog.yaml` + `content/lessons/*.md`, `contentruntime.Load` + `GetCatalog` / `GetLesson`, `GET /api/v1/catalog` e `GET /api/v1/lessons/{id}`, SPA com React Router. `Load` só lê arquivos; `go.mod` não tem SQLite. `explorar-o-catalogo` aparece em duas trilhas. Não há specs principais arquivadas; contratos vigentes nas changes `esqueleto-web-local-primeira-licao` e `catalogo-de-trilhas`. Motivação: `proposal.md`. Requisitos: deltas `progress`, `content-runtime`, `local-web-app`.

Restrições que moldam o desenho:

- Content Runtime continua o seam único; HTTP e React não falam com o SQLite.
- Stack: sqlc + goose + SQLite; sem cache.
- Catálogo e lição permanecem documentos de conteúdo (issue 02).
- Exploração livre permanece: progresso não trava ordem nem inventa “próxima lição”.

## Goals / Non-Goals

**Goals:**

- Abrir SQLite no start, migrar com goose, e persistir conclusões + última atividade.
- Estender a seam com completar, gravar atividade e ler progresso (conclusões, frações, last activity).
- Expor isso em três operações HTTP novas, sem alterar o shape de catálogo/lição.
- UI: botão concluir, PUT ao abrir, Continuar na home, fração nos cards, check na lição.

**Non-Goals:**

- Recarregar o pacote editorial sem reiniciar o processo.
- Desmarcar conclusão, trava de sequência, próxima lição, enriquecer `GET /catalog`.
- Quiz, favoritos, XP, `user_id` multi-aprendiz, documentação formal SQLite→Postgres.
- E2E de browser (ainda adiado na stack).

## Decisions

### 1. `Load(contentDir, dbPath)`; sqlc + goose + `modernc.org/sqlite`

`Load` passa a receber o caminho do arquivo SQLite, abre o banco, aplica migrações embarcadas e devolve o runtime. Flag `-db` no `cmd/server` (default `data/caminho-de-fe.sqlite`, relativo ao cwd, como `-content`). Testes usam arquivo em `t.TempDir()`. `Close` no runtime para o teste de reload abrir outra instância no mesmo arquivo.

sqlc gera queries em `backend/internal/db`; goose vive nas migrações ao lado. `contentruntime` é o único chamador — HTTP não importa `db`. Driver **pure Go** (`modernc.org/sqlite`) para `go run` e o binário único não exigirem CGO.

**Alternativas:** `mattn/go-sqlite3` (CGO, pior no MVP local). Injetar `*sql.DB` de fora (HTTP passaria a montar persistência). Banco em memória só nos testes (não provaria o arquivo que o reload reabre).

### 2. Duas tabelas; conclusão por `lesson_id`; atividade por path

```sql
lesson_completion (
  lesson_id    TEXT PRIMARY KEY,
  completed_at TEXT NOT NULL
);

last_activity (
  id         INTEGER PRIMARY KEY CHECK (id = 1),
  trail_id   TEXT NOT NULL,
  course_id  TEXT NOT NULL,
  module_id  TEXT NOT NULL,
  lesson_id  TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
```

Concluir: `INSERT` idempotente no `lesson_id` se a lição existe no pacote (`GetLesson`); não toca `last_activity`. Lição órfã (arquivo sem entrada no catálogo) pode ser concluída; não entra nas frações.

Gravar atividade: upsert da linha `id = 1` só se `isLessonListed` na árvore carregada; senão erro distinguível e a linha anterior permanece.

Sem `user_id`: um aprendiz local. Issue 04/08 acrescentam tabelas (`quiz_attempt`, favoritos, XP), não colunas nestas duas.

**Alternativas:** conclusão por path (a mesma lição ficaria feita numa trilha e aberta na outra). Completar atualizar last activity (quebra “concluir A sem reabrir, resume continua em B”). Tabela `users` agora (overhead sem auth).

### 3. Seam: `CompleteLesson`, `RecordActivity`, `Progress`; catálogo intacto

Pacote `backend/internal/contentruntime`:

- `CompleteLesson(id) error` — `ErrNotFound` se o id não está no pacote.
- `RecordActivity(trailID, courseID, moduleID, lessonID) error` — erro distinguível se o path não lista a lição (`ErrInvalidActivity` ou equivalente).
- `Progress() (Progress, error)` — `CompletedLessonIDs`, `LastActivity *ActivityPath`, e árvore de `{ID, Completed, Total}` por trilha/curso/módulo, lições **únicas** na subárvore.

`GetCatalog` / `GetLesson` não ganham campos de progresso. Testes da seam: temp SQLite, completar ou gravar, `Close`, `Load` de novo no mesmo path; fixture do repo para `explorar-o-catalogo` → esboço 1/2 e navegação 1/1. Não chi, não React.

Frações calculadas no Go a partir do catálogo em memória + set de conclusões (não SQL agregado no catálogo, que não está no banco).

**Alternativas:** misturar progresso em `GetCatalog` (quebra o contrato da issue 02 e o teste de conteúdo). Pacote `progress` separado chamado pelo HTTP (dois seams; o spec pede um).

### 4. HTTP: recurso próprio; mutações 204

OpenAPI (fonte; regenerar tipos Go e `web/src/api/schema.d.ts`):

- `GET /api/v1/progress` → 200 `{ completedLessonIds, lastActivity | null, trails: [{ id, completed, total, courses: [...] }] }`
- `POST /api/v1/lessons/{id}/complete` → 204; 404 `{ error: lesson_not_found }` (reusa o código da lição)
- `PUT /api/v1/activity` body `{ trailId, courseId, moduleId, lessonId }` → 204; 404 `{ error: activity_path_not_found }`

SPA invalida a query de progresso depois do POST/PUT. `GET /catalog` e `GET /lessons/{id}` inalterados.

**Alternativas:** devolver `Progress` no 200 das mutações (acopla cliente). Nested REST por trilha. Um GET catálogo enriquecido.

### 5. UI: botão na lição, PUT no open, Continuar na home, fração no card

`LessonPage`, quando o path está na árvore: `PUT /activity` (abrir não conclui) e um botão que `POST .../complete`. `LessonArticle` permanece só título/corpo.

`HomePage`: se `lastActivity` não é null, card **Continuar** com `lessonPath(...)` **acima** da lista; sem `Navigate`. Sem last activity, o card não renderiza.

`CatalogList` ganha fração opcional (`completed/total`) nos cards de trilha/curso/módulo e marca na lição quando o id está em `completedLessonIds`. TanStack Query em `GET /progress` ao lado do catálogo já existente. React não lê `content/` nem o arquivo SQLite.

**Alternativas:** redirect na home (quebra “home mostra trilhas”). Completar ao visitar (barateia o indicador). Cliente calcula frações só com a lista de ids (duplicaria a regra de unicidade; o spec põe as frações na seam).

## Risks / Trade-offs

- **[`Load` muda de assinatura]** → Só `main` e testes chamam hoje; atualizar os dois. Mitigação: helper de teste que abre SQLite temporário.
- **[Arquivo SQLite no cwd]** → Fora do Git (`data/*.sqlite*` no gitignore). Mitigação: README documenta `-db`; default sob `data/`.
- **[Last activity órfã se o catálogo mudar]** → Continuar pode cair em “não encontrado”. Aceito neste recorte; o volume fixture é estável. Não apagar a linha automaticamente.
- **[WAL / arquivo lock no reload do teste]** → `Close` antes do segundo `Load`; driver modernc no mesmo processo.
- **[Dois fetches na UI (catálogo + progresso)]** → Volume do MVP cabe; evita misturar conteúdo e aprendiz no contrato.

## Migration Plan

Greenfield de persistência: nenhum estado de aprendiz a migrar. Entrega = schema v1 + flag `-db`. Rollback = reverter a change e apagar o arquivo SQLite; o pacote em `content/` não é tocado. Issue 04/08 só adicionam migrações goose novas.

## Open Questions

Nenhuma que altere specs, abordagem ou tasks: chaves, contrato HTTP separado, goose/sqlc e o recorte de UI estão fechados. Nome do driver Postgres na fase online permanece fora.
