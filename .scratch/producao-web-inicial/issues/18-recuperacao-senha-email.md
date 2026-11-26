# 18: Recuperação de senha e e-mail transacional

**What to build:** Quem esqueceu a senha recebe um link por e-mail e define uma nova. O e-mail do cadastro é confirmado.

**Blocked by:** 01 — Contas de aprendiz e dados por conta

**Status:** needs-human (escolher o provedor de e-mail e configurar SPF/DKIM/DMARC no domínio)

- [ ] Provedor de e-mail transacional escolhido (SMTP ou API) com credenciais por variável de ambiente
- [ ] `POST /api/v1/auth/password-reset` (resposta igual exista ou não o e-mail) e `POST /api/v1/auth/password-reset/confirm`
- [ ] Token de uso único, guardado com hash, que expira em 1 hora e revoga todas as sessões ao trocar a senha
- [ ] Confirmação de e-mail no cadastro (decidir se é obrigatória para salvar progresso ou só um aviso)
- [ ] Templates em pt-BR, em texto e HTML simples
- [ ] Rate limit nas rotas de envio
- [ ] Testes com um remetente falso em memória
