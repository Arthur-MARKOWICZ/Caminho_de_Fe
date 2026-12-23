# Design

## Context

Motivation in `proposal.md`, behavior in `specs/`. The saints and devotion changes (`openspec/changes/archive/2026-12-18-santos-mais-famosos`, `2026-12-19-como-rezar-o-terco`) are the template: a content directory, a loader in `contentruntime`, a handler, two web pages, admin tables, Android domain/data/app files, and kinds hand-listed in `validate.go`, `contentstore`, `seo.go` and Android `ContentKind`.

## Goals / Non-Goals

**Goals:** reuse the existing kinds' shape; no migration, dependency or server state.

**Non-Goals:** tracking the purpose, search, favorites, reports, XP, `virtue` as a related target.

## Decisions

1. **New kind `virtue`, not library articles.** A library entry has no place for practices, opposites, purpose and questions, and putting them in prose loses the doctrine/suggestion split the issue requires. A generic "moral topic" kind for #105/#106 is not built now: their fields are not decided.
2. **File shape** (`content/virtues/<id>.md`; English directory like `saints` and `prayers`, keys and web route Portuguese):

```
---
id: prudencia
title: Prudência
resumo: ...
grupo: cardeal
ordem: 1
praticas:
  - area: Família
    exemplo: ...
opostos:
  falta: ...
  excesso: ...
proposito: ...
exame:
  - ...
relacionados: [saint:..., prayer:...]
natureza: doutrinaria
referencias: [...]   # biblia + magisterio (CIC §)
...editorial keys...
---
<teaching in own words; ends with "Oração e sacramentos", linking the sacrament lesson>
```

3. **Catechism and Bible citations reuse `referencias`**, no new fields.
4. **Sacraments are linked in the body.** They exist only as lessons, and related-content forbids lessons as targets. A Markdown link needs no rule change; the repository check verifies the path exists.
5. **Order is data** (`ordem`), because alphabetical order would mix cardinal and theological virtues.
6. **Admin needs no new editor:** `praticas` uses the `pairs` field kind, `exame` uses `lines`, the rest are scalars.

## Risks / Trade-offs

- [Practical advice read as doctrine] → separate fields and the "Sugestões práticas" heading; editorial review.
- [Catechism or Bible text copied] → own words, references only, sources noted in `docs/virtudes-fontes.md`.
- [A tenth header entry may not fit on mid-size screens] → check at 360, 768, 1024 and 1280 px in the web task.
- [Lesson paths change and body links break] → the repository check fails.

## Migration Plan

Additive. The deploy already seeds with `--add-missing`. Rollback is removing the files; clients show an empty list or not-found.
