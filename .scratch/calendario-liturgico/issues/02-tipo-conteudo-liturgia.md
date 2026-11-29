# 02: Tipo de conteúdo `liturgia` e campo `liturgia`

**What to build:** Existe um tipo novo de conteúdo editorial — o texto de um tempo ou celebração — e qualquer lição, termo do glossário, entrada da biblioteca ou evento da linha do tempo pode declarar a que tempos/celebrações está ligado. Ambos vivem no PostgreSQL com o mesmo modelo de versões e publicação da 02e, entram pelo seed e saem pelo export. Para demonstrar: um texto de exemplo e uma lição ligada ao Advento atravessam seed → banco → Content Runtime → export sem perda.

**Labels:** `calendario-liturgico`

**Blocked by:** 02e — Conteúdo no PostgreSQL (`producao-web-inicial`)

**Status:** blocked

## Tipo `liturgia`
- [ ] Um item por tempo ou celebração, com o mesmo id estável usado pelo cálculo (issue 01)
- [ ] Título, resumo curto (para o bloco da home), corpo em Markdown, `natureza`, referências e metadados editoriais iguais aos das lições
- [ ] Mesmas versões e estados de publicação da 02e (`draft`, `in_review`, `published`, `unpublished`); critérios editoriais como pré-condição para publicar
- [ ] Arquivos de origem numa pasta própria do pacote de conteúdo, no mesmo formato front-matter + Markdown

## Campo `liturgia` nos conteúdos
- [ ] Lista opcional de ids (tempos ou celebrações) em lições, glossário, biblioteca e linha do tempo
- [ ] Guardado no banco como vínculo (não texto solto), consultável nos dois sentidos: "conteúdos deste tempo" e "tempos deste conteúdo"
- [ ] `content seed` lê o campo do front-matter; `content export` escreve de volta; teste de ida e volta cobre o campo

## Validação
- [ ] Vínculo para id que não existe no calendário (01) é erro no boot, no seed e na validação de publicação
- [ ] Vínculo para celebração existente mas sem texto publicado é permitido
- [ ] Texto `liturgia` com id que não existe no calendário é erro

## Testes
- [ ] Rotas públicas existentes continuam iguais (testes de contrato da 02e sem mudança)
- [ ] Rascunho de texto `liturgia` não aparece para o público
- [ ] Validação recusa vínculo quebrado com mensagem que aponta o conteúdo e o id
