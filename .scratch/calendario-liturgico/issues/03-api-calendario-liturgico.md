# 03: API do calendário litúrgico

**What to build:** O front consegue perguntar "o que é hoje na liturgia", "como é o ano litúrgico X" e "o que é este tempo/celebração", recebendo datas calculadas, textos publicados e conteúdos ligados. Verificável por `curl` e `httptest`.

**Labels:** `calendario-liturgico`

**Blocked by:** 01 — Cálculo do calendário litúrgico; 02 — Tipo de conteúdo `liturgia` e campo `liturgia`

**Status:** blocked

Seguir o fluxo contract-first da skill `go-api-caminhos` (OpenAPI → oapi-codegen → handler → tipos web regenerados).

- [ ] `GET /api/liturgia/hoje`: data civil de hoje em America/Sao_Paulo; tempo, semana, nome do dia, cor, ciclos A/B/C e I/II, celebração do dia (se houver), resumo do tempo/celebração quando publicado e até 3 conteúdos ligados (primeiro os da celebração do dia, depois os do tempo)
- [ ] `GET /api/liturgia/ano/{ano}`: ano litúrgico que termina no ano civil informado (começa no 1º Domingo do Advento do ano anterior), com os tempos e suas datas e a lista de celebrações com data, grau e cor; cada item indica se tem texto publicado
- [ ] `GET /api/liturgia/{id}`: texto publicado do tempo/celebração com metadados editoriais e referências, as próximas datas em que ocorre e os conteúdos ligados
- [ ] Ano fora de 1970–2100 → 404; id inexistente → 404; id existente sem texto publicado → resposta deixa claro que não há texto (sem inventar conteúdo)
- [ ] Leitura pública, sem login, como o resto do conteúdo
- [ ] Relógio injetável no servidor para testes
- [ ] Cabeçalho de cache coerente com a mudança diária do `/hoje`
- [ ] Testes `httptest` para os três endpoints, incluindo a virada do dia em America/Sao_Paulo e os 404
