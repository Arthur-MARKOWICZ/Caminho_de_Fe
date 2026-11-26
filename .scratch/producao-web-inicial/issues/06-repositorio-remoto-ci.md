# 06: Repositório remoto + CI

**What to build:** O código está num repositório remoto e cada push roda testes, lint e build, impedindo que algo quebrado chegue à produção.

**Blocked by:** None (can start immediately).

**Status:** needs-human (criar o repositório remoto; hoje `git remote -v` está vazio)

- [ ] Repositório remoto criado (privado) e `main` enviado
- [ ] Workflow de CI: `go test ./backend/...`, `go vet`, `pnpm --dir web lint`, `pnpm --dir web test`, `pnpm --dir web build`
- [ ] Verificação de que os tipos gerados estão em dia (`pnpm generate:api` e `sqlc generate` sem diff)
- [ ] Build da imagem Docker no CI (sem publicar ainda, ou publicando num registry privado)
- [ ] O pacote de conteúdo é validado no CI subindo o runtime contra `content/` (o processo já falha se o pacote estiver inconsistente)
- [ ] Dependabot/Renovate para Go, npm e imagens base
