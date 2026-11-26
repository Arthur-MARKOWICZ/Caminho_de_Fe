# Design

## Context

O motivo da troca está em `proposal.md` (Why). O estado atual que define a abordagem:

- `backend/internal/db/open.go` abre o SQLite com `modernc.org/sqlite`, fixa `SetMaxOpenConns(1)` e roda `goose.Up` com o dialeto `sqlite3` a partir de `migrations/` embutido.
- `contentruntime.Load(contentDir, dbPath string)` carrega o pacote e chama `db.Open(dbPath)`. O Runtime usa `*sql.DB` e as `db.Queries` do sqlc (`sql_package: database/sql`), com transações via `BeginTx` em `CompleteLesson` e `SubmitQuizAttempt`.
- Datas são `TEXT` em RFC 3339, gravadas com `time.Now().UTC().Format(time.RFC3339)`. Booleanos são `INTEGER` 0/1, convertidos com `boolToInt` e `== 1`. Ids de tentativa e de XP são `INTEGER AUTOINCREMENT`.
- As queries usam `?`, `INSERT OR IGNORE` e `CAST(... AS INTEGER)`.
- 73 chamadas de `Load` nos testes, quase todas através de `mustLoad`/`loadAt`, criam um SQLite em `t.TempDir()`. `db/open_test.go` testa a evolução v1 → v2 → v3 e o backfill de XP.
- `cmd/server/main.go` lê `-db`/`DB_PATH`. `compose.yaml` e `Dockerfile` montam um volume em `/app/data` para o arquivo SQLite.

## Goals / Non-Goals

**Goals:**
- Trocar o motor do learner store sem mudar o comportamento do Content Runtime nem da API (specs `learner-store` e as demais inalteradas).
- Deixar o schema e a camada de acesso prontos para a issue 01 acrescentar `learner_id` com uma migração nova, sem reescrever esta.
- Manter `go test ./backend/...` como verificação principal, agora contra um Postgres real.

**Non-Goals:**
- Mudar a forma das tabelas além da tradução de tipos. Chaves por conta, `uuid` e novas tabelas ficam para a issue 01.
- Ler o SQLite antigo. Nenhum código desta change abre arquivos SQLite.
- Configurar o banco de produção, backup ou CI (issues 04, 05 e 06).

## Decisions

### 1. `pgx/v5` através de `database/sql` (`pgx/v5/stdlib`)

O driver é registrado como `pgx` em `database/sql`. O sqlc continua com `sql_package: database/sql`.

- **Por quê:** o Runtime, as transações (`BeginTx`/`WithTx`) e o goose (que exige `*sql.DB`) ficam como estão. A mudança se limita a `db.Open`, às queries e às conversões de tipo.
- **Alternativa considerada:** `pgxpool` com `sql_package: pgx/v5`. É mais rápido e idiomático, mas obriga a trocar todos os tipos de transação do Runtime por `pgx.Tx` e a montar um `*sql.DB` à parte só para o goose. O ganho de desempenho não importa nesta escala. A troca pode ser feita depois sem mudar specs.
- **Pool:** o próprio pool do `database/sql`, com `SetMaxOpenConns(maxConns)`, `SetMaxIdleConns(min(maxConns, 2))` e `SetConnMaxIdleTime(5 min)`. `maxConns` vem de `-db-max-conns`/`DB_MAX_CONNS`, com padrão 5.

### 2. Configuração: `-database-url`/`DATABASE_URL` e `-db-max-conns`/`DB_MAX_CONNS`

- A flag tem precedência sobre a variável, como `-content`/`CONTENT_DIR` hoje.
- Não há valor padrão para a URL. Embutir uma URL de desenvolvimento esconderia uma produção mal configurada. Sem URL, o servidor encerra com "DATABASE_URL não definida" (spec `learner-store`).
- `db.Open(ctx, cfg)` faz `Ping` com timeout de 5 s antes das migrações. Os erros saem com a URL **redigida** (sem a senha), usando `pgconn`/`url.URL.Redacted()`.
- `contentruntime.Load(contentDir string, store db.Config)` recebe `db.Config{URL string; MaxConns int}` no lugar de `dbPath`. Ninguém fora de `db` sabe qual é o driver.

