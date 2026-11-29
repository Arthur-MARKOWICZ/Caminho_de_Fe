## Why

Hoje todo o progresso (conclusões, última atividade, tentativas de quiz, favoritos e XP) é de uma única pessoa, sem dono. Para publicar a primeira versão web, cada visitante precisa de uma conta com e-mail e senha, para entrar em qualquer aparelho e ver o mesmo progresso sem ver nem alterar o de outra pessoa. O autor também precisa de um papel de administrador, para operar a importação e as contas e para proteger as futuras rotas administrativas. Cobre as issues 11 (01, contas de aprendiz) e 10 (01a, papel de administrador), na mesma entrega e branch.

## What Changes

- Contas de aprendiz com e-mail e senha: cadastro, login, logout e `GET /api/v1/auth/me`. Senha com Argon2id, mínimo de 10 caracteres.
- Sessão opaca em cookie `HttpOnly; Secure; SameSite=Lax`, guardada com hash na tabela `session`, também aceita via `Authorization: Bearer`. Fica atrás da interface `SessionManager`, para uma troca futura para JWT.
- Proteção de rotas que alteram estado com checagem de `Origin`, e rate limit em memória no login, no cadastro e no envio de quiz.
- Todo dado do aprendiz passa a pertencer a uma conta (`learner_id`, `ON DELETE CASCADE`, chaves únicas incluindo o aprendiz). O Content Runtime recebe `ctx` e um `LearnerID` explícito.
- **BREAKING**: as rotas do aprendiz (`/progress`, `/lessons/{id}/complete`, `/activity`, `/quizzes/{id}/attempts` GET, `/favorites…`) passam a responder 401 `auth_required` sem sessão. A leitura de conteúdo continua livre.
- **BREAKING**: o envio de quiz continua público, mas só grava com sessão. A resposta ganha `saved`, e sem conta não há tentativa, XP nem histórico.
- Papel `admin` em `learner.role`. O cadastro público sempre cria `learner`. Middleware `requireAdmin` (401 `auth_required`, 403 `forbidden`) lê o papel do banco a cada requisição.
- Comandos de servidor: `import-sqlite --file --email` (cria a conta admin e copia o progresso do SQLite antigo, recalculando o XP) e `admin promote|demote --email` (o último admin não pode ser removido).
- SPA: telas de cadastro, login e sair, estado de sessão no header, tratamento único de 401 e convites para entrar no lugar das ações que exigem conta.

Fora do escopo: telas de administração e CMS (issue 02), recuperação de senha e e-mail transacional (issue 18, que usa `RevokeAll`), verificação de e-mail e JWT.

## Capabilities

### New Capabilities
- `learner-accounts`: cadastro, login, logout, `auth/me`, sessão opaca atrás de `SessionManager`, proteção contra força bruta e checagem de `Origin`, isolamento dos dados por conta, rotas do aprendiz que exigem sessão, e a importação do SQLite antigo.
- `admin-role`: papel `admin` da conta, promoção e rebaixamento pelo servidor, proteção do último admin e o middleware `requireAdmin`.

### Modified Capabilities
- `progress`: conclusões, última atividade e tentativas de quiz pertencem à conta em vez do aparelho.
- `favorites`: favoritos pertencem à conta.
- `gamification`: os eventos de XP pertencem à conta, e a conta nova começa do zero.
- `local-web-app`: telas de conta, estado de sessão e convites para entrar.

## Impact

- **Banco:** nova migração `00003` (`learner`, `session`, `learner_id` em todas as tabelas do aprendiz); queries sqlc reescritas.
- **Backend:** novo pacote `auth` (sessões, senha, rate limit, `Origin`), `contentruntime` com `ctx` e `LearnerID` em todos os métodos de progresso, handlers do `httpapi`, subcomandos em `cmd/server`.
- **Contrato:** `openapi/openapi.yaml` (esquema `cookieAuth`, rotas de auth, `saved`, `role`, erros `auth_required` e `forbidden`) e tipos Go e web regenerados.
- **Web:** `web/src/lib/api.ts` e novas telas e componentes de convite.
- **Dependências:** `golang.org/x/crypto` (Argon2id) e `golang.org/x/term` (senha sem eco no terminal).
- **Operação:** atrás do Caddy o IP real depende de proxy confiável (issue 03).
