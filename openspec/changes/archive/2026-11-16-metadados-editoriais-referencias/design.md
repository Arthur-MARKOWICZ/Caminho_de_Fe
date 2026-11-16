# Design

## Context

A motivação está em `proposal.md`; os requisitos estão nas specs `editorial-metadata` e `local-web-app`.

**O que está no repositório hoje**

- **Arquivos de conteúdo.** Todos os `.md` de `content/` (lições, biblioteca, glossário e linha do tempo) já declaram `natureza: interpretativa`. O quiz `content/quizzes/primeira-licao.yaml` só cita a natureza num comentário.
- **Parsers do frontmatter em `contentruntime`.** Cada tipo tem o seu struct (`frontmatter`, `libraryFrontmatter`, `glossaryFrontmatter` e `timelineFrontmatter`), e todos são decodificados com `yaml.Unmarshal`. Esse modo ignora chaves desconhecidas, por isso `natureza` é descartada em silêncio.
- **Parser do quiz.** `quizFile` é decodificado com `KnownFields(true)`, então uma chave nova na raiz do YAML hoje faz o load falhar.
- **Erros de carregamento.** Cada tipo tem o seu (`ErrInvalidLibrary`, `ErrInvalidGlossary`, `ErrInvalidTimeline` e `ErrInvalidQuiz`), e o caminho do arquivo entra na mensagem.
- **OpenAPI.** Os schemas `Lesson`, `LibraryEntry`, `GlossaryTerm`, `TimelineEvent` e `Quiz` são servidos por handlers em `httpapi`. Os tipos da web são gerados em `web/src/api/schema.d.ts`.
- **Páginas de detalhe da web.** `LessonPage`, `LibraryEntryPage` e `TimelineEventPage` usam `LessonArticle`. `QuizPage` tem layout próprio. `GlossaryPage` é uma lista `<dl>` sem página de detalhe.
- **Testes.** Os testes do runtime e dos handlers montam fixtures em diretórios temporários com helpers (`writeLessonFile`, `libraryFixture`, `timelineFixture`, `quizFixture`, `newTestHandler`). Também há um teste que carrega o `content/` real (`repoContentDir`).

## Goals / Non-Goals

**Goals:**

- Uma única regra de parse e validação editorial, compartilhada pelos cinco tipos de conteúdo, para que a regra não divirja entre eles.
- Um único schema `Editorial` na API e um único componente na web.
- Erros de metadados que apontem o arquivo e o campo com problema, para o autor corrigir sem depurar.

**Non-Goals:**

- Guardar status ou metadados no SQLite. Eles são derivados do pacote a cada load.
- Validar se a `url` pertence à lista de fontes aprovadas. Isso continua no processo editorial.
- Mudar as listagens resumidas, como selos na lista da biblioteca ou da linha do tempo.

## Decisions

### 1. Chaves editoriais planas no topo do arquivo, com nomes da skill `editorial`

As chaves são `natureza`, `referencias`, `responsavelEditorial`, `dataPublicacao`, `dataUltimaRevisao` e `classificacaoTematica`. Ficam lado a lado com `id`/`title` no frontmatter, ou na raiz do YAML do quiz.

- **Por quê:** os arquivos já usam `natureza` assim, a skill `editorial` e a `pesquisa-fontes` documentam exatamente esses nomes, e o autor escreve tudo num lugar só.
- **Alternativa descartada:** um bloco aninhado `editorial:`. Seria mais limpo para o parser, mas exigiria mudar todos os arquivos existentes e divergiria das skills.

### 2. Um struct YAML compartilhado embutido com `yaml:",inline"`

`editorialFrontmatter` declara as seis chaves e entra com `yaml:",inline"` em cada struct de frontmatter e em `quizFile`. Uma função única, `parseEditorial(editorialFrontmatter) (Editorial, error)`, valida os dados e deriva o status. Cada loader chama essa função e embrulha o erro no seu próprio sentinel (`ErrInvalidLibrary` etc.). Assim, a mensagem continua nomeando o arquivo e diz o campo, por exemplo `natureza "devocional" inválida`.

- **Por quê:**
  - O inline funciona com `KnownFields(true)`, então o quiz continua estrito para chaves realmente desconhecidas.
  - Uma função só é o ponto único de teste das regras.
- **Alternativa descartada:** um sentinel novo `ErrInvalidEditorial` exposto no lugar dos erros por tipo. Os testes e os chamadores atuais já esperam os sentinels por tipo. Por isso `ErrInvalidEditorial` existe, mas como erro embrulhado, e `errors.Is` funciona com os dois.

### 3. Tipo Go `Editorial` como campo, não embutido anonimamente

Os tipos de domínio ganham `Editorial Editorial`: `Lesson`, `LibraryEntry`, `GlossaryTerm`, `TimelineEvent`, `Quiz` e `QuizView`.

