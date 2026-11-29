# 04: Deploy na VPS com Caddy, HTTPS e domínio

**What to build:** O site roda na VPS Hostinger (KVM 2, compartilhada) num domínio próprio com HTTPS, reinicia sozinho, e um deploy novo é um comando documentado.

**Blocked by:** 03 — Endurecer o servidor HTTP; 16 — Migração do SQLite para PostgreSQL

**Status:** needs-human (domínio, DNS e acesso à VPS)

- [ ] Domínio escolhido e DNS (A/AAAA) apontando para a VPS
- [ ] Caddy como reverse proxy com HTTPS automático, HSTS e compressão (`encode zstd gzip`)
- [ ] App escutando só em `127.0.0.1` (ou rede Docker interna); porta não exposta publicamente
- [ ] Processo gerenciado: systemd (binário) **ou** `compose.yaml` de produção com `restart: unless-stopped` e limite de memória/CPU para conviver com os outros projetos
- [ ] PostgreSQL na VPS (pacote do sistema ou container) escutando só localmente, com usuário e banco dedicados, senha forte e limite de memória ajustado para a VPS compartilhada
- [ ] Segredos (`DATABASE_URL`, chave de assinatura do JWT, credenciais de e-mail) fora do repositório, em arquivo de ambiente com permissão restrita
- [ ] Usuário sem privilégios; firewall liberando só 22/80/443
- [ ] Script ou passo a passo de deploy (build → copiar/pull da imagem → restart → smoke test em `/healthz`)
- [ ] `docs/deploy.md` com o procedimento, rollback e onde ficam logs e dados
- [ ] Smoke test pós-deploy: cadastro → login → lição → quiz → sair → entrar de novo → progresso mantido
