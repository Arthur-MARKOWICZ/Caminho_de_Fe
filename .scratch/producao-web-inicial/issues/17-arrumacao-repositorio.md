# 17: Arrumação do repositório

**What to build:** O estado do repositório reflete o que já foi entregue, para que o trabalho de produção comece limpo.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] Arquivar as changes OpenSpec já concluídas e não arquivadas (`esqueleto-web-local-primeira-licao`, `catalogo-de-trilhas`, `biblioteca-glossario`, `linha-do-tempo-inicial`, todas com 100% das tasks marcadas) com a skill `openspec-archive-change`
- [ ] Remover de `.claude/launch.json` as configurações que apontam para scratchpads antigos em `/tmp` e deixar uma ou duas configurações estáveis
- [ ] Opcional: `vitest` com `pool: 'vmThreads'` (o próprio Vitest sugere; o jsdom é criado 14 vezes)
