# Proposal

## Why

O aprendiz que estuda História da Igreja hoje não tem como situar os acontecimentos no tempo: as lições aparecem em sequência pedagógica, não em ordem cronológica. A issue 06 traz uma linha do tempo inicial com os eventos vindos do pacote versionado, e a issue 09 depende dela para entregar a "timeline de eventos-chave" do MVP.

O ponto delicado são as datas. A história da Igreja mistura anos exatos (313), datas aproximadas (c. 30), intervalos (1545–1563) e anos antes de Cristo. O formato precisa ordenar corretamente e exibir esses casos sem texto livre que possa divergir da data real.

## What Changes

**Pacote: eventos da linha do tempo**

- Novo tipo de conteúdo em `content/timeline/<id>.md`: um arquivo markdown por evento. A explicação é o corpo em markdown.
- Campos do frontmatter:
  - `id`, `title` e `resumo`;
  - `ano`, um inteiro em que negativo significa a.C.;
  - `anoFim`, opcional, para intervalos;
  - `aproximado`, opcional, com padrão `false`.
- O nome do arquivo precisa ser igual ao `id`. A pasta é plana, sem subpastas.

**Validação no carregamento**

- O carregamento falha se:
  - houver campo obrigatório ausente ou vazio, ou corpo vazio;
  - `ano` for 0, porque não existe ano zero;
  - `anoFim` for 0 ou menor que `ano`;
  - o nome do arquivo for diferente do id. Como a pasta é plana, isso já garante ids únicos.
- O diretório `timeline/` é opcional. Um pacote sem ele carrega como antes, só com a linha do tempo vazia.

**Runtime**

- Expõe a lista de eventos já em ordem cronológica: por `ano`, depois por `anoFim` (o evento pontual vem antes do intervalo que começa no mesmo ano) e por fim pelo id.
- Expõe também o evento completo por id, com falha distinguível para id desconhecido.
- Cada evento traz um rótulo de data derivado no servidor:

  | Dados | Rótulo |
  |---|---|
  | `ano: 313` | "313" |
  | `ano: 30`, aproximado | "c. 30" |
  | `ano: 1545`, `anoFim: 1563` | "1545–1563" |
  | `ano: -4`, aproximado | "c. 4 a.C." |
  | `ano: -63`, `anoFim: -37` | "63–37 a.C." |
  | `ano: -4`, `anoFim: 30` | "4 a.C.–30 d.C." |

**HTTP**

- `GET /api/v1/timeline`
- `GET /api/v1/timeline/{id}`, que responde 404 com `timeline_event_not_found` para id desconhecido

**SPA**

- A página `/linha-do-tempo` lista os eventos em ordem, agrupados por século, cada um com data, título e resumo.
- Abrir um evento leva a `/linha-do-tempo/:eventId`, que mostra a explicação renderizada.
- A Linha do tempo ganha um link no header.

**Conteúdo de exemplo**

- Dois ou três eventos sobre a história do próprio app, sem doutrina e sem afirmações históricas. O conteúdo real fica para a issue 09.

**Teste no seam**

- Uma fixture de linha do tempo com eventos fora de ordem nos arquivos, incluindo um a.C., um intervalo e um aproximado, passa pelo `Load` e é recuperada ordenada, com os rótulos certos, pelo runtime e pelos handlers.

**Fora deste recorte**

- Natureza, referências e dados de revisão nos eventos (issue 07). O formato de frontmatter já acomoda esses campos depois.
- Favoritar eventos (issue 08).
- Busca, filtro, eras ou períodos nomeados, e navegação por século com um seletor dedicado.
- Mês e dia exibidos, e datas vagas por século ("séc. VI a.C.").
- Ligação entre eventos e lições ou entradas da biblioteca.
- Biografias de personagens, imagens, mapa e desafios de ordenação cronológica.
- Conteúdo em banco de dados.

## Capabilities

### New Capabilities

- `timeline`: a linha do tempo histórica. Cobre:
  - o evento com data tipada (ano, fim opcional, aproximado) e explicação em markdown, fora das trilhas e sem progresso;
  - a ordem cronológica da lista;
  - o rótulo de data derivado;
  - o evento completo por id.

### Modified Capabilities

- `content-package`: o pacote passa a ter o formato de arquivo dos eventos da linha do tempo, com as regras de validação no carregamento. Pacotes sem esse diretório continuam válidos.
- `content-runtime`: o seam passa a expor a lista ordenada de eventos e o evento por id (com falha distinguível para id desconhecido). Esses documentos são só conteúdo e não carregam estado do aprendiz.
- `local-web-app`: entram a página da linha do tempo agrupada por século, a página do evento e o link no header.

## Impact

- **Conteúdo:** novos `content/timeline/*.md`, com exemplos sem doutrina.
- **Go:**
  - Em `contentruntime`: `loadTimeline`, `ErrInvalidTimeline`, `ListTimeline`, `GetTimelineEvent`, `ErrTimelineEventNotFound` e a função do rótulo de data.
  - O loader reaproveita `splitFrontmatter`.
  - Não há migração nem SQLite, porque é conteúdo carregado em memória.
- **HTTP (`openapi/openapi.yaml`):**
  - Duas rotas novas e os schemas `Timeline`, `TimelineEventSummary` e `TimelineEvent`.
  - Regeneração de `types.gen.go` e de `web/src/api/schema.d.ts`.
- **SPA:**
  - Rotas `/linha-do-tempo` e `/linha-do-tempo/:eventId`.
  - Um helper de século com teste em vitest.
  - Reaproveitamento de `LessonArticle` com `subtitle`.
- **Dependências:** nenhuma nova.
- **Documentação:** o `README.md` passa a explicar o formato de `content/timeline/`.
- **Testes:**
  - `go test ./backend/internal/contentruntime ./backend/internal/httpapi`
  - `pnpm --dir web test`
