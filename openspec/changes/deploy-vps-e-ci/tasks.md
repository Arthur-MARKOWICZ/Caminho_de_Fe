# Tasks

## 1. CI no GitHub Actions

- [x] 1.1 Criar `.github/workflows/ci.yml` disparado em push e pull_request com job Go (`go vet`, `go test ./backend/...`) usando service Postgres e `TEST_DATABASE_URL`; verificar que o workflow valida (actionlint ou push de teste) e que o job Go referencia o service corretamente
- [x] 1.2 No mesmo workflow (ou job dedicado), rodar `pnpm --dir web` install/lint/test/build com Corepack/pnpm alinhado ao Dockerfile; verificar que as três etapas da SPA estão no YAML e usam o lockfile
- [x] 1.3 Adicionar etapa de drift: `pnpm --dir web generate:api` e `sqlc generate` em `backend/` seguidos de `git diff --exit-code`; verificar que a etapa falharia se um arquivo gerado fosse alterado só no working tree (teste local ou comentário de prova no PR de apply)
- [x] 1.4 Adicionar build Docker (`docker build` da raiz, sem push obrigatório) e validação de `content/` (Postgres efêmero + `content seed` que falha se inconsistente); verificar que ambas as etapas existem no workflow e o seed usa `content/`

## 2. Dependabot e scratch da issue 06

- [x] 2.1 Adicionar `.github/dependabot.yml` cobrindo `gomod` (`backend/`), `npm` (`web/`) e `docker` (raiz); verificar que o arquivo lista os três ecossistemas com diretórios corretos
- [x] 2.2 Atualizar `.scratch/producao-web-inicial/issues/06-repositorio-remoto-ci.md` (remoto já existe; checkboxes alinhados ao que o CI e o deploy workflow entregam) e verificar que o status não diz mais que `git remote` está vazio

## 3. Artefatos de produção no repositório

- [x] 3.1 Adicionar `compose.prod.yaml` (app + postgres, `restart: unless-stopped`, limites de memória/CPU, publish só em `127.0.0.1:<porta>:8080`, sem expor Postgres publicamente; imagem referenciável pelo deploy) e verificar com `docker compose -f compose.prod.yaml config` que o arquivo é válido
- [x] 3.2 Versionar snippet Caddy do host `caminho-de-fe.arthurmlopes.systems` (encode zstd/gzip, HSTS, `reverse_proxy` para a porta local documentada, default 8088) e verificar que o arquivo no repo contém o hostname acordado e o header HSTS
- [x] 3.3 Escrever `docs/deploy.md` com bootstrap manual, disparo do workflow de deploy, nomes dos secrets/vars do GitHub (sem valores), DNS, segredos na VPS, rollback, logs, dados e smoke (`/healthz` + fluxo aprendiz); verificar que o doc menciona o host `caminho-de-fe.arthurmlopes.systems`, o `deploy.yml` e os passos de rollback
- [x] 3.4 Conferir cookie/`Secure` (ou flag equivalente) para HTTPS atrás do Caddy; ajustar só se o comportamento atual quebrar sessão em produção; verificar com leitura do código de cookie/sessão ou teste que documenta o resultado
  - Resultado: Secure já é o padrão (`!InsecureCookie`); sem mudança de código. Documentado em `docs/deploy.md` (Sessão/cookies).

## 4. Workflow de deploy

- [x] 4.1 Criar `.github/workflows/deploy.yml` separado do CI, com `workflow_dispatch` e gatilho em `main` só após CI verde (`workflow_run` ou equivalente), sem auto-deploy em pull request; o job constrói a imagem, publica no GHCR (ou entrega equivalente) e aplica na VPS via SSH (`compose pull/up`); verificar que o YAML existe, não lista eventos de PR como gatilho de deploy e documenta/comenta os secrets necessários
- [x] 4.2 No deploy workflow, smoke automático de `/healthz` em `https://caminho-de-fe.arthurmlopes.systems/healthz` falhando o job se unhealthy; verificar que o passo de smoke está no YAML com essa URL
- [x] 4.3 Garantir que `docs/deploy.md` descreve como disparar o workflow, listar nomes dos secrets/vars e o caminho de rollback via redeploy da tag anterior; verificar que a seção existe sem valores secretos

## 5. DNS, VPS e smoke

- [x] 5.1 Criar registro DNS A `caminho-de-fe` → `103.199.187.185` em `arthurmlopes.systems` (validate + confirmação antes do update); verificar com `dns_records_list` que o registro existe
- [x] 5.2 Na VPS: env restrito, Postgres/user dedicados, login GHCR se usado, `compose.prod` preparado, site nginx+TLS recarregado sem alterar os outros vhosts, secrets do Actions configurados; verificar bootstrap (`compose up` + seed) e `curl -fsS https://caminho-de-fe.arthurmlopes.systems/healthz` (gastos/rotina OK; horas já retornava 502 antes deste trabalho)
- [ ] 5.3 Rodar smoke cadastro → login → lição → quiz → logout → login com progresso mantido; verificar o roteiro em `docs/deploy.md` e marcar o resultado
- [x] 5.4 Atualizar scratch da issue 04 / GitHub #22 e #24 conforme entregue; verificar checkboxes e status nos arquivos de issue

## 6. Integração

- [x] 6.1 Garantir CI verde no branch/PR, `openspec validate deploy-vps-e-ci --strict`, e que o workflow de deploy está presente e coerente com `docs/deploy.md`; verificar os três (validate + coerência docs/workflows feitos; CI verde a confirmar no PR)

## Workflow follow-up

- Archive a change depois da revisão do projeto.
- Issue 05 / #23 (backup) permanece fora; reabrir no GitHub se o fechamento foi prematuro.
