# Design

## Context

Estado atual:
- `contentruntime.Load(contentDir, dbPath)` já lê três coisas e guarda tudo em memória:
  - `content/lessons/*.md`, com frontmatter separado por `splitFrontmatter`;
  - `content/quizzes/*.yaml`, que é opcional;
  - `content/catalog.yaml`.
- Qualquer inconsistência falha o `Load`, com um erro sentinela por domínio (`ErrInvalidCatalog`, `ErrInvalidQuiz`).
- O SQLite guarda só o estado do aprendiz.
- Os handlers chi em `internal/httpapi` só adaptam o runtime. O contrato fica em `openapi/openapi.yaml`, com tipos gerados para Go (`types.gen.go`) e TS (`web/src/api/schema.d.ts`).
- A SPA usa React Router e TanStack Query. O markdown é renderizado com `react-markdown` + `rehype-sanitize` em `LessonArticle`, e o header tem os links "Caminhos da Fé" e "Para revisar".

Motivação: `proposal.md`. Requisitos: os deltas `library`, `glossary`, `content-package`, `content-runtime` e `local-web-app`.

Restrições:
- O Content Runtime continua sendo o seam único.
- Não há dependências novas, nem em Go nem no front.
- O conteúdo continua em arquivos, e banco para conteúdo fica fora do MVP (ver Decisão 6).

## Goals / Non-Goals

**Goals:**
- Dois loaders novos, independentes do catálogo e dos quizzes, com o mesmo estilo de falhar cedo.
- Um formato markdown + frontmatter único para lições, biblioteca e glossário, para que a issue 07 acrescente `natureza` e referências no mesmo lugar nos três tipos.
- Busca e filtro sem endpoint novo: o cliente opera sobre a lista que já recebeu.

**Non-Goals:**
- Recarregar o pacote sem reiniciar o processo.
- Indexar conteúdo no SQLite.
- Paginar a lista da biblioteca ou o glossário.
- Ler `natureza` no frontmatter da biblioteca e do glossário. A chave é ignorada se existir, como já acontece nas lições.

## Decisions

### 1. Biblioteca: `content/library/**/*.md` + `content/library/categorias.yaml`

```yaml
# content/library/categorias.yaml
- id: simbolos
  title: Símbolos
- id: liturgia
  title: Liturgia e objetos
```

```markdown
<!-- content/library/simbolos/cruz.md -->
---
id: cruz
title: Cruz
categoria: simbolos
resumo: Sinal central da fé cristã e da Paixão de Cristo.
---

# Significado
...
```

Como o carregamento funciona:
- `loadLibrary` percorre `library/` recursivamente com `filepath.WalkDir`, considera só arquivos `*.md` e ordena os caminhos para que o resultado seja determinístico.
- Se `library/` não existir, a biblioteca fica vazia.
- `categorias.yaml` é obrigatório só quando existe pelo menos uma entrada.
- As violações listadas no delta `content-package` falham o `Load` com `ErrInvalidLibrary`, e a mensagem inclui o caminho do arquivo.

A categoria vem do frontmatter, não da pasta. As subpastas servem só para o autor organizar.
- Alternativa considerada: derivar a categoria da pasta. Isso eliminaria um campo, mas faria a categoria depender de onde o arquivo está, um significado implícito que um CMS futuro teria que reproduzir.
- Alternativa considerada: exigir que a pasta seja igual à categoria. Isso duplica a informação e gera atrito sem ganho.

A regra "nome do arquivo = id" vale para a biblioteca e para o glossário, mas não é aplicada às lições nesta change, para não mexer em um formato existente fora do escopo.

### 2. Glossário: `content/glossary/<id>.md`

```markdown
---
id: eucaristia
termo: Eucaristia
---
Sacramento em que...
```

- `loadGlossary` lê `glossary/*.md` sem recursão. Com nomes iguais ao id, a pasta plana já fica em ordem alfabética.
- Se o diretório não existir, o glossário fica vazio. Os erros usam `ErrInvalidGlossary`.
- Alternativa descartada: um único `glossary.yaml`. Revisar em lote seria mais fácil, mas definições ricas e os metadados da issue 07 ficariam em YAML multilinha, e o pacote teria dois formatos para texto editorial.

### 3. Ordenação no runtime, com chave sem acento e sem diferenciar maiúsculas

O runtime devolve listas já ordenadas, para que o contrato seja estável e o teste do seam verifique a ordem:
- glossário: por `termo`;
- biblioteca: pela ordem das categorias, depois por `title`.

