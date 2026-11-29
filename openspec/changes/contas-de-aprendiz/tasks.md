## 1. Banco

- [x] 1.1 Criar `00003_learners.sql` com `learner` (id UUID, e-mail único normalizado, hash da senha, `role` com CHECK e padrão `learner`, `created_at`, `email_verified_at`) e `session` (`token_hash` PK, `learner_id` FK, `created_at`, `last_seen_at`, `expires_at`, `user_agent`). Verificar: `goose up` e `goose down` rodam sem erro num banco de teste.
- [x] 1.2 Recriar as tabelas do aprendiz com `learner_id` e `ON DELETE CASCADE` e as chaves e índices únicos do design. Verificar: teste de schema mostra duas contas com a mesma lição, o mesmo favorito e o mesmo `source_id` de XP, e a exclusão da conta apaga os dados.
- [x] 1.3 Reescrever as queries sqlc de progresso, favoritos, XP e quiz com `learner_id` e criar as de `learner` e `session`. Verificar: `sqlc generate` sem erro e o pacote `db` compila.

## 2. Autenticação (pacote `auth`)

- [x] 2.1 Adicionar `golang.org/x/crypto` e implementar hash e verificação Argon2id com mínimo de 10 caracteres e hash fixo para e-mail inexistente. Verificar: testes de hash correto, senha errada, senha curta e e-mail inexistente.
- [x] 2.2 Implementar `SessionManager` opaco (`Issue`, `Authenticate`, `Revoke`, `RevokeAll`) com validade de 30 dias, renovação só se passou mais de 1 dia e token novo a cada login. Verificar: testes de expirada, revogada, renovada e `RevokeAll` contra Postgres real.
- [x] 2.3 Aceitar o token por cookie `HttpOnly; Secure; SameSite=Lax` e por `Authorization: Bearer`, colocando o `LearnerID` no `context`. Verificar: `httptest` com cookie, com Bearer e com os atributos do cookie.
- [x] 2.4 Implementar a checagem de `Origin` nos métodos que alteram estado. Verificar: `httptest` com `Origin` estranha recusada e com `Origin` própria aceita.
- [x] 2.5 Implementar a interface `Limiter` em memória por IP e por e-mail, com IP vindo de proxy confiável configurável. Verificar: testes de limite estourado (429), janela que reabre e `X-Forwarded-For` ignorado fora da lista.

## 3. Content Runtime

- [x] 3.1 Criar o tipo `LearnerID` e passar `ctx` e `LearnerID` a `CompleteLesson`, `RecordActivity`, `Progress`, favoritos, XP e tentativas de quiz, removendo os `context.Background()` internos. Verificar: `go build ./...` passa.
- [x] 3.2 Fazer `SubmitQuizAttempt` corrigir sempre e gravar só com aprendiz, devolvendo `Saved`. Verificar: teste sem aprendiz corrige, devolve `saved: false` e não grava tentativa, XP nem conclusão.
- [x] 3.3 Adaptar os testes existentes do runtime com um helper de conta de teste e acrescentar o teste de isolamento: duas contas concluem a mesma lição, cada uma vê só o próprio progresso, XP e favoritos. Verificar: `go test ./backend/...` verde.

## 4. API e contrato

- [x] 4.1 Atualizar `openapi/openapi.yaml` com o esquema `cookieAuth`, as rotas `auth/register`, `login`, `logout` e `me`, `saved` na tentativa, `role` e os erros `auth_required`, `forbidden` e 429, e regenerar os tipos Go e web. Verificar: a geração roda sem diff pendente.
- [x] 4.2 Implementar os handlers de auth. Verificar: `httptest` de cadastro, e-mail duplicado, login, mensagem igual para e-mail inexistente e senha errada, logout invalidando o cookie e `me`.
- [x] 4.3 Proteger as rotas do aprendiz com 401 `auth_required` e deixar a leitura de conteúdo e o envio de quiz públicos. Verificar: `httptest` cobre cada rota sem sessão, sessão expirada e sessão revogada.
- [x] 4.4 Ligar o limitador ao login, ao cadastro e ao envio de quiz. Verificar: `httptest` devolve 429 ao exceder o limite.

## 5. Papel de administrador (issue 10)

- [x] 5.1 Garantir que o cadastro público sempre cria `learner`, ignorando qualquer `role` enviado, e que `me` devolve `role`. Verificar: teste de cadastro com `role: admin` no corpo resulta em `learner`.
- [x] 5.2 Implementar o middleware `requireAdmin`, lendo o papel do banco a cada requisição (401 sem sessão, 403 para `learner`). Verificar: `httptest` com sem sessão, learner, admin e um admin rebaixado entre duas requisições.
- [x] 5.3 Implementar `admin promote` e `admin demote` com transação e trava das linhas de admin, recusando o último admin. Verificar: teste do último admin e teste com dois `demote` concorrentes.

## 6. Comandos do servidor

- [x] 6.1 Adicionar os subcomandos `admin` e `import-sqlite` ao despachante de `cmd/server` e atualizar o `usage`. Verificar: `server admin --help` e um subcomando desconhecido mostram o uso.
- [x] 6.2 Implementar `import-sqlite --file --email`: criar a conta admin com senha lida sem eco (`golang.org/x/term`), copiar conclusões, última atividade, tentativas e favoritos numa transação e recalcular o XP. Verificar: com um SQLite de exemplo, a conta tem o mesmo progresso e o XP das regras atuais, e uma segunda execução não duplica conclusões nem favoritos.

## 7. SPA

- [x] 7.1 Criar o estado de sessão via `GET /auth/me` e o tratamento único de 401 `auth_required` em `web/src/lib/api.ts`. Verificar: teste unitário limpa o estado ao receber 401.
- [x] 7.2 Criar as telas de cadastro, login e sair e o estado no header. Verificar: testes de componente e navegação manual no navegador de preview.
- [x] 7.3 Mostrar o convite para entrar no lugar de concluir, favoritar e progresso/XP, e a mensagem de "entre para salvar" no resultado do quiz com `saved: false`. Verificar: testes de componente sem sessão e conferência no navegador de preview.

## 8. Fechamento

- [x] 8.1 Rodar a suíte completa (`go test ./...`, testes e build do web) e `openspec validate contas-de-aprendiz --strict`. Verificar: tudo verde.
- [x] 8.2 Atualizar o `README.md` com os comandos `admin` e `import-sqlite` e as variáveis de ambiente novas. Verificar: os comandos documentados rodam como descrito.
