# Design

## Context

Estado atual, depois da change `biblioteca-glossario`:
- `contentruntime.Load(contentDir, dbPath)` lê lições, quizzes, catálogo, biblioteca e glossário, e guarda tudo em memória.
- Cada domínio opcional (`loadLibrary`, `loadGlossary`) segue o mesmo padrão:
  - um diretório ausente resulta em lista vazia;
  - o frontmatter é separado por `splitFrontmatter`;
  - o nome do arquivo precisa ser igual ao id;
  - qualquer erro falha o `Load` com um sentinela por domínio e com o caminho do arquivo na mensagem.
- Os handlers chi em `internal/httpapi` só adaptam o runtime (por exemplo, `handler_library.go`, com `toAPILibrary` e o 404 `library_entry_not_found`). O contrato fica em `openapi/openapi.yaml`, com tipos gerados para Go e TS.
- Na SPA, `LessonArticle` já aceita `subtitle` e é reaproveitada pela `LibraryEntryPage`. Os helpers de fetch ficam em `lib/api.ts`, com `HttpError` e `isNotFoundError`. O header tem os links Biblioteca, Glossário e Para revisar.

Motivação: `proposal.md`. Requisitos: os deltas `timeline`, `content-package`, `content-runtime` e `local-web-app`.

Restrições:
- O Content Runtime continua sendo o seam único.
- Não há dependências novas.
- O conteúdo continua em arquivos.

## Goals / Non-Goals

**Goals:**
- Um loader `loadTimeline` no mesmo molde dos loaders da biblioteca e do glossário.
- Uma regra cronológica única (ordem mais rótulo) dentro do runtime, coberta pelo teste do seam.
- A UI agrupa por século sem campo novo no pacote.

**Non-Goals:**
- Precisão de mês e dia, calendário juliano ou gregoriano, e datas por século.
- Paginação, busca ou filtro.
- Ler `natureza` ou referências no frontmatter dos eventos. Essas chaves são ignoradas se existirem, como na biblioteca.

## Decisions

### 1. Formato: `content/timeline/<id>.md`, pasta plana

```markdown
---
id: concilio-de-trento
title: Concílio de Trento
ano: 1545
anoFim: 1563
aproximado: false
resumo: Concílio convocado durante a Reforma.
---
Explicação em markdown...
```

- `loadTimeline` lê `timeline/*.md` sem recursão e ordena os caminhos para que os erros sejam determinísticos. Os erros usam `ErrInvalidTimeline`.
- No frontmatter Go, `ano` e `anoFim` são `*int` e `aproximado` é `bool`. O ponteiro distingue "ausente" de "0", o que dá mensagens claras: `ano is required` de um lado e `ano must not be 0` do outro. Os dois casos falham.
- Um valor não inteiro (`ano: "c. 30"`) falha no unmarshal do YAML, e o erro aparece com o caminho do arquivo.
- Pasta plana em vez de recursiva: o volume previsto é de dezenas de eventos, e a ordem cronológica vem dos dados, não da pasta.
  - Alternativa considerada: subpastas por século, como na biblioteca. Isso criaria um significado implícito que poderia contradizer o `ano`.
- Alternativa descartada: um único `timeline.yaml`. A explicação rica e os metadados da issue 07 ficariam em YAML multilinha, e o pacote teria dois formatos para texto editorial (ver Decisão 2 da change `biblioteca-glossario`).

### 2. Modelo de data: ano inteiro, fim opcional, flag de aproximado

- Um ano negativo significa a.C., e não existe ano 0, de modo que −1 é seguido de 1.
- O `anoFim` ausente significa um evento pontual.
- Alternativas descartadas:
  - Só o ano: não representa intervalos (concílios) nem datas aproximadas.
  - Data ISO parcial (`1054-07-16`): exige parse de data parcial e formatação para um ganho que quase nenhum evento usa.
  - Rótulo em texto livre: pode divergir da data usada para ordenar.

### 3. Ordenação no runtime

O runtime ordena com `sort.SliceStable`, por esta chave:
1. `ano` crescente;
2. evento pontual antes de intervalo, e entre intervalos `anoFim` crescente;
3. id.

O id como último critério torna a ordem total e determinística. Os inteiros já ordenam corretamente através da fronteira da era, porque não existe ano 0.

### 4. `dateLabel` gerado no servidor

