# 09: Resiliência do front (erros e API fora)

**What to build:** Se a API falhar, a conexão cair ou um componente quebrar, o visitante vê uma mensagem útil com opção de tentar de novo, em vez de tela branca.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

Situação atual: não há `ErrorBoundary`/`errorElement` na SPA.

- [ ] Error boundary na raiz e por rota (`errorElement` do React Router), com botão "Tentar de novo"
- [ ] Estados de erro de rede padronizados para as queries do TanStack Query (retry limitado, mensagem em pt-BR)
- [ ] Tratamento de 429 (rate limit) e 413 vindos da issue 03
- [ ] Após um deploy, assets antigos com hash podem sumir: recarregar a página ao falhar import dinâmico (relevante com a issue 11)
- [ ] Testes Vitest para o boundary e para a API retornando 500
