# 05: Backup e restauração do PostgreSQL

**What to build:** As contas e o progresso dos aprendizes têm cópia diária fora do disco principal, e a restauração foi testada pelo menos uma vez.

**Blocked by:** 04 — Deploy na VPS com Caddy, HTTPS e domínio

**Status:** ready-for-agent

- [ ] `pg_dump` diário em formato custom (ou WAL archiving com pgBackRest/wal-g, se quiser restauração pontual)
- [ ] Agendamento diário (cron/systemd timer) com retenção (ex.: 7 diários + 4 semanais)
- [ ] Cópia criptografada fora da VPS (o backup agora contém e-mails e hashes de senha) (ex.: bucket S3-compatível ou outro host)
- [ ] Procedimento de restauração documentado em `docs/deploy.md` e testado numa cópia
- [ ] Alerta simples se o backup falhar (log + e-mail ou healthcheck externo)
