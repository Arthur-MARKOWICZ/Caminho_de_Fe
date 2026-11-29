# 13: Busca por palavra-chave

**What to build:** Uma busca única encontra lições, verbetes da biblioteca, termos do glossário e eventos por palavra, ignorando acento e maiúscula. (US31 da SPEC do MVP.)

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] Índice em memória construído no `Load` do Content Runtime (o pacote é pequeno), reaproveitando o `foldkey`
- [ ] `GET /api/v1/search?q=` com resultados tipados e trecho de contexto
- [ ] Campo de busca no cabeçalho da SPA, acessível por teclado
- [ ] Teste no Content Runtime: fixture → busca sem acento encontra termo acentuado
