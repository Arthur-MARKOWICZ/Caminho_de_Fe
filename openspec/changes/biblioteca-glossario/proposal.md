# Proposal

## Why

Hoje o app só sabe ensinar em sequência: trilha, lição e quiz. O aprendiz não tem como consultar um assunto fora da trilha, como um símbolo, nem como tirar uma dúvida de vocabulário no meio do estudo. A issue 05 traz a biblioteca de conhecimento com categorias e o glossário, os dois alimentados pelo pacote versionado. A issue 09 depende disso para colocar a fatia de símbolos "na biblioteca".

## What Changes

**Pacote: biblioteca**

- Novo tipo de conteúdo em `content/library/**/*.md`: um arquivo markdown por entrada, com frontmatter `id`, `title`, `categoria` e `resumo`.
- As subpastas servem só para organizar e não têm significado.
- O nome do arquivo precisa ser igual ao `id`.

**Pacote: categorias**

- A lista de categorias é fixa e fica em `content/library/categorias.yaml` (`id`, `title`). A ordem do arquivo é a ordem de exibição.
- Cada entrada tem exatamente uma categoria, e ela precisa estar declarada.

**Pacote: glossário**

- Novo tipo de conteúdo em `content/glossary/<id>.md`: um arquivo por termo, com frontmatter `id` e `termo`. A definição é o corpo em markdown.

**Validação no carregamento**

- O carregamento falha se:
  - um id se repetir;
  - o nome do arquivo for diferente do id;
  - houver campo obrigatório vazio;
  - alguma entrada usar uma categoria desconhecida;
  - houver entradas sem `categorias.yaml`.
- Os diretórios `library/` e `glossary/` são opcionais. Um pacote sem eles carrega como antes, só com a biblioteca e o glossário vazios.

**Runtime**

- Expõe a lista da biblioteca (categorias e entradas resumidas), a entrada completa por id e o glossário completo, que já vem ordenado por termo.

**HTTP**

- `GET /api/v1/library`
- `GET /api/v1/library/{id}`, que responde 404 com `library_entry_not_found` para id desconhecido
- `GET /api/v1/glossary`

**SPA**

- A página `/biblioteca` tem filtro por categoria e busca local. Abrir uma entrada leva a `/biblioteca/:entryId`.
- A página `/glossario` é única, lista todos os termos com a definição e também tem busca local.
- A busca ignora acento e maiúscula. Na biblioteca ela olha título e resumo, e no glossário olha termo e definição.
- Biblioteca e Glossário ganham links no header.

**Conteúdo de exemplo**

- Uma ou duas entradas e dois ou três termos sobre o próprio app, sem doutrina. O conteúdo real fica para a issue 09.

**Teste no seam**

- Uma fixture de biblioteca e glossário passa pelo `Load` e todos os itens podem ser recuperados pelo runtime e pelos handlers.

**Fora deste recorte**

- Natureza, referências e dados de revisão nas entradas e nos termos (issue 07). O formato de frontmatter já acomoda esses campos depois.
- Favoritar entradas e termos (issue 08).
- Busca no corpo do texto da biblioteca e busca no backend ou com FTS.
- Destacar termos do glossário dentro das lições.
- Imagens de símbolos e o "explorador de símbolos" visual.
- Mais de uma categoria por entrada.
- Conteúdos relacionados entre lição e entrada.
- Conteúdo em banco de dados. Os arquivos continuam sendo a fonte, como já prevê o SPEC do MVP.

## Capabilities

### New Capabilities

- `library`: a biblioteca de conhecimento. Cobre:
  - entradas como material de consulta, fora das trilhas e sem progresso;
  - uma categoria por entrada, vinda de uma lista fixa e ordenada;
  - lista resumida e entrada completa.
- `glossary`: o glossário de termos. Cobre:
  - termo e definição legível em markdown;
  - consulta de todos os termos em ordem alfabética, ignorando acento e maiúscula.

### Modified Capabilities

- `content-package`: o pacote passa a ter os formatos de arquivo da biblioteca, das categorias e do glossário, com as regras de validação no carregamento. Pacotes sem esses diretórios continuam válidos.
- `content-runtime`: o seam passa a expor a lista da biblioteca, a entrada por id (com falha distinguível para id desconhecido) e o glossário. Esses documentos são só conteúdo e não carregam estado do aprendiz.
- `local-web-app`: entram as páginas de biblioteca (com filtro por categoria e busca), da entrada e do glossário (com busca), e os links no header.

## Impact

- **Conteúdo:** novos `content/library/categorias.yaml`, `content/library/**/*.md` e `content/glossary/*.md`, todos com exemplos sem doutrina.
- **Go:**
  - Em `contentruntime`: loaders da biblioteca e do glossário, mais `ListLibrary`, `GetLibraryEntry`, `ListGlossary` e `ErrLibraryEntryNotFound`.
  - Os loaders reaproveitam `splitFrontmatter`.
  - Não há migração nem SQLite, porque é conteúdo carregado em memória.
- **HTTP (`openapi/openapi.yaml`):**
  - Três rotas novas e os schemas `Library`, `LibraryCategory`, `LibraryEntrySummary`, `LibraryEntry`, `Glossary` e `GlossaryTerm`.
  - Regeneração de `types.gen.go` e de `web/src/api/schema.d.ts`.
- **SPA:**
  - Rotas `/biblioteca`, `/biblioteca/:entryId` e `/glossario`.
  - Um helper de normalização de busca com teste em vitest.
  - Reaproveitamento de `react-markdown` com `rehype-sanitize`.
- **Dependências:** nenhuma nova.
- **Documentação:** o `README.md` passa a explicar o formato da biblioteca e do glossário.
- **Testes:**
  - `go test ./backend/internal/contentruntime ./backend/internal/httpapi`
  - `pnpm --dir web test`
