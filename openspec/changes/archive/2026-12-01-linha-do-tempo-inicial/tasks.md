# Tasks

## 1. Pacote: linha do tempo no Content Runtime

- [x] 1.1 Criar a função pura `dateLabel(ano, anoFim, aproximado)` em `contentruntime`. Verificar com um teste de tabela em `go test ./backend/internal/contentruntime` que os seis casos do delta `timeline` dão `313`, `c. 30`, `1545–1563`, `c. 4 a.C.`, `63–37 a.C.` e `4 a.C.–30 d.C.` (com travessão curto U+2013).
- [x] 1.2 Implementar `loadTimeline`:
  - lê `timeline/*.md` sem recursão, com os caminhos ordenados;
  - `ano` e `anoFim` como `*int`, `aproximado` como `bool`;
  - erros com `ErrInvalidTimeline` e o caminho do arquivo;
  - o rótulo é calculado no carregamento;
  - expõe `ListTimeline`, `GetTimelineEvent` e `ErrTimelineEventNotFound`;
  - ordena por `ano`, depois evento pontual antes de intervalo, depois `anoFim`, depois id.

  Ligar ao `Load`. Verificar com `go test` (fixtures em `t.TempDir()`):
  - uma fixture com arquivos `a-1054`, `b-menos-4` (aproximado) e `c-1545-1563` devolve a ordem −4, 1054, 1545, com os rótulos `c. 4 a.C.`, `1054` e `1545–1563` e sem corpo na lista;
  - cada id da lista é recuperável com a explicação, e um id desconhecido devolve `ErrTimelineEventNotFound`;
  - um evento pontual em 1545 vem antes de um intervalo 1545–1563;
  - `aproximado` ausente vale `false`;
  - estes casos falham no `Load`: `ano` ausente, `ano: 0`, `anoFim: 0`, `anoFim < ano`, `ano` não inteiro, `title` ou `resumo` vazio, corpo vazio, nome de arquivo diferente do id (que, na pasta plana, já impede id repetido);
  - um pacote sem `timeline/` carrega com a linha do tempo vazia;
  - ler a linha do tempo e um evento não altera o `Progress()` de um store com conclusões;
  - os testes existentes passam.
- [x] 1.3 Criar dois ou três eventos de exemplo em `content/timeline/` sobre a história do próprio app (por exemplo, a primeira lição, o catálogo, a biblioteca), sem doutrina nem afirmações históricas, seguindo a skill `editorial`. Pelo menos um deve ser um intervalo. Verificar que o `Load` do pacote do repositório passa no teste que já usa `content/`.
- [x] 1.4 Documentar no `README.md` da raiz o formato de `content/timeline/`: frontmatter, ano negativo para a.C., proibição do ano 0, `anoFim` e `aproximado` opcionais, nome igual ao id, pasta plana, o rótulo derivado com exemplos e as regras de validação. Verificar que o exemplo do README carrega se copiado para uma fixture.

## 2. Contrato HTTP

- [x] 2.1 Atualizar `openapi/openapi.yaml` com as rotas `GET /api/v1/timeline` e `GET /api/v1/timeline/{id}` (404 `timeline_event_not_found`) e com os schemas `Timeline`, `TimelineEventSummary` (`id`, `title`, `summary`, `year`, `endYear` opcional, `approximate`, `dateLabel`) e `TimelineEvent` (o resumo mais `bodyMarkdown`). Regenerar `types.gen.go` e `web/src/api/schema.d.ts`. Verificar que os dois arquivos gerados incluem os schemas novos e que os existentes não mudaram.
- [x] 2.2 Implementar os handlers chi em `handler_timeline.go` e registrar as rotas em `NewRouter`. Verificar com `go test ./backend/internal/httpapi`:
  - a lista dá 200 com os eventos em ordem cronológica, com `dateLabel` e sem `bodyMarkdown`, e omite `endYear` quando o evento é pontual;
  - o evento dá 200 com o corpo, e um id desconhecido dá 404 `timeline_event_not_found`;
  - um pacote sem linha do tempo dá 200 com `events: []`.

## 3. SPA

- [x] 3.1 Criar `web/src/lib/century.ts` (`centuryOf`, `centuryLabel` com romanos e a marca de a.C.) e acrescentar `fetchTimeline` e `fetchTimelineEvent` em `lib/api.ts`, com o evento distinguindo o 404. Verificar com `pnpm --dir web test`:
  - os anos 100 e 101 caem nos séculos I e II;
  - os anos −1 e −100 caem no século I a.C.;
  - os rótulos saem como "Século IV", "Século IX", "Século XIV" e "Século XXI".
- [x] 3.2 Criar a `TimelinePage` (`/linha-do-tempo`):
  - agrupa os eventos consecutivos por século, com um `<h2>` por grupo;
  - os eventos ficam numa `<ol>`, cada um com `dateLabel`, título e resumo, linkando para o evento;
  - quando não há eventos, mostra "Nenhum acontecimento ainda".

  Acrescentar o link "Linha do tempo" no header, depois de "Glossário". Verificar com um teste de página em vitest, com dados mockados de −4, 313, 325 e 1054: os cabeçalhos devem sair em ordem (I a.C., IV, XI), com 313 e 325 sob o século IV. Verificar também com `pnpm --dir web build`.
- [x] 3.3 Criar a `TimelineEventPage` (`/linha-do-tempo/:eventId`), reaproveitando `LessonArticle` com o `dateLabel` como `subtitle`. A página tem o link "Voltar à linha do tempo", mostra "Acontecimento não encontrado" no 404 e não repete a tentativa no 404. Verificar com um teste de página em vitest (evento válido e id desconhecido) e com `pnpm --dir web build`. Confirmar também que `web/` não lê `content/`.

## 4. Integração

- [x] 4.1 Subir o app local e conferir este roteiro:
  1. O header de uma lição leva à Linha do tempo.
  2. `/linha-do-tempo` mostra os eventos de exemplo agrupados por século e em ordem.
  3. Abrir um evento mostra a data, o título e a explicação renderizada, e "Voltar à linha do tempo" retorna à lista.
  4. `/linha-do-tempo/inexistente` mostra "Acontecimento não encontrado".
  5. Biblioteca, glossário, progresso e `/revisar` continuam como antes.
  6. Um `content/` temporário sem `timeline/` sobe sem erro, e a página mostra "Nenhum acontecimento ainda".

## Workflow follow-up

- Revisar os artefatos e aplicar a change com `/openspec-apply-change`.
- Arquivar `esqueleto-web-local-primeira-licao`, `catalogo-de-trilhas` e `biblioteca-glossario`, que estão completas e ainda não foram arquivadas, antes de arquivar esta change. As deltas desta change são todas ADDED, então a ordem de arquivamento não causa conflito.
- Arquivar esta change depois que a implementação for aceita, e marcar a issue 06 como concluída em `.scratch/arquitetura-mvp-offline/issues/`.
