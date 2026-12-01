# Proposal

## Why

O servidor já está endurecido e o código vive no GitHub, mas ainda não há CI que barre regressões e o site não está no ar. Sem pipeline e sem deploy na VPS com HTTPS, a primeira versão pública não fecha. Cobre as issues GitHub #22 (04 — Deploy na VPS com Caddy, HTTPS e domínio) e #24 (06 — Repositório remoto + CI).

## What Changes

- Workflow de CI no GitHub Actions: `go test ./backend/...`, `go vet`, lint/test/build da SPA, verificação de artefatos gerados (`pnpm generate:api` e `sqlc generate` sem diff), build da imagem Docker e validação do pacote `content/` via seed/runtime.
- Workflow de **deploy** no GitHub Actions (arquivo separado do CI): dispara por `workflow_dispatch` e em push à `main` após CI verde; constrói/entrega a imagem à VPS, aplica o compose de produção e falha se `/healthz` no host público ficar unhealthy. Sem auto-deploy a partir de pull requests.
- Dependabot (ou Renovate) para Go, npm e imagens base.
- Status da issue 06 atualizado: o repositório remoto **já existe** (`Arthur-MARKOWICZ/Caminho_de_Fe`); o trabalho restante é CI, deploy automatizado e política de dependências.
- Site público em `https://caminho-de-fe.arthurmlopes.systems` na VPS Hostinger KVM 2 compartilhada (`103.199.187.185`), atrás do Caddy com HTTPS automático, HSTS e compressão.
- App e PostgreSQL só em loopback (ou rede Docker interna); processo gerenciado com limites de recurso; segredos fora do Git (na VPS e como secrets/vars do GitHub Actions para o deploy).
- DNS A do subdomain apontando para a VPS; firewall só 22/80/443; usuário sem privilégios para o app.
- `docs/deploy.md` com procedimento manual e via Actions, secrets necessários (só nomes), rollback, logs e dados; smoke pós-deploy (inclui `/healthz` e fluxo cadastro → progresso).

Fora do escopo: backup/restauração do Postgres (issue 05 / #23), recuperação de senha/e-mail (18), páginas LGPD (08), SEO (10), CDN, múltiplas réplicas, domínio apex novo.

## Capabilities

### New Capabilities
- `continuous-integration`: pipeline de verificação em todo push/PR — testes, lint, build, artefatos gerados em dia, imagem Docker e consistência do pacote de conteúdo.
- `production-deploy`: publicação do monólito Go+SPA na VPS atrás do Caddy, com host HTTPS definido, bind local, Postgres dedicado, segredos, workflow de deploy no GitHub Actions, documentação operacional e smoke de aceitação.

### Modified Capabilities
- (nenhuma — specs de conteúdo, progresso, contas e admin não mudam; só operação e qualidade de entrega.)

## Impact

- **Repo:** `.github/workflows/ci.yml`, `.github/workflows/deploy.yml`, Dependabot; `compose.prod.yaml` / snippet Caddy versionados como referência.
- **Docs:** `docs/deploy.md`; scratch das issues 04 e 06; README se precisar apontar CI/deploy.
- **Infra Hostinger:** DNS em `arthurmlopes.systems`; Caddy na VPS compartilhada (convive com `gastos`, `rotina`, `controle-de-horas`); Postgres e app locais à máquina.
- **App:** sem mudança de contrato OpenAPI; reusa `/healthz`, `ADDR` e imagem `Dockerfile` já existentes.
- **Segurança:** cookies/sessão sob HTTPS; `DATABASE_URL` e demais segredos só em env na VPS.
