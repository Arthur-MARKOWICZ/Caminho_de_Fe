# 02g: Tokens de API para agentes de IA

**What to build:** Cada admin cria, na tela, tokens de API para os agentes de IA que usa (Claude e outros). Com o token, o agente cria e edita rascunhos e envia para revisão pela mesma API da tela, mas nunca publica. O admin vê quando cada token foi usado e o revoga a qualquer momento.

**Parent:** 02 — Telas de administração, gestão de conteúdo e CMS

**Blocked by:** 02f — API admin de conteúdo (rotas em que o escopo é aplicado); 02b — Administração de contas e auditoria

**Status:** em aberto por decisão do usuário (fora da change `admin-e-cms`). Enquanto isso, a API de conteúdo já exige sessão humana para publicar e despublicar, e recusa qualquer outro canal.

- [ ] Tabela de tokens: dono (admin), nome dado pelo admin (ex.: "Claude no notebook"), hash do token (SHA-256, como a sessão), escopo, criado em, último uso, validade, revogado em
- [ ] O token aparece uma única vez, na criação
- [ ] Escopo único por enquanto: criar e editar rascunhos e enviar para revisão em `/api/v1/admin/content/*`. Todo o resto (publicar, despublicar, contas, reportes, tokens) responde 403 para token
- [ ] Autenticação pelo cabeçalho `Authorization: Bearer`, dentro do pacote `auth`, entregando o mesmo `LearnerID` no `context` mais a marca de canal "token <id>"
- [ ] O papel do dono é lido a cada requisição: se o dono deixar de ser admin ou for excluído, o token para de funcionar na hora
- [ ] Validade padrão (decidir o valor na proposta) e revogação imediata; listar, renomear e revogar na tela
- [ ] Auditoria registra o token usado em cada escrita
- [ ] Guia curto de uso para agentes (como configurar o token, onde está o OpenAPI, o que o escopo permite); servidor MCP fica como evolução possível, fora desta issue

## Testes
- [ ] Token válido cria e edita rascunho; token recebe 403 ao publicar, despublicar e em rotas fora de conteúdo
- [ ] Token revogado, vencido ou de dono rebaixado responde 401
- [ ] O banco nunca guarda o token em texto puro
