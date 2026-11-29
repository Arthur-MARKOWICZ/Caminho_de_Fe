# 01: Contas de aprendiz e dados por conta

**What to build:** O visitante cria uma conta com e-mail e senha, entra em qualquer aparelho e encontra o mesmo progresso. Todo dado do aprendiz (conclusões, última atividade, tentativas de quiz, favoritos e XP) pertence a uma conta, e uma conta nunca vê nem altera os dados de outra.

**Blocked by:** 16 — Migração do SQLite para PostgreSQL

**Subissue (mesma entrega/branch):** 01a — Papel de administrador

**Status:** ready-for-agent

**Decisão tomada:** contas desde a primeira versão pública (opção C). O identificador anônimo por cookie e o armazenamento no navegador foram descartados.

## Decisões (explore de 2026-11-26)

- **Acesso:** a leitura é livre, sem login (catálogo, lições, biblioteca, glossário e linha do tempo). Concluir lição, favoritar, ver progresso/XP e ver o histórico de tentativas exigem conta. Sem conta, a SPA mostra um convite para entrar no lugar do botão.
- **Quiz sem conta:** o visitante responde e vê a correção, mas nada é gravado (sem tentativa, sem XP, sem histórico). A resposta indica `saved: false` e a SPA mostra "entre para salvar seu progresso e ganhar XP". Não há fusão posterior: ao criar a conta, o progresso começa a partir dali.
- **Sessão opaca, não JWT (desvio consciente de `stack_tecnologica.md`):** token aleatório de 32 bytes em cookie, guardado com hash (SHA-256) na tabela `session`. Revogação imediata, sem rota de refresh nem renovação silenciosa na SPA.
- **Troca futura para JWT facilitada:** todo o mecanismo fica atrás de uma interface `SessionManager` (`Issue`, `Authenticate`, `Revoke`, `RevokeAll`). Handlers e Content Runtime só enxergam um `LearnerID` vindo do `context`; nada fora do pacote `auth` lê cookie ou tabela `session`. O contrato não cita o nome do cookie, e `POST /auth/refresh` entra só se/quando o JWT vier, como rota nova.
- **Dados atuais do autor:** a issue 16 só cria o schema, sem copiar dados. Esta issue entrega um único comando que importa o SQLite antigo direto para uma conta, que já nasce com papel `admin` (ver 01a).

## Tarefas

### Banco
- [ ] Tabela `learner` (id UUID, e-mail único normalizado, hash da senha, `created_at`, `email_verified_at`; a coluna `role` vem da 01a)
- [ ] Tabela `session` (`token_hash` PK, `learner_id` FK, `created_at`, `last_seen_at`, `expires_at`, `user_agent` opcional)
- [ ] `learner_id` FK com `ON DELETE CASCADE` em todas as tabelas do aprendiz, e chaves/índices únicos incluindo o aprendiz:
  - `lesson_completion` PK `(learner_id, lesson_id)`
  - `favorite` PK `(learner_id, kind, item_id)`
  - `xp_event` único por `(learner_id, source_id)` para lição
  - `last_activity` PK `learner_id` (sai o `id = 1`)
  - `quiz_attempt` com índice `(learner_id, quiz_id, id)`

### Autenticação
- [ ] Senha com Argon2id (ou bcrypt custo ≥ 12), mínimo de 10 caracteres, sem limite artificial de composição
- [ ] `POST /api/v1/auth/register`, `POST /api/v1/auth/login`, `POST /api/v1/auth/logout` e `GET /api/v1/auth/me`
- [ ] `SessionManager` com implementação opaca: validade de 30 dias renovada com o uso (`last_seen_at`/`expires_at` só atualizados se a última renovação tiver mais de 1 dia), token novo a cada login (evita fixação), logout apaga a sessão, `RevokeAll(learnerID)` pronto para a troca de senha (issue 18)
- [ ] `Authenticate` aceita o cookie e também `Authorization: Bearer <token>` (prepara o app Android)
- [ ] Cookie `HttpOnly; Secure; SameSite=Lax` (nada em `localStorage`), com checagem de `Origin` nas rotas que alteram estado
- [ ] Proteção contra força bruta: rate limit em memória por IP e por e-mail no login e no cadastro, e por IP no envio de quiz (que passou a ser público); mensagem de erro que não revela se o e-mail existe

### Runtime e API
- [ ] O Content Runtime recebe `ctx` e um tipo `LearnerID` explícito em todos os métodos de progresso (fim do `context.Background()` interno em `CompleteLesson`/`RecordActivity`)
- [ ] `SubmitQuizAttempt` corrige sempre e só grava quando há aprendiz
- [ ] Rotas do aprendiz respondem 401 `auth_required` sem sessão válida: `GET /progress`, `POST /lessons/{id}/complete`, `PUT /activity`, `GET /quizzes/{id}/attempts`, `GET|PUT|DELETE /favorites…`
- [ ] OpenAPI documenta o esquema `cookieAuth`, as rotas de auth, `saved` na tentativa e os erros `auth_required`; tipos Go e web regenerados

### SPA
- [ ] Telas de cadastro, login e sair; estado de sessão no header via `GET /auth/me`
- [ ] Tratamento único de `401 auth_required` em `web/src/lib/api.ts` (limpa o estado e mostra o convite; é o ponto onde um refresh JWT entraria no futuro)
- [ ] Convites para entrar no lugar de concluir, favoritar, progresso/XP e no resultado do quiz sem conta

### Dados do autor
- [ ] Comando `import-sqlite --file <caminhos.db> --email <e-mail>`: cria a conta (papel `admin`, senha definida no terminal) se não existir e copia conclusões, última atividade, tentativas e favoritos do SQLite antigo para ela, recalculando o XP pelas regras atuais

### Testes
- [ ] Content Runtime e `httptest` contra Postgres real: duas contas concluem lições diferentes **e a mesma lição**, e cada uma vê só o próprio progresso, XP e favoritos (a segunda conta também ganha XP)
- [ ] Quiz sem sessão corrige, responde `saved: false` e não grava nada
- [ ] Sessão expirada ou revogada responde 401; logout invalida o cookie; login gera token diferente
- [ ] Rota que altera estado com `Origin` estranha é recusada
- [ ] `import-sqlite` com um SQLite de exemplo gera o mesmo progresso e XP na conta
