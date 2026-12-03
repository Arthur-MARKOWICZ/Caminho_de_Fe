# Design

## Context

`Build` (`contentruntime/runtime.go`) parseia as lições, depois roda `loadQuizzes`, `loadCatalog`, `loadLibrary`, `loadGlossary` e `loadTimeline`; cada loader valida suas próprias referências. `ValidatePackage` e `Reload` passam por `Build`, e `validate.go` traduz a mensagem de erro em `Issue{Path, Field, Code}` para o CMS. `buildIndex` (busca) já sabe o `path` de glossário, biblioteca e linha do tempo. Ver proposal.md para a motivação.

## Goals / Non-Goals

**Goals:**
- Um único ponto de validação dos relacionados, com o comportamento "falha no boot" que o quiz já tem.
- Resolver título e `path` no servidor, para o front só renderizar links.

**Non-Goals:**
- Relação simétrica, bloco no glossário, lição como alvo.
- Campo no editor do CMS: o admin edita o Markdown cru, então o frontmatter já basta.

## Decisions

1. **Formato `kind:id` em lista YAML de strings.** É o formato da issue e cabe no frontmatter existente. Alternativa, mapa `{glossary: [...], timeline: [...]}`, perderia a ordem entre tipos.
2. **Validar depois de todos os loaders, em `Build`.** Os alvos moram em três loaders; só no fim todos os ids existem. Cada fonte guarda `[]relatedRef{Kind, ID}` crua. Uma função `resolveRelated(p)` percorre lições, entradas e eventos e preenche `Related []Related{Kind, ID, Title, Path}`. Alternativa, validar dentro de cada loader, exigiria passar os outros loaders adiante.
3. **Os caminhos saem de uma função só.** `buildIndex` monta `"/glossario/"+id` etc. inline. Extrair `pagePath(kind, id)` e usá-la nos dois lugares evita divergência entre busca e relacionados. Lição fica de fora, então não depende de `lessonPaths`.
4. **Erros no mesmo estilo do quiz.** Mensagens como `lesson "x" related "glossary:y" not in package`. Em `validate.go`, `Field` é `relacionados` e o `Code` é `broken_reference` para alvo ausente; tipo inválido, formato inválido e repetição ganham o código `invalid_related`. A heurística por substring de `issueFromError` pede cuidado: o texto `not in package` já mapeia para `lessons`, então a mensagem nova precisa ser testada antes dessa regra.
5. **`ValidateDocument` checa só o formato** (`kind:id`, tipo permitido, repetição), porque não vê o resto do pacote. A existência fica para `ValidatePackage`.
6. **API.** `related` entra como campo obrigatório (array, possivelmente vazio) em `Lesson`, `LibraryEntry` e `TimelineEvent`, com um schema `RelatedItem` próprio (`kind`, `id`, `title`, `path`). Não reaproveito `SearchResult`: ele tem `snippet`, que não faz sentido aqui. `kind` pode reaproveitar o enum, restrito a três valores num schema novo `RelatedKind`.
7. **Front.** Um componente `RelatedBlock` recebe a lista, renderiza `null` se vazia e é usado nas três páginas. Fica depois do corpo e, na lição, depois do bloco de conclusão/quiz já existente.

## Risks / Trade-offs

- [Heurística por substring em `validate.go` pode mapear a mensagem nova para o campo errado] → teste de `ValidatePackage` para cada caso, com `Field` e `Code` esperados.
- [Lição só no catálogo tem página, e alvo ausente do catálogo quebraria o link] → lição não é alvo, então o risco não existe nesta change.
- [Conteúdo semeado errado derruba o boot] → `ValidatePackage` roda no teste de seed já existente sobre `content/`.
- [Relação direcionada deixa o glossário sem volta] → decisão consciente, registrada em Non-Goals.
