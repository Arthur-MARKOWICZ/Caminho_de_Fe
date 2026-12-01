# Design

## Context

Motivação e escopo em `proposal.md`. Estado que define a abordagem:

- `origin/main` já inclui o endurecimento HTTP (`/healthz`, `ADDR` default `127.0.0.1:8080`, timeouts, headers). HSTS ficou de propósito para o Caddy.
- Remoto GitHub `Arthur-MARKOWICZ/Caminho_de_Fe` existe; **não há** `.github/workflows` nem Dependabot.
- `Dockerfile` multi-stage (Node → Go → distroless nonroot) e `compose.yaml` de desenvolvimento (Postgres + app em loopback) já existem; o compose de dev não é o de produção.
- VPS Hostinger KVM 2 (`103.199.187.185`) já hospeda `gastos`, `rotina` e `controle-de-horas` sob `*.arthurmlopes.systems`. Host acordado: `caminho-de-fe.arthurmlopes.systems` (ainda sem registro DNS).
- Testes Go exigem `TEST_DATABASE_URL` contra Postgres real; SPA usa `pnpm --dir web` (lint/test/build); tipos API via `pnpm --dir web generate:api`; sqlc em `backend/sqlc.yaml`.
- Validação de conteúdo: `server content seed` recusa pacote inconsistente; servidor recusa subir sem conteúdo publicado.

## Goals / Non-Goals

**Goals:**
- Fechar o buraco de qualidade (CI) e o buraco de publicação (VPS+Caddy+Actions deploy) numa única change.
- Reusar Dockerfile/`/healthz`/bind local; conviver com os outros sites na mesma máquina.
- Deixar DNS, Caddy, workflow de deploy e smoke executáveis, documentados no repo.

**Non-Goals:**
- Backup offsite (issue 05), e-mail transacional, LGPD pages, SEO.
- Auto-deploy a partir de pull requests.
- Migrar os outros projetos da VPS ou mudar o apex `arthurmlopes.systems`.
- Introduzir Redis/cache distribuído.

## Decisions

### 1. Uma change, duas capabilities, ordem CI → artefatos → deploy workflow → VPS

Tasks seguem: workflow CI + Dependabot; artefatos de produção (`compose.prod.yaml`, snippet Caddy, `docs/deploy.md`); workflow de deploy; DNS + bootstrap na VPS + smoke de aprendiz.

- **Por quê:** CI e o YAML de deploy vivem no repo; o primeiro bootstrap na VPS (env, Caddy site, DNS) ainda precisa de acesso humano/MCP.
- **Alternativa rejeitada:** duas changes — o usuário pediu uma só por simplicidade.

### 2. GitHub Actions CI com Postgres de serviço; Dependabot nativo

Workflow **`ci.yml`** em push/PR:

| Etapa | Como |
|---|---|
| Go vet + test | `services: postgres`, `TEST_DATABASE_URL` |
| SPA | `pnpm --dir web` lint, test, build (Corepack/pnpm alinhado ao Dockerfile) |
| Generated drift | `pnpm generate:api` + `sqlc generate` + `git diff --exit-code` |
| Docker | `docker build` da raiz (sem push obrigatório no CI) |
| Content | Postgres efêmero → `content seed` (falha se inconsistente) |

Dependabot: `gomod` (em `backend/`), `npm` (em `web/`), `docker` (Dockerfile / compose images).

- **Por quê:** Actions já está no GitHub; Dependabot evita outro SaaS.
- **Alternativa:** Renovate — mais poderoso, mais setup; fica para depois se precisar.

### 3. Workflow `deploy.yml` separado do CI

Arquivo `.github/workflows/deploy.yml`:

- Gatilhos: `workflow_dispatch`; push/`workflow_run` na `main` **somente** após CI verde da mesma revisão.
- Não dispara em eventos de pull request.
- Build da imagem de produção; entrega via **GHCR** (push da imagem tagueada pelo SHA/semver leve) **ou** transferência SSH equivalente — preferência GHCR + `docker compose pull` na VPS.
- SSH na VPS (secrets: chave, host, usuário; vars: path do compose) para `compose pull && up -d` (e reload Caddy só se o snippet mudou).
- Smoke obrigatório: `curl -fsS https://caminho-de-fe.arthurmlopes.systems/healthz` — job falha se unhealthy.
- Secrets/vars só no GitHub Settings; nomes documentados em `docs/deploy.md`, nunca valores no Git.

- **Por quê:** “um comando / um botão” de publish sem misturar com o job de teste; registry torna o pull na VPS idempotente.
- **Alternativa:** só `rsync` do contexto e build na VPS — mais carga na KVM 2 compartilhada; rejeitada como caminho principal.
- **Alternativa:** deploy no mesmo YAML do CI — acopla falha de infra ao sinal de qualidade do PR.

