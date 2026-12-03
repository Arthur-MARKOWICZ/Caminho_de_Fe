# Proposal

## Why

Ao terminar uma lição, o leitor não tem como seguir para os termos do glossário, verbetes e eventos do mesmo assunto sem voltar ao menu ou buscar (US32 da SPEC do MVP; issue 32). O conteúdo já existe, falta ligá-lo.

## What Changes

- Lição, entrada da biblioteca e evento da linha do tempo ganham o campo opcional `relacionados` no frontmatter, uma lista de `tipo:id` (`glossary:eucaristia`, `timeline:concilio-de-trento`, `library:cruz`).
- A relação é direcionada: vale só no arquivo que a declara, sem espelhamento. Os alvos permitidos são glossário, biblioteca e linha do tempo; lição não é alvo.
- O Content Runtime falha no boot, no `Reload` e na validação do pacote quando um relacionado aponta para item inexistente, tem tipo ou formato inválido ou aparece repetido. O erro ganha um código estável para o CMS.
- As respostas de lição, entrada da biblioteca e evento passam a trazer `related`, a lista já resolvida (`kind`, `id`, `title`, `path`) na ordem do frontmatter.
- As páginas da lição, da entrada e do evento mostram o bloco "Para aprofundar" quando a lista não está vazia.
- Algumas lições do conteúdo semeado ganham `relacionados` como prova. Preencher as 33 lições fica fora desta change.

## Capabilities

### New Capabilities
- `related-content`: declaração, validação, resolução e exposição dos conteúdos relacionados de lição, biblioteca e linha do tempo.

### Modified Capabilities
- `local-web-app`: as páginas de lição, entrada da biblioteca e evento exibem o bloco "Para aprofundar".

## Impact

- Backend: `backend/internal/contentruntime` (parse dos três frontmatters, validação em `Build` depois dos loaders, `validate.go`), `backend/internal/httpapi`, `openapi/openapi.yaml` com tipos regenerados (Go e `web/src/api/schema.d.ts`).
- Web: `LessonPage`, `LibraryEntryPage`, `TimelineEventPage` e um componente compartilhado do bloco.
- Conteúdo: `relacionados` em poucas lições, entradas e eventos de `content/`.
- Fora de escopo: relação simétrica, bloco no glossário, lição como alvo, preenchimento editorial completo.