A chave de ordenação é calculada por uma função pequena, `foldKey`, que converte para minúsculas e troca as letras acentuadas do português (`á à â ã ä é ê í ó ô õ ú ü ç`) pela letra base. Em empate, o desempate é pelo id.
- Alternativa descartada: `golang.org/x/text/collate`. Ele dá a ordenação correta para pt-BR, mas traz uma dependência nova para um conjunto de caracteres conhecido.

### 4. Contrato HTTP

| Rota | Resposta |
|---|---|
| `GET /api/v1/library` | `Library { categories: LibraryCategory[], entries: LibraryEntrySummary[] }` |
| `GET /api/v1/library/{id}` | `LibraryEntry { id, title, categoryId, summary, bodyMarkdown }`, ou 404 `library_entry_not_found` |
| `GET /api/v1/glossary` | `Glossary { terms: GlossaryTerm[] }`, com `GlossaryTerm { id, term, definitionMarkdown }` |

- As chaves do JSON ficam em inglês, como no resto do contrato (`title`, `bodyMarkdown`). Os nomes em português (`categoria`, `resumo`, `termo`) ficam só nos arquivos do pacote, que são o espaço do autor.
- A lista leva `categoryId`, não o título. O cliente resolve o título pelo array `categories`, e isso evita repetir o título em cada entrada.
- O glossário não tem rota `/{id}`. A página é única e a lista já traz a definição completa. Uma rota por termo só faz sentido quando houver um link direto para um termo, por exemplo a partir das lições, o que está fora do escopo.

### 5. SPA: filtro e busca no cliente

- Rotas novas: `/biblioteca`, `/biblioteca/:entryId` e `/glossario`, com links "Biblioteca" e "Glossário" no header antes de "Para revisar".
- `lib/search.ts` exporta duas funções:
  - `normalize(s)`, que aplica `s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()`;
  - `matches(query, ...fields)`.

  Os testes em vitest cobrem acentos, maiúsculas, consulta vazia e consulta com vários campos.
- `LibraryPage`:
  - O filtro de categoria é um grupo de botões alternáveis acessíveis ("Todas" mais uma categoria por botão).
  - A busca é um `<input type="search">` com label.
  - O estado da categoria e da busca fica na query string (`?categoria=simbolos&q=cruz`), para que voltar de uma entrada preserve o filtro.
  - Quando o resultado é vazio, mostra "Nada encontrado".
- `LibraryEntryPage` reaproveita a renderização de markdown sanitizada. `LessonArticle` vira um `MarkdownArticle` genérico ou passa a receber um `subtitle` opcional, a escolher durante a implementação, sem mudar o visual da lição. A página mostra a categoria e o link "Voltar à biblioteca", e um 404 vira "Entrada não encontrada".
- `GlossaryPage` mostra uma lista de definições (`<dl>`) com as definições renderizadas em markdown sanitizado, a busca e a mensagem "Nada encontrado".

### 6. O conteúdo continua em arquivos

Uma estimativa generosa (milhares de itens) dá cerca de 10 MB de texto. Isso cabe em memória, o parse no boot leva menos de um segundo, e o navegador recebe só o JSON de cada rota.

A migração para SQLite ou PostgreSQL como camada de leitura (importação a partir dos arquivos) fica para a fase online, ou para quando aparecer um destes gatilhos:
- busca no corpo do texto;
- um boot perceptivelmente lento;
- edição sem Git.

O seam do Content Runtime garante que essa troca não afete os handlers nem a SPA.

## Risks / Trade-offs

- [Muitos arquivos pequenos no glossário] → Nome igual ao id e pasta plana ordenada. A validação no `Load` substitui a conferência visual. O custo de I/O é desprezível no volume previsto.
- [`foldKey` cobre só os acentos do português] → Os termos em latim ou grego mais comuns (Ágape, Kyrie) entram na tabela. Um caractere fora dela ainda ordena de forma determinística, só que pela forma crua. Se isso incomodar, a troca por `x/text/collate` fica contida em uma função.
- [A ordem do servidor e a busca do cliente usam normalizações diferentes (tabela no Go, NFD no TS)] → Elas têm papéis distintos: a ordem vem sempre do servidor e o cliente só filtra. Uma divergência pode, no máximo, fazer a busca achar um item a mais, nunca reordenar a lista.
- [Ter `natureza` nas lições e não na biblioteca deixa o pacote assimétrico até a issue 07] → É aceito. O formato permite acrescentar o campo sem migração de arquivos.
- [Um markdown de entrada com HTML embutido] → `rehype-sanitize` já remove isso na lição, e o mesmo componente é reaproveitado.

## Migration Plan

Não há migração de banco nem mudança que quebre algo. As rotas e diretórios são novos, e pacotes sem eles carregam como antes. Para desfazer, basta remover as rotas, os loaders e os diretórios de conteúdo.
