# Tasks

## 1. Postgres de desenvolvimento e helper de testes

- [x] 1.1 Adicionar ao `compose.yaml` o serviço `postgres` (design §7):
  - `postgres:17-alpine` com volume `pgdata`;
  - `healthcheck` com `pg_isready`;
  - porta publicada só em `127.0.0.1:${CAMINHOS_PG_PORT:-5433}`;
  - credenciais de desenvolvimento por variáveis com padrão.

  Verificar que `docker compose up -d postgres` fica `healthy` e que `psql "postgres://caminhos:...@127.0.0.1:5433/caminhos" -c 'select 1'` responde.
- [x] 1.2 Adicionar `github.com/jackc/pgx/v5` ao `backend/go.mod`. Verificar que `go mod tidy` e `go build ./backend/...` passam.
- [x] 1.3 Criar `backend/internal/db/dbtest` com `Config(t) db.Config` (design §6):
  - lê `TEST_DATABASE_URL`;
  - cria um schema `t_<aleatório>` e devolve a URL com `search_path`;
  - apaga o schema no `t.Cleanup`;
  - sem a variável, pula com `-short` e falha com a instrução nos outros casos.

  Verificar com um teste do próprio pacote:
  - dois `Config(t)` dão schemas diferentes;
  - o schema some depois do teste;
  - sem a variável e sem `-short`, a mensagem cita `docker compose up -d postgres`.

## 2. Learner store em PostgreSQL

Os passos 2.1 a 2.5 só compilam juntos. A verificação de cada um vale ao final do grupo, mas cada passo deve deixar o seu pedaço pronto.

- [x] 2.1 Substituir `migrations/00001`–`00003` por `00001_initial.sql` para Postgres, com a tradução de tipos, CHECKs, FK e índices parciais do design §3, sem backfill e com Down completo. Verificar em `db/open_test.go` que:
  - um banco vazio migra e fica com o ledger zerado;
  - Down seguido de Up funciona;
  - abrir duas vezes não altera nada.
- [x] 2.2 Mudar o `sqlc.yaml` para `engine: postgresql` (mantendo `sql_package: database/sql`) e traduzir `progress.sql`, `quiz.sql` e `favorites_xp.sql` conforme o design §4. Verificar que `go generate ./backend/internal/db` gera o código sem erro e que `InsertLessonXP` continua `:execrows` e devolve 0 na segunda conclusão.
- [x] 2.3 Reescrever `db.Open(ctx, db.Config)` com o driver `pgx` (stdlib):
  - pool limitado por `MaxConns` (padrão 5), com `SetMaxIdleConns` e `SetConnMaxIdleTime`;
  - `Ping` com timeout de 5 s;
  - goose com dialeto `postgres`;
  - erros com a URL redigida.

  Remover `modernc.org/sqlite`. Verificar em `db/open_test.go` que:
  - URL vazia dá o erro "DATABASE_URL não definida";
  - um banco inacessível (porta fechada) dá erro sem a senha no texto;
  - `MaxOpenConnections` respeita `MaxConns`.
- [x] 2.4 Adaptar o Content Runtime:
  - `Load(contentDir string, store db.Config)`;
  - escrita com `time.Now().UTC().Truncate(time.Second)`;
  - leitura de `timestamptz` formatada em RFC 3339 UTC por um helper `formatTime`;
  - `bool` direto no lugar de `boolToInt` e `== 1`.

  Verificar com `go build ./backend/...` e com um teste que confere que `completedAt`/`submittedAt` saem como RFC 3339 UTC, sem frações de segundo.
- [x] 2.5 Trocar os helpers de teste (`mustLoad`, `loadAt` e as chamadas diretas de `Load` em `contentruntime` e `httpapi`) para usar `dbtest.Config(t)`. Os testes de "sobrevive a reload" reabrem o mesmo `db.Config`. Verificar com `TEST_DATABASE_URL=... go test ./backend/...`: todos os testes atuais passam sem mudar o que verificam, e os testes de backfill saem junto com o requisito removido.
- [x] 2.6 Adicionar um teste de pool no Runtime: com `MaxConns = 2` e 10 conclusões concorrentes de lições diferentes, todas são gravadas e `Stats().MaxOpenConnections` é 2. Verificar com `go test -race ./backend/internal/contentruntime`.

## 3. Configuração do servidor e imagem Docker

- [x] 3.1 Em `cmd/server/main.go`:
  - trocar `-db`/`DB_PATH` por `-database-url`/`DATABASE_URL` (a flag tem precedência) e `-db-max-conns`/`DB_MAX_CONNS` (padrão 5);
  - encerrar com status ≠ 0 antes de escutar HTTP se faltar a URL ou o banco falhar;
  - logar a URL redigida na partida.

  Verificar manualmente:
  - sem `DATABASE_URL`, o processo sai com a mensagem e código 1;
  - com uma porta fechada, sai sem mostrar a senha;
  - com o Postgres do compose, sobe e `GET /api/v1/progress` responde 200 vazio.
- [x] 3.2 Atualizar o `Dockerfile` (remover `/app/data`, `VOLUME` e `DB_PATH`) e o serviço `app` do `compose.yaml` (`depends_on` com `service_healthy`, `DATABASE_URL` para `postgres:5432`, remover o volume `progresso`). Verificar que `docker compose up --build` sobe os dois serviços e que o progresso continua depois de `docker compose restart app`.

## 4. Documentação

- [x] 4.1 Atualizar o `README.md`:
  - modo canônico com Postgres (`docker compose up -d postgres` + `DATABASE_URL=... go run ./backend/cmd/server`);
  - tabela de flags com `-database-url` e `-db-max-conns` no lugar de `-db`;
  - parágrafo sobre onde fica o progresso;
  - seção de testes com `TEST_DATABASE_URL` e `-short`;
  - Docker com os dois serviços;
  - nota de que o SQLite antigo é importado pela issue 01.

  Verificar seguindo o README do zero, num clone limpo, até ver a home e os testes passarem.

## 5. Verificação integrada

- [x] 5.1 Smoke test ponta a ponta com `docker compose up --build`: abrir uma lição, responder o quiz, favoritar, ver o XP na home, rodar `docker compose restart app` e confirmar que conclusões, tentativas, favoritos e XP continuam iguais. Rodar também `pnpm -C web test` e `pnpm -C web build`, que não devem mudar.

## Workflow follow-up

- Marcar a issue `.scratch/producao-web-inicial/issues/16-migracao-postgresql.md` como concluída.
- Arquivar a change com `/openspec-archive-change` depois da revisão.
- Seguir para a issue 01 (contas de aprendiz + 01a), que acrescenta `learner_id` com uma migração nova sobre esta.
