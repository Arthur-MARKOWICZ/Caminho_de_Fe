# Tasks

## 1. Pacote: biblioteca e glossário no Content Runtime

- [x] 1.1 Criar `foldKey` em `contentruntime`, que converte para minúsculas e troca os acentos do português e de `Ágape`/`Kyrie` pela letra base, e usá-la para ordenar com desempate pelo id. Verificar com `go test ./backend/internal/contentruntime` que `Diácono`, `Ágape` e `batismo` ordenam como `Ágape`, `batismo`, `Diácono`.
- [x] 1.2 Implementar `loadLibrary`, com `WalkDir` recursivo e caminhos ordenados, `categorias.yaml`, `ErrInvalidLibrary`, e `ListLibrary`/`GetLibraryEntry`/`ErrLibraryEntryNotFound`, na ordem categoria → título. Ligar ao `Load`. Verificar com `go test` (fixtures em `t.TempDir()`):
  - uma fixture com duas categorias, entradas na raiz e em subpasta, devolve as categorias na ordem do arquivo, a lista na ordem `Cruz`, `Pomba`, `Alva`, sem corpo, e cada id da lista recuperável com o corpo;
  - um id desconhecido devolve `ErrLibraryEntryNotFound`;
  - estes casos falham no `Load`: categoria desconhecida, nome de arquivo diferente do id, id repetido em subpastas diferentes, categoria repetida, `resumo` vazio, corpo vazio, e entradas sem `categorias.yaml`;
  - um pacote sem `library/` carrega com a biblioteca vazia;
  - os testes existentes passam.
- [x] 1.3 Implementar `loadGlossary` (`glossary/*.md`, `ErrInvalidGlossary`) e `ListGlossary`, ordenado por `foldKey(termo)`. Ligar ao `Load`. Verificar com `go test`:
  - uma fixture com três termos devolve os três em ordem alfabética, com a definição em markdown;
  - estes casos falham no `Load`: nome de arquivo diferente do id, id repetido, `termo` vazio, definição vazia;
  - um pacote sem `glossary/` carrega com o glossário vazio;
  - ler a biblioteca, uma entrada e o glossário não altera o `Progress()` de um store com conclusões.
- [x] 1.4 Criar o conteúdo de exemplo do repositório, sem doutrina e seguindo a skill `editorial`:
  - `content/library/categorias.yaml` com 2 categorias;
  - 2 entradas sobre o próprio app (por exemplo, "Como usar a biblioteca"), uma delas em subpasta;
  - 3 termos em `content/glossary/` sobre o vocabulário do app (trilha, módulo, lição).

  Verificar que o `Load` do pacote do repositório passa no teste que já usa `content/`.
- [x] 1.5 Documentar no `README.md` da raiz o formato de `content/library/` (frontmatter, `categorias.yaml`, subpastas sem significado, nome = id) e de `content/glossary/`, além das regras de validação. Verificar que os exemplos do README carregam se copiados para uma fixture.

## 2. Contrato HTTP

- [x] 2.1 Atualizar `openapi/openapi.yaml` com as rotas `GET /api/v1/library`, `GET /api/v1/library/{id}` (404 `library_entry_not_found`) e `GET /api/v1/glossary`, e com os schemas `Library`, `LibraryCategory`, `LibraryEntrySummary`, `LibraryEntry`, `Glossary` e `GlossaryTerm`. Regenerar `types.gen.go` e `web/src/api/schema.d.ts`. Verificar que os dois arquivos gerados incluem os schemas novos e que os schemas existentes não mudaram.
- [x] 2.2 Implementar os handlers chi e registrar as rotas em `NewRouter`. Verificar com `go test ./backend/internal/httpapi`:
  - a lista da biblioteca dá 200 com as categorias em ordem e entradas sem `bodyMarkdown`;
  - a entrada dá 200 com o corpo, e um id desconhecido dá 404 `library_entry_not_found`;
  - o glossário dá 200 com os termos em ordem;
  - um pacote sem biblioteca e sem glossário dá 200 com as listas vazias.

## 3. SPA

- [x] 3.1 Criar `web/src/lib/search.ts` (`normalize`, `matches`) e acrescentar `fetchLibrary`, `fetchLibraryEntry` e `fetchGlossary` em `lib/api.ts`, onde a entrada distingue o 404. Verificar com `pnpm --dir web test` que `espirito` acha `Pomba do Espírito`, que a busca ignora maiúsculas, que a consulta vazia aceita tudo e que a busca olha vários campos.
- [x] 3.2 Criar a `LibraryPage` (`/biblioteca`):
  - filtro "Todas" mais uma opção por categoria, com botões alternáveis acessíveis por teclado;
  - busca com label sobre título e resumo;
  - estado na query string (`categoria`, `q`);
  - cards com título, categoria e resumo, linkando para a entrada;
  - "Nada encontrado" quando o resultado é vazio.

  Verificar com `pnpm --dir web build` e conferindo no navegador que o filtro restringe a lista, que a busca sem acento acha um título acentuado e que voltar de uma entrada preserva o filtro.
- [x] 3.3 Criar a `LibraryEntryPage` (`/biblioteca/:entryId`): título, categoria, markdown sanitizado reaproveitando a renderização da `LessonArticle` sem mudar o visual da lição, "Voltar à biblioteca", e "Entrada não encontrada" no 404. Verificar com `pnpm --dir web build` e conferindo no navegador uma entrada válida, um id inválido e que a lição continua com o mesmo visual.
- [x] 3.4 Criar a `GlossaryPage` (`/glossario`) com `<dl>` em ordem alfabética, definições em markdown sanitizado, busca sobre termo e definição e "Nada encontrado". Acrescentar os links "Biblioteca" e "Glossário" no header. Verificar com `pnpm --dir web build` e conferindo no navegador que a busca `diacono` deixa só o termo acentuado (com uma fixture local) e que os links aparecem em todas as telas. Verificar também que `web/` não lê `content/`.

## 4. Integração

- [x] 4.1 Subir o app local e conferir este roteiro:
  1. O header de uma lição leva à Biblioteca e ao Glossário.
  2. `/biblioteca` lista as categorias na ordem de `categorias.yaml` e todas as entradas.
  3. Filtrar por categoria e buscar restringem a lista, e uma busca sem resultado mostra "Nada encontrado".
  4. Abrir uma entrada mostra o markdown renderizado, e voltar preserva o filtro.
  5. `/glossario` lista os termos em ordem e a busca filtra.
  6. `/biblioteca/inexistente` mostra "Entrada não encontrada".
  7. Progresso, frações e `/revisar` continuam como antes.
  8. Um `content/` temporário sem `library/` e sem `glossary/` sobe sem erro, com as páginas vazias.

## Workflow follow-up

- Revisar os artefatos e aplicar a change com `/openspec-apply-change`.
- Arquivar `esqueleto-web-local-primeira-licao` e `catalogo-de-trilhas`, que estão completas e ainda não foram arquivadas, antes de arquivar esta change.
- Arquivar esta change depois que a implementação for aceita, e marcar a issue 05 como concluída em `.scratch/arquitetura-mvp-offline/issues/`.
