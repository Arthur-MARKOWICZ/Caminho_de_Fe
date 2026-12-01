# 06: Repositório remoto + CI

**What to build:** O código está num repositório remoto e cada push roda testes, lint e build, impedindo que algo quebrado chegue à produção.

**Blocked by:** None (can start immediately).

**Status:** done for issue 06 (remoto GitHub `Arthur-MARKOWICZ/Caminho_de_Fe` já existe; `.github/workflows/ci.yml` + `.github/dependabot.yml` entregues via change `deploy-vps-e-ci`. Deploy na VPS / `deploy.yml` é issue 04, não este item.)

- [x] Repositório remoto criado (privado) e `main` enviado
- [x] Workflow de CI: `go test ./backend/...`, `go vet`, `pnpm --dir web lint`, `pnpm --dir web test`, `pnpm --dir web build`
- [x] Verificação de que os tipos gerados estão em dia (`pnpm generate:api` e `sqlc generate` sem diff)
- [x] Build da imagem Docker no CI (sem publicar ainda, ou publicando num registry privado)
- [x] O pacote de conteúdo é validado no CI subindo o runtime contra `content/` (o processo já falha se o pacote estiver inconsistente)
- [x] Dependabot/Renovate para Go, npm e imagens base
