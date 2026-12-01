# SPEC: Primeira versão web em produção — Caminhos da Fé

## Problem Statement

O MVP local está completo (issues 01–09 de `arquitetura-mvp-offline`): catálogo, lições, quiz, progresso, biblioteca, glossário, linha do tempo, metadados editoriais, favoritos/XP e o pacote real de conteúdo (33 lições, ~99 perguntas, 30 termos, 20 eventos, 9 entradas de biblioteca). Testes passam (`go test ./backend/...` e 150 testes no Vitest) e o build da SPA funciona.

Mas o sistema foi desenhado para **um único aprendiz numa máquina local**. Publicá-lo como está, numa URL pública, quebra em pontos concretos:

1. **Sem contas e progresso global.** As tabelas `lesson_completion`, `last_activity` (linha única `id = 1`), tentativas, favoritos e `xp_event` não têm dono. Todo visitante veria e alteraria o mesmo progresso, XP e favoritos, e não há como levar o progresso para outro aparelho.
2. **Servidor não endurecido.** `http.ListenAndServe` sem timeouts (slowloris), sem limite de corpo de requisição, sem cabeçalhos de segurança, sem `Cache-Control` nos assets com hash, sem health check, sem shutdown gracioso, sem log de acesso.
3. **Sem infraestrutura de deploy.** Não há remote Git, CI, configuração de proxy/HTTPS, domínio, nem banco de produção com backup.
4. **Revisão editorial pendente (não é “tudo draft”).** O pacote já tem status editorial derivado `published` (tema + datas + ≥1 referência), mas `responsavelEditorial` está vazio. Falta revisão humana e accountability; a política pública de rascunhos permanece status quo (CMS via `published_version_id`).
5. **Sem páginas institucionais.** Não há política de privacidade (LGPD, RNF08), termos, "sobre/política editorial" ou canal para reportar erro de conteúdo.

## Solution

Lançar uma **primeira versão web pública com contas** na VPS Hostinger, reaproveitando o monólito Go + SPA (decisão: opção C, tomada em 2026-11-26):

- O aprendiz cria uma conta com e-mail e senha. A sessão é **opaca** (token aleatório em cookie `HttpOnly`, guardado com hash no banco), atrás de uma interface que permite trocar por JWT + refresh no futuro; é um desvio consciente de `stack_tecnologica.md`. A leitura do conteúdo continua livre. Concluir lição, favoritos, progresso e XP exigem conta; o quiz pode ser respondido sem conta, mas só é gravado com conta.
- Existe um papel `admin` mínimo (a conta do autor), com proteção no backend e comandos de CLI. Telas de administração e CMS ficam para depois do lançamento (issue 02).
- Todo dado do aprendiz passa a ser escopado por `learner_id`.
- O banco do aprendiz passa a ser **PostgreSQL** já nesta versão, também no desenvolvimento (via `docker compose`).
- O processo Go é endurecido para a internet e roda atrás do **Caddy** (HTTPS automático).
- Conteúdo só é considerado "publicado" depois da revisão editorial (skill `editorial`).

## Ordem sugerida

Bloqueadores: 16 → 01 + 01a → 18, e 03 → 04 → 05. As issues 06, 07, 08 e 09 podem andar em paralelo (08 depende de 01).
Pós-lançamento: 02 (admin e CMS) e 10 em diante.

| # | Issue | Tipo |
|---|---|---|
| 16 | Migração do SQLite para PostgreSQL | bloqueador |
| 01 | Contas de aprendiz e dados por conta | bloqueador |
| 01a | Papel de administrador (subissue da 01, mesma entrega) | bloqueador |
| 18 | Recuperação de senha e e-mail transacional | bloqueador |
| 03 | Endurecer o servidor HTTP | bloqueador |
| 04 | Deploy na VPS com Caddy, HTTPS e domínio | bloqueador |
| 05 | Backup e restauração do PostgreSQL | bloqueador |
| 06 | Repositório remoto + CI | bloqueador |
| 07 | Revisão editorial para publicação | bloqueador |
| 08 | Páginas institucionais e LGPD | bloqueador |
| 09 | Resiliência do front (erros e API fora) | bloqueador |
| 02 | Telas de administração, gestão de conteúdo e CMS | pós-lançamento |
| 10 | SEO e compartilhamento | melhoria |
| 11 | Code-splitting do bundle | melhoria |
| 12 | Reportar erro no conteúdo | melhoria |
| 13 | Busca por palavra-chave | melhoria |
| 14 | Conteúdos relacionados | melhoria |
| 15 | Métricas de uso sem rastreamento pessoal | melhoria |
| 17 | Arrumação do repositório | manutenção |

## Implementation Decisions

- **Identidade:** contas com e-mail/senha desde o lançamento. Sem OAuth no primeiro release.
- **Acesso:** leitura livre; concluir, favoritar, progresso e XP exigem login; o quiz sem conta corrige mas não grava (decidido na issue 01).
- **Sessão:** opaca, atrás de `SessionManager`; JWT pode entrar depois sem mudar handlers, Runtime nem SPA (issue 01).
- **Papéis:** `learner` e `admin`; o admin só tem CLI e proteção de backend no lançamento (issue 01a).
- **Banco:** só PostgreSQL, em produção e no desenvolvimento (a confirmar na issue 16). O SQLite sai do caminho principal.
- **Topologia:** binário Go (ou imagem Docker) e PostgreSQL escutando localmente; Caddy na frente com HTTPS. Sem Redis/cache distribuído.
- **Segredos:** `DATABASE_URL` e credenciais de e-mail ficam em variáveis de ambiente, fora do Git.
- **Conteúdo:** continua vindo de `content/` no deploy; publicar conteúdo novo = novo deploy.
- **Contrato:** mudanças de API passam por OpenAPI → oapi-codegen → tipos web (skill `go-api-caminhos`).

## Testing Decisions

- Isolamento entre contas testado na seam do Content Runtime e em `httptest` (duas contas → progressos independentes).
- Fluxos de autenticação (cadastro, login, logout, sessão expirada, revogação, reset de senha) testados em `httptest` contra um Postgres real.
- Endurecimento HTTP testado por `httptest` (cabeçalhos, 413, `/healthz`).
- Smoke test pós-deploy: cadastro → login → lição → quiz → sair → entrar → progresso mantido.

## Out of Scope

- Login social (OAuth) e 2FA.
- Telas de administração e CMS online no lançamento (ficam na issue 02, pós-lançamento); o papel `admin` entra só com CLI e proteção de backend (issue 01a).
- Apps mobile/desktop, IA, comunidade.
- Alta disponibilidade, múltiplas réplicas, CDN.
