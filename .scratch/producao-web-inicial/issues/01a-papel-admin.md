# 01a: Papel de administrador

**What to build:** Uma conta pode ter o papel `admin`. A primeira conta, a do autor, criada pelo `import-sqlite`, já nasce admin. O admin pode cuidar da importação e da administração das contas pelos comandos do servidor, e o backend tem uma proteção pronta para as futuras rotas de administração.

**Parent:** 01 — Contas de aprendiz e dados por conta (mesma entrega e mesma branch)

**Blocked by:** 01 (tabela `learner` e `SessionManager`)

**Status:** concluída (change OpenSpec `admin-e-cms`)

**Escopo mínimo:** só o papel, a proteção e a CLI. Telas de administração, gestão de conteúdo e CMS ficam na issue 02.

- [x] Coluna `learner.role` com `CHECK (role IN ('learner', 'admin'))` e padrão `learner`; o cadastro público sempre cria `learner`
- [x] `import-sqlite --file --email` (da issue 01) cria a conta com papel `admin`
- [x] Comandos de CLI no servidor: `admin promote --email` e `admin demote --email`; o `demote` recusa remover o último admin
- [x] Middleware `requireAdmin` sobre o `LearnerID` do `context`: sem sessão responde 401 `auth_required`; com sessão sem papel admin responde 403 `forbidden`
- [x] O papel é lido do banco a cada requisição (não fica gravado na sessão nem num futuro JWT), para que um `demote` valha na hora
- [x] `GET /api/v1/auth/me` inclui `role`; OpenAPI documenta `role` e o erro `forbidden`; tipos regenerados
- [x] Testes: o cadastro público nunca gera admin; `requireAdmin` responde 401 e 403 corretamente e deixa passar um admin; `demote` do último admin é recusado; `import-sqlite` gera uma conta admin
