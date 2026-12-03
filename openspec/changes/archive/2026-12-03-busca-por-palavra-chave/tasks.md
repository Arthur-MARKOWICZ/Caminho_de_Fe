# Tasks

## 1. Contrato

- [x] 1.1 Declarar `GET /api/v1/search` no OpenAPI (parâmetro `q`, resposta com `results[{kind,id,title,snippet,path}]` e `total`, erro 400 `invalid_query`) e regenerar `types.gen.go` e `web/src/api/schema.d.ts`. Verificar: build do backend e `tsc` do web passam.

## 2. Content Runtime

- [x] 2.1 Criar o índice no `Package` (documentos com campos dobrados, caminho da lição) montado no `Build`, reaproveitando `foldKey` e a lógica de caminho de lição hoje em `seo.go`. Verificar: teste de que um pacote de fixture gera um documento por item dos quatro tipos.
- [x] 2.2 Implementar `Runtime.Search(q)` com validação do tamanho mínimo, substring dobrada, ordenação por campo/tipo/título, trecho em runas e limite de 50 com `total`. Verificar: testes de busca sem acento achando termo acentuado, parcial, título antes de corpo, termo curto, mais de 50 resultados e trecho com a grafia original.
- [x] 2.3 Garantir que o `Reload` troca o índice. Verificar: teste no estilo de `reload_test.go` em que o título novo é achado e o antigo some.

## 3. HTTP

- [x] 3.1 Adicionar o handler `GET /search` e montar a rota. Verificar: teste `httptest` de 200 com resultados, 400 para `q` curto ou ausente e resposta vazia para nada achado.
- [x] 3.2 Acrescentar `Disallow: /busca` ao `robots.txt`. Verificar: teste de `robots.txt` existente atualizado, e o sitemap sem `/busca`.

## 4. Web

- [x] 4.1 Criar `SearchPage` em `/busca` lendo `q` da URL, com dica de termo curto, vazio, total, link por resultado e `ErrorState` na falha. Verificar: testes de página para resultados, vazio, curto e erro.
- [x] 4.2 Adicionar o formulário de busca (`role="search"`, rótulo, Enter envia) ao `SiteHeader` e ao `MobileMenu`. Verificar: teste de que Enter navega para `/busca?q=...` e de que o campo é alcançável por Tab.
- [x] 4.3 Atualizar o título da página com `useDocumentTitle`. Verificar: teste do título em `/busca`.

## 5. Fechamento

- [x] 5.1 Rodar `go test ./...`, testes e build do web e `openspec validate busca-por-palavra-chave`. Verificar: tudo verde.