Uma função pura, `dateLabel(ano int, anoFim *int, aproximado bool) string`, com teste de tabela que cobre os seis casos do delta `timeline`:
- `abs(ano)` vira o número exibido. O sufixo " a.C." entra quando o ano é negativo.
- Num intervalo:
  - se os dois lados estão na mesma era, o sufixo aparece só uma vez, no fim ("63–37 a.C.");
  - se o intervalo cruza a era, os dois lados levam sufixo: "4 a.C.–30 d.C.".
- O separador do intervalo é o travessão curto `–` (U+2013).
- `aproximado` acrescenta o prefixo "c. " ao rótulo inteiro.

O rótulo é calculado no `Load` e guardado no evento. As listas não recalculam nada.

A geração fica no servidor, como decidido na exploração: o critério da issue pede teste no Content Runtime, e ordem e rótulo são a mesma regra cronológica.
- Alternativa considerada: o cliente monta o rótulo a partir de `year`, `endYear` e `approximate`. O contrato fica mais cru, mas a regra se divide entre Go e TS.

### 5. Contrato HTTP

| Rota | Resposta |
|---|---|
| `GET /api/v1/timeline` | `Timeline { events: TimelineEventSummary[] }` |
| `GET /api/v1/timeline/{id}` | `TimelineEvent`, ou 404 `timeline_event_not_found` |

- `TimelineEventSummary` tem `id`, `title`, `summary`, `year`, `endYear?`, `approximate` e `dateLabel`.
- `TimelineEvent` é o resumo mais `bodyMarkdown`.
- `year`, `endYear` e `approximate` ficam no contrato mesmo com o `dateLabel` pronto, porque o cliente precisa do `year` para agrupar por século. `endYear` e `approximate` custam pouco e evitam uma mudança de contrato se a UI precisar deles.
- As chaves ficam em inglês, como no resto do contrato.

### 6. SPA

- **Rotas:** `/linha-do-tempo` e `/linha-do-tempo/:eventId`. O link "Linha do tempo" entra no header depois de "Glossário".
- **`lib/century.ts`:**
  - `centuryOf(year)`: para anos positivos, `Math.ceil(year / 100)`; para negativos, `Math.ceil(-year / 100)` com a marca de a.C.;
  - `centuryLabel` usa algarismos romanos ("Século IV", "Século I a.C.").

  Os testes em vitest cobrem as bordas do delta (100, 101, −1, −100) e alguns romanos (IV, IX, XIV, XXI).
- **`TimelinePage`:**
  - agrupa os eventos consecutivos pelo século do `year`, mantendo a ordem do servidor;
  - cada grupo tem um `<h2>`, e os eventos ficam numa `<ol>`;
  - cada item mostra o `dateLabel`, o título e o resumo, com um link para o evento;
  - quando não há eventos, mostra "Nenhum acontecimento ainda".
- **`TimelineEventPage`:**
  - reaproveita `LessonArticle`, com o `dateLabel` como `subtitle`;
  - mostra o link "Voltar à linha do tempo";
  - um 404 vira "Acontecimento não encontrado", e a query não repete a tentativa no 404, como na `LibraryEntryPage`.
- **`lib/api.ts`:** ganha `fetchTimeline` e `fetchTimelineEvent`, no mesmo molde dos fetches da biblioteca.

## Risks / Trade-offs

- [O agrupamento por século depende de a lista vir ordenada] → A ordem é contrato do runtime, coberta no teste do seam e no teste do handler. A SPA só agrupa itens consecutivos e não reordena.
- [Um intervalo longo (por exemplo, 1378–1417) aparece só no século em que começa] → É aceito e foi decidido na exploração. O rótulo deixa claro que o evento atravessa séculos.
- [O ano é civil e não há tratamento de calendário] → Para o nível de precisão da linha do tempo inicial, o ano basta. Mês e dia ficam fora do escopo.
- [Uma data aproximada ordena como se fosse exata] → O desempate pelo id é determinístico, e o "c." no rótulo mostra a incerteza. Uma ordem fina entre eventos aproximados fica a critério do autor, que escolhe o `ano`.
- [Os exemplos não podem conter afirmações históricas antes da revisão editorial] → Os eventos de exemplo falam da história do próprio app. As datas históricas reais ficam nas fixtures de teste, que não são conteúdo publicado.

## Migration Plan

Não há migração de banco nem mudança que quebre algo. As rotas e o diretório são novos, e pacotes sem `timeline/` carregam como antes. Para desfazer, basta remover as rotas, o loader e o diretório.
