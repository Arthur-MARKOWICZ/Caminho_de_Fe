# Proposal

## Why

A primeira versão web pública (SPEC `producao-web-inicial`) vai ter contas, rodar na VPS e precisar de backup. O SQLite atual, um arquivo local aberto com uma conexão só (`SetMaxOpenConns(1)`), não serve para isso. A issue 16 troca o banco do aprendiz por PostgreSQL antes da issue 01 (contas). Assim o schema por conta já nasce em Postgres e não é escrito duas vezes.

## What Changes

- **Só PostgreSQL**, em produção e no desenvolvimento. O SQLite (`modernc.org/sqlite`) sai do caminho principal. Manter os dois bancos dobraria as queries do sqlc e as migrações do goose.
- **Driver e pool:** `pgx/v5`, usado através de `database/sql`, com o pool limitado por configuração para caber numa VPS compartilhada.
- **Migrações goose consolidadas:** as três migrações SQLite (`00001`–`00003`) dão lugar a uma única `00001_initial.sql` para Postgres, com `timestamptz`, `boolean`, `bigint GENERATED ALWAYS AS IDENTITY`, as mesmas CHECKs e os mesmos índices parciais.
- **Sem backfill de XP:** a migração `00003` preenchia o ledger a partir de dados antigos. Num banco Postgres novo não há dados antigos, então esse passo sai. Os dados do autor em SQLite serão importados pelo comando `import-sqlite` da issue 01, que recalcula o XP. **Esta change não copia dados.**
- **sqlc** com engine `postgresql`. As queries são ajustadas: `?` vira `$n`, `INSERT OR IGNORE` vira `ON CONFLICT DO NOTHING` e `CAST(... AS INTEGER)` vira `::bigint`. O código gerado fica em dia.
- **BREAKING (operação):** a flag `-db` e a variável `DB_PATH` são substituídas por `-database-url` e `DATABASE_URL`, com o máximo de conexões em `DB_MAX_CONNS`. Sem uma URL válida e um banco acessível, o servidor não sobe.
- **Docker:** `compose.yaml` ganha o serviço `postgres` com volume e health check, e o `app` passa a depender dele. A imagem perde o diretório `/app/data`.
- **Testes de integração contra um Postgres real** (`TEST_DATABASE_URL`). Cada teste roda num schema próprio, e os testes atuais do Content Runtime e do `httptest` são reaproveitados sem mudar o que verificam.
- **README** atualizado: modo canônico, Docker e como rodar os testes.
- **A API HTTP não muda.** Contrato, payloads, formatos de data (RFC 3339 em UTC) e códigos de erro continuam iguais.

Fora deste recorte:
- Contas, `learner_id` e a importação do SQLite antigo (issue 01).
- Backup e restauração (issue 05), CI (issue 06) e deploy (issue 04).

## Capabilities

### New Capabilities
- `learner-store`: onde e como o progresso do aprendiz é guardado. Cobre o PostgreSQL configurado por URL, a aplicação das migrações na partida, a recusa em subir sem banco acessível e o isolamento entre o conteúdo editorial e o banco do aprendiz.

### Modified Capabilities
- `content-runtime`: sai o requisito "Progress recorded before XP existed is credited once". O backfill de stores SQLite anteriores ao XP deixa de existir; a transferência dos dados antigos passa a ser do comando de importação da issue 01.

## Impact

- **Código:**
  - `backend/internal/db/`: `open.go`, `migrations/`, `queries/`, código gerado, `open_test.go`.
  - `backend/internal/contentruntime/`: a assinatura de `Load`, a conversão de datas e booleanos e os helpers de teste.
  - Os helpers de teste de `backend/internal/httpapi/`.
  - `backend/cmd/server/main.go`.
- **Dependências:** entra `github.com/jackc/pgx/v5` e sai `modernc.org/sqlite`. O sqlc continua na v1.28.0.
- **Operação:** desenvolver e testar passa a exigir um PostgreSQL acessível, seja pelo `docker compose up -d postgres` ou por uma instalação nativa. Isso é um desvio do `stack_tecnologica.md` (SQLite no MVP), já decidido no SPEC de produção.
- **Specs:** `progress`, `favorites` e `gamification` continuam dizendo "neste aparelho" e "local learner store". O comportamento observável não muda para o aprendiz único de hoje. Esse texto será revisto pela issue 01, quando os dados passam a ser por conta.