```
Editorial {
  Nature          string      // doutrinaria | historica | interpretativa
  References      []Reference // { Kind, Citation, URL string }
  Editor          string      // "" quando ausente
  Theme           string
  PublishedOn     string      // AAAA-MM-DD, "" quando ausente
  LastReviewedOn  string
  Status          string      // draft | published
}
```

- As datas ficam como string validada, porque o runtime só repassa o valor e não faz aritmética com ele. A validação usa `time.Parse("2006-01-02")`, que rejeita 2026-02-30.
- As summaries (`LibraryEntrySummary` e `TimelineEventSummary`) não ganham o campo, pois o `TimelineEvent` embute a summary e o `Editorial` entra só no evento completo.
- O `QuizView` ganha o `Editorial` do quiz. Ele não revela respostas.

### 4. Vocabulário na API: valores do pacote para natureza e tipo, inglês para status

O objeto `editorial` da API tem as chaves `nature`, `references[{kind, citation, url?}]`, `editor?`, `theme?`, `publishedOn?`, `lastReviewedOn?` e `status`.

- `nature` e `kind` repassam os valores do pacote (`doutrinaria`, `catecismo` etc.), como acontece com outros ids de conteúdo.
- `status` é `draft | published`, um enum calculado pelo runtime, no mesmo estilo de `QuizState` (`passed_with_errors`).
- Os rótulos em português ("Doutrinária", "Catecismo") ficam na web.
- **Alternativa descartada:** traduzir `nature` para inglês. Isso criaria um segundo vocabulário para o mesmo conceito, sem quem o consuma.

### 5. `editorial` obrigatório e aninhado nos schemas existentes

Os schemas `Editorial` e `Reference` vão para `components`. `editorial` entra como propriedade obrigatória em `Lesson`, `LibraryEntry`, `GlossaryTerm`, `TimelineEvent` e `Quiz`. Os campos de revisão são opcionais no schema, omitidos quando ausentes. Depois, `types.gen.go` e `schema.d.ts` são regenerados.

- **Por quê:** um objeto só é mapeado por um helper (`toAPIEditorial`) nos handlers e passado inteiro a um componente da web.

### 6. Web: `EditorialBlock` e `NatureBadge`

- **`NatureBadge`** mostra o rótulo da natureza com um estilo distinto por valor. O estilo não depende só de cor: o texto aparece sempre.
- **`EditorialBlock`** mostra:
  - o badge;
  - as datas formatadas em pt-BR, quando houver;
  - o responsável, quando houver;
  - as referências agrupadas na ordem fixa `catecismo, biblia, concilio, magisterio, outra`, cada grupo com título e itens na ordem do pacote. Uma referência com `url` vira `<a target="_blank" rel="noopener noreferrer">`.

  Seções vazias não são renderizadas.
- **Onde aparece:**
  - `LessonArticle` ganha uma prop opcional `editorial` e renderiza o bloco abaixo do título. Isso cobre lição, biblioteca e evento.
  - `QuizPage` renderiza o bloco no cabeçalho.
  - `GlossaryPage` mostra o `NatureBadge` ao lado do `<dt>` e as referências num `<details>` nativo ("Referências"). O `<details>` é acessível e não precisa de estado.
- A ordem dos grupos e os rótulos ficam num módulo puro (`lib/editorial.ts`) com teste em vitest.

### 7. Status `draft` calculado e não exibido

O status está definido em `editorial-metadata`. O runtime calcula e a API expõe, mas a web ignora. Assim a futura área de administração consome o campo sem mudar o contrato. Hoje todo o `content/` vira `draft`, o que é esperado até a issue 09.

## Risks / Trade-offs

- **[`natureza` obrigatória quebra fixtures de teste que não a declaram]** → Os helpers de fixture passam a escrever `natureza: interpretativa` por padrão. Os testes de natureza ausente escrevem o arquivo à mão.
- **[O `inline` com `KnownFields` no quiz pode aceitar chaves editoriais aninhadas por engano]** → Há um teste de quiz que confere que uma chave desconhecida ainda falha com o struct editorial embutido.
- **[Links externos num app offline]** → Um link só abre quando há rede. O texto da citação continua legível sem rede, e nada no app depende do link.
- **[Muitos campos opcionais tornam o status `published` fácil de esquecer]** → O status fica na API desde já, e o `README` documenta a regra. A tela de administração (fora do recorte) vai torná-lo visível.
- **[Specs de biblioteca, glossário e linha do tempo ainda não estão arquivadas]** → Esta change só adiciona requisitos numa capability nova e em `local-web-app`, sem MODIFIED sobre aquelas. Arquivar em qualquer ordem não gera conflito.

## Migration Plan

O pacote atual já tem `natureza` em todos os `.md`. Só `primeira-licao.yaml` ganha a chave. Para fazer rollback, basta reverter a change, porque não existe estado persistido novo.
