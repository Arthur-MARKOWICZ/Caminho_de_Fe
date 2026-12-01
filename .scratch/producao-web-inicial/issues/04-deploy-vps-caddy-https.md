# 04: Deploy na VPS com Caddy, HTTPS e domínio

**What to build:** O site roda na VPS Hostinger (KVM 2, compartilhada) num domínio próprio com HTTPS, reinicia sozinho, e um deploy novo é um comando documentado.

**Blocked by:** 03 — Endurecer o servidor HTTP; 16 — Migração do SQLite para PostgreSQL

**Status:** em andamento (change `deploy-vps-e-ci`, issue GitHub #22) — host no ar; proxy real nesta VPS é **nginx**+certbot (não Caddy); Caddyfile no repo fica como referência.

- [x] Domínio escolhido e DNS (A/AAAA) apontando para a VPS (`caminho-de-fe.arthurmlopes.systems` → `103.199.187.185`)
- [x] Reverse proxy com HTTPS, HSTS e compressão (nginx + certbot; snippet `deploy/nginx/caminho-de-fe.conf`; alternativa Caddy em `deploy/Caddyfile.caminho-de-fe`)
- [x] App escutando só em `127.0.0.1` (porta `8088`); porta não exposta publicamente
- [x] Processo gerenciado: `compose.prod.yaml` com `restart: unless-stopped` e limite de memória/CPU
- [x] PostgreSQL na VPS (container) escutando só na rede Compose, user/banco dedicados, limites ajustados
- [x] Segredos (`DATABASE_URL`, etc.) fora do repositório (`/etc/caminhos-da-fe/env`)
- [x] Usuário sem privilégios no container (distroless nonroot); firewall da VPS já liberava 22/80/443
- [x] Script / workflow de deploy (`.github/workflows/deploy.yml` + `docs/deploy.md`) com smoke `/healthz`
- [x] `docs/deploy.md` com o procedimento, rollback e onde ficam logs e dados
- [ ] Smoke test pós-deploy completo: cadastro → login → lição → quiz → sair → entrar de novo → progresso mantido (healthz público OK; fluxo aprendiz ainda a confirmar)
