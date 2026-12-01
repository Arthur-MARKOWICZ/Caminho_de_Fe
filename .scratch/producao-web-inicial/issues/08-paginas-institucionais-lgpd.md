# 08: Páginas institucionais e LGPD

**What to build:** O visitante encontra quem faz o site, qual a política editorial, como seus dados são tratados e como entrar em contato.

**Blocked by:** 01 — Contas de aprendiz e dados por conta (a política descreve os dados da conta)

**Status:** ready-for-agent (textos finais precisam de revisão humana)

- [ ] Página "Sobre" com a proposta e a política editorial (natureza do conteúdo, fontes, revisão) — PRODUCT.md e `ideia-do-projeto.md` têm a base
- [ ] Política de privacidade (LGPD, RNF08): dados pessoais coletados (e-mail), finalidade, base legal, cookies de sessão, o que é guardado e por quanto tempo, logs, backups, operadores (hospedagem, e-mail) e contato do controlador
- [ ] Retenção da auditoria administrativa (gancho da change `admin-e-cms`, tarefa 3.5): a política deve informar que os registros de `admin_audit` (ids de conta autora e alvo, ação, canal e data; sem e-mail nem dados de aprendizado) são mantidos por 12 meses (prazo proposto no README, seção "Administração de contas e auditoria"; confirmar na revisão humana) e que ainda falta a rotina automática de remoção
- [ ] Termos de uso simples (conteúdo educacional, não substitui orientação pastoral)
- [ ] Contato (e-mail) para dúvidas e correções
- [ ] Links no rodapé de todas as páginas
- [ ] Aceite da política e dos termos no cadastro
- [ ] Sem banner de consentimento se só houver cookies estritamente necessários (sessão); registrar essa decisão
- [ ] Direitos do titular na SPA: exportar meus dados (JSON) e excluir minha conta (apaga conta, progresso e sessões; backups expiram pela retenção)
- [ ] Idade mínima ou consentimento dos responsáveis para menores (o público inclui jovens da catequese); registrar a decisão