### 4. Produção com Compose + Caddy no host (não systemd do binário)

Na VPS: `compose.prod.yaml` (ou overlay) com `app` + `postgres`, `restart: unless-stopped`, `mem_limit`/`cpus`, portas **só** `127.0.0.1:<porta-app>:8080` (app) e Postgres sem publish público. Caddy no host (já esperado para os outros sites) ganha um site block:

```
caminho-de-fe.arthurmlopes.systems {
  encode zstd gzip
  header Strict-Transport-Security "max-age=31536000; includeSubDomains; preload"
  reverse_proxy 127.0.0.1:<porta-app>
}
```

Porta local sugerida: **8088** (fora de 8080 de dev; documentar se outro app já usa).

- **Por quê:** alinha ao Dockerfile distroless, limites fáceis, seed/`SIGHUP` já pensados no compose de dev.
- **Alternativa:** unit systemd + binário no host — menos isolamento, mais drift vs imagem CI.

### 5. DNS só A (IPv4) no subdomain

Criar `caminho-de-fe` tipo A → `103.199.187.185` (TTL alinhado aos outros subdomains). IPv6 AAAA fica opcional depois.

- **Por quê:** os outros apps já usam só A; reduz superfície.
- **Cuidado:** `dns_records_update` com `overwrite` default true — validar com `dns_records_validate` e confirmar com o usuário antes de mutar.

### 6. Segredos e usuário

Arquivo env na VPS (ex. `/etc/caminhos-da-fe/env` ou ao lado do compose) com `chmod` restrito: `DATABASE_URL`, e placeholders para futuros segredos de e-mail. App roda como nonroot na imagem; Postgres com user/db `caminhos` (ou nome dedicado) distintos dos outros projetos. Secrets do **Actions** (SSH, token GHCR se preciso) só no GitHub.

Cookies de sessão já são opacos; em produção o proxy HTTPS habilita `Secure` conforme a config existente de cookie — conferir na apply se o flag/`SameSite` precisa de ajuste explícito para HTTPS (só se o código atual assumir HTTP local).

### 7. Smoke e docs

`docs/deploy.md`: pré-requisitos, bootstrap manual uma vez, como disparar `deploy.yml`, nomes dos secrets/vars, rollback (tag/imagem anterior), logs, volume Postgres. Smoke automático no workflow (`/healthz`) + roteiro manual do fluxo de aprendiz na primeira publicação.

## Risks / Trade-offs

- **[Risk]** Caddy mal configurado derruba ou sombreia outros vhosts → **Mitigação:** site block só no hostname novo; reload com `caddy validate` antes; não tocar nos blocos existentes.
- **[Risk]** `dns_records_update` overwrite apaga registros → **Mitigação:** listar zona, validate, confirmar, atualizar só o nome `caminho-de-fe`.
- **[Risk]** Contenção de memória na KVM 2 com 4 apps → **Mitigação:** `mem_limit` explícito no compose.prod; Postgres shared_buffers conservador.
- **[Risk]** CI lento no `docker build` full → **Mitigação:** cache de layers do Actions; job Docker pode ser `paths`-filter se precisar depois (não no MVP do CI).
- **[Risk]** Seed no CI precisa de Postgres + migrations → **Mitigação:** reusar o mesmo service Postgres do job Go ou job dedicado com `DATABASE_URL`.
- **[Risk]** Chave SSH de deploy comprometida → **Mitigação:** usuário deploy dedicado, chave só no secret, escopo mínimo (compose do projeto); rotacionar se vazar.
- **[Risk]** Deploy na `main` antes do bootstrap da VPS → **Mitigação:** primeiro apply faz DNS/env/Caddy; workflow pode ficar `workflow_dispatch`-only até o bootstrap passar, depois habilitar o gatilho pós-CI.

## Migration Plan

1. CI + `deploy.yml` + artefatos no branch; CI verde.
2. Aplicar DNS A do subdomain; bootstrap env/Postgres/Caddy na VPS.
3. Configurar secrets/vars do Actions; primeiro deploy via `workflow_dispatch`.
4. Smoke `/healthz` (Actions) + fluxo aprendiz (manual).
5. Habilitar deploy automático pós-CI na `main` se desejado.
6. Rollback: redeploy da tag/imagem anterior via workflow ou compose na VPS; DNS permanece.

## Open Questions

- Porta **8088** livre na VPS? Confirmar na apply com um check local na máquina; se ocupada, documentar a porta real em `docs/deploy.md` sem mudar specs.
