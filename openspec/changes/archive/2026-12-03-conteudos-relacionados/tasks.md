# Tasks

## 1. Runtime: parse e validação

- [x] 1.1 Ler `relacionados` no frontmatter de lição, entrada da biblioteca e evento, e guardar as referências cruas; verificar com teste de carga que a ordem do arquivo é mantida e que a ausência do campo carrega lista vazia
- [x] 1.2 Extrair `pagePath(kind, id)` de `buildIndex` e usá-la na busca; verificar que `search_test.go` continua passando sem mudança
- [x] 1.3 Em `Build`, depois dos loaders, validar e resolver os relacionados para `Related{Kind, ID, Title, Path}`, falhando para alvo ausente, tipo fora de `glossary|library|timeline`, formato inválido e repetição; verificar com testes de pacote válido e de cada caso inválido (incluindo `lesson:` como alvo)
- [x] 1.4 Em `validate.go`, mapear os novos erros para `Field: relacionados` e os códigos `broken_reference` e `invalid_related`, e fazer `ValidateDocument` checar só o formato; verificar com testes de `ValidatePackage` e `ValidateDocument` conferindo `Field` e `Code`
- [x] 1.5 Verificar que `Reload` com alvo ausente falha e mantém o conteúdo anterior (teste em `reload_test.go`)

## 2. API

- [x] 2.1 Declarar `RelatedKind`, `RelatedItem` e o campo obrigatório `related` em `Lesson`, `LibraryEntry` e `TimelineEvent` no OpenAPI, e regenerar `types.gen.go` e `web/src/api/schema.d.ts`; verificar que o build do Go e o `tsc` do web passam
- [x] 2.2 Preencher `related` nos handlers de lição, entrada e evento; verificar com testes `httptest` de lista com itens e de lista vazia (`[]`, nunca `null`)

## 3. Web

- [x] 3.1 Criar `RelatedBlock` ("Para aprofundar", links com tipo e título, `null` quando vazio) e usá-lo em `LessonPage`, `LibraryEntryPage` e `TimelineEventPage`; verificar com testes de página que o bloco aparece com itens, na ordem, e some sem itens
- [x] 3.2 Rodar `tsc` e vitest completos do web; verificar que passam

## 4. Conteúdo semeado

- [x] 4.1 Adicionar `relacionados` a algumas lições, entradas e eventos existentes (por exemplo `eucaristia` com `glossary:eucaristia` e `timeline:concilio-de-trento`); verificar que `ValidatePackage` sobre `content/` passa e que a lição aparece com o bloco no app
- [x] 4.2 Documentar o campo `relacionados` onde o frontmatter dos conteúdos é descrito (skill `editorial` ou doc de autoria, o que existir) e verificar que o exemplo documentado carrega