### 3. Uma migração inicial consolidada `00001_initial.sql`

As três migrações SQLite são apagadas e substituídas por uma só. Num banco novo não há histórico a preservar, e o goose num banco vazio aplica a v1 do zero.

| SQLite | Postgres |
|---|---|
| `TEXT` de data (`completed_at`, `updated_at`, `submitted_at`, `added_at`, `created_at`) | `timestamptz NOT NULL` |
| `INTEGER ... CHECK (x IN (0,1))` (`passed`, `is_correct`) | `boolean NOT NULL` |
| `INTEGER PRIMARY KEY AUTOINCREMENT` (`quiz_attempt.id`, `xp_event.id`) | `bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY` |
| contagens `INTEGER` (`correct`, `total`, `pass`, `xp`) | `bigint` (mantém `int64` no código gerado) |
| `last_activity.id INTEGER CHECK (id = 1)` | `smallint PRIMARY KEY CHECK (id = 1)` (a issue 01 troca por `learner_id`) |

- As CHECKs de `kind`, `xp > 0` e `(kind = 'lesson') = (attempt_id IS NULL)`, a FK `ON DELETE CASCADE` de `quiz_attempt_answer` e os índices parciais `xp_event_lesson`, `xp_event_attempt` e `xp_event_quiz` são mantidos como estão.
- **Sem backfill:** a spec do content-runtime remove o requisito, e o `import-sqlite` da issue 01 recalcula o XP.
- O bloco Down apaga tudo, em ordem inversa.

### 4. Tradução das queries

- `?` vira `$1…$n`.
- `INSERT OR IGNORE` vira `INSERT ... ON CONFLICT DO NOTHING`, sem alvo, para cobrir os índices únicos parciais. `InsertLessonXP` continua `:execrows`, e 0 linhas quer dizer que a lição já pagou XP.
- `CAST(COALESCE(SUM(xp), 0) AS INTEGER)` vira `COALESCE(SUM(xp), 0)::bigint`, para o sqlc gerar `int64` como hoje.
- `UpsertLastActivity` continua com `ON CONFLICT (id) DO UPDATE SET ... = EXCLUDED....`.
- `InsertQuizAttempt ... RETURNING id` funciona igual no Postgres.

### 5. Datas e booleanos no Runtime

- **Escrita:** conclusões, última atividade, tentativas e XP gravam `time.Time` truncado para o segundo (`time.Now().UTC().Truncate(time.Second)`), o mesmo valor do RFC 3339 de hoje. Favoritos são a exceção: já usavam microssegundos de largura fixa (`favoriteTimeFormat`) para ordenar adições no mesmo segundo, então gravam `Truncate(time.Microsecond)` e são lidos de volta no mesmo formato.
- **Leitura:** as colunas `timestamptz` chegam como `time.Time` e são formatadas com `.UTC().Format(time.RFC3339)` no ponto em que hoje a string é repassada. O contrato da API continua RFC 3339 em UTC.
- **Booleanos:** `boolToInt` e as comparações `== 1` dão lugar a `bool` direto.
- A conversão fica num helper pequeno (`formatTime`) no Runtime, para nenhum handler mudar.

### 6. Testes contra Postgres real com um schema por teste

- O pacote `backend/internal/db/dbtest` expõe `dbtest.Config(t) db.Config`:
  - lê `TEST_DATABASE_URL`;
  - cria um schema `t_<aleatório>`;
  - devolve a URL com `search_path=<schema>`, parâmetro de runtime aceito pelo pgx;
  - registra `DROP SCHEMA ... CASCADE` no `t.Cleanup`.

  As migrações e a tabela de versão do goose ficam dentro desse schema. Os testes podem rodar em paralelo e não se enxergam.
- **Sem `TEST_DATABASE_URL`:** o helper chama `t.Skip` quando `testing.Short()` e `t.Fatal` com a instrução ("suba `docker compose up -d postgres` e exporte `TEST_DATABASE_URL`") nos outros casos. Um `go test` comum nunca "passa" pulando silenciosamente os testes de persistência.
- `mustLoad`/`loadAt` no contentruntime e os helpers equivalentes no httpapi passam a usar `dbtest.Config(t)`.
  - Os testes que hoje reabrem o mesmo arquivo para provar "sobrevive a reload" reabrem o mesmo `db.Config`, ou seja, o mesmo schema.
  - O que cada teste verifica não muda.
