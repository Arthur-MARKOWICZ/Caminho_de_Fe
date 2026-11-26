# 16: Migração do SQLite para PostgreSQL

**What to build:** Os dados do aprendiz passam a ficar em PostgreSQL, tanto em produção quanto no desenvolvimento, sem mudar o comportamento da API.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

**Decisão a confirmar:** usar **só PostgreSQL** (local via `docker compose`) em vez de manter SQLite e Postgres em paralelo. Manter os dois dobraria as queries do sqlc e as migrações do goose.

- [ ] Driver `pgx` e pool configurado (máx. de conexões compatível com a VPS compartilhada)
- [ ] Migrações goose reescritas para Postgres (tipos `timestamptz`, `uuid`, constraints), com uma versão inicial consolidada
- [ ] `sqlc.yaml` com engine `postgresql` e queries ajustadas; código gerado em dia
- [ ] Configuração por `DATABASE_URL` (substitui `-db`/`DB_PATH`)
- [ ] `compose.yaml` de desenvolvimento com serviço `postgres` e volume
- [ ] Testes de integração contra um Postgres real (testcontainers ou o serviço do CI), reaproveitando os testes atuais do Content Runtime
- [ ] Sem cópia de dados nesta issue: o progresso existente do SQLite local é importado direto para a conta do autor pelo comando `import-sqlite` da issue 01
- [ ] README atualizado (modo canônico, Docker e testes)