- `db/open_test.go` é reescrito:
  - banco vazio migra e fica com o ledger zerado;
  - abrir duas vezes não altera nada;
  - Down seguido de Up funciona;
  - sem URL ou com banco inacessível, o erro é claro e não mostra a senha.

  Os testes de v1 → v3 e de backfill saem junto com o requisito.
- **Alternativa considerada:** testcontainers-go, que sobe o Postgres sozinho a partir do teste. Foi descartada por trazer uma dependência pesada e exigir o socket do Docker em todo `go test`. O mesmo `TEST_DATABASE_URL` vai servir para o serviço Postgres do CI (issue 06).

### 7. Docker e compose

- O `compose.yaml` ganha o serviço `postgres`:
  - `postgres:17-alpine`;
  - volume `pgdata`;
  - `healthcheck` com `pg_isready`;
  - porta publicada só em `127.0.0.1:${CAMINHOS_PG_PORT:-5433}`, para os testes e o `go run` local;
  - credenciais de desenvolvimento por variáveis com padrão (`POSTGRES_USER=caminhos` etc.), nunca usadas em produção.
- O `app` ganha `depends_on: postgres: condition: service_healthy` e `DATABASE_URL` apontando para `postgres:5432`. O volume `progresso` sai.
- O `Dockerfile` remove o diretório `/app/data`, o `VOLUME` e o `DB_PATH`. A imagem continua distroless e sem CGO, porque o pgx é Go puro.

## Risks / Trade-offs

- **[Risco] `go test` passa a falhar sem Postgres.** → É intencional (decisão 6). A mensagem do helper explica o que fazer, e o README traz o comando. `-short` permite rodar os testes que não precisam de banco.
- **[Risco] Os valores `timestamptz` têm precisão de microssegundos, e algum teste pode comparar strings.** → Truncar para o segundo na escrita garante que o valor formatado na leitura seja igual ao escrito.
- **[Risco] `ON CONFLICT DO NOTHING` sem alvo engole qualquer violação de unicidade, não só a esperada.** → É o mesmo comportamento do `INSERT OR IGNORE` atual. Os testes de idempotência (concluir duas vezes, favoritar duas vezes) continuam valendo como rede.
- **[Risco] Vazamento da senha nos logs de erro.** → A URL é redigida em todos os erros de `db.Open`, e há um teste para isso (spec `learner-store`).
- **[Trade-off] Desenvolver passa a exigir um serviço externo**, contra a ideia original de um binário com SQLite (`stack_tecnologica.md`). → A decisão já foi tomada no SPEC de produção. O compose reduz o custo a um comando, e qualquer Postgres nativo também serve.
- **[Trade-off] As migrações SQLite antigas são apagadas.** → Elas continuam no histórico do Git. O banco SQLite do autor fica intocado no disco até a importação da issue 01.

## Migration Plan

1. Aplicar a change numa branch. `docker compose up -d postgres`, exportar `TEST_DATABASE_URL`, rodar `go test ./backend/...` e os testes do Vitest (que não mudam).
2. Rodar localmente com `DATABASE_URL=... go run ./backend/cmd/server` e com `docker compose up --build`, e fazer o smoke test manual: lição → quiz → favoritar → reiniciar → progresso mantido.
3. Ainda não há produção, então não há rollback de dados. Para voltar atrás, reverter o merge: o arquivo SQLite local continua no lugar e é lido de novo pela versão anterior.
4. O progresso real do autor fica no SQLite até a issue 01 entregar o `import-sqlite`. Nesse meio tempo, o servidor local começa com um progresso vazio no Postgres. Isso é aceitável para desenvolvimento.

## Open Questions

- A versão exata da imagem `postgres` na VPS (17 ou 18) será escolhida na issue 04. O schema não usa nada específico de versão, então a escolha não afeta esta change.
