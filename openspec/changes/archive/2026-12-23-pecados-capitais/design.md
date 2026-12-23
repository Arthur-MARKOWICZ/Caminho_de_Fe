# Design

## Context

See `proposal.md` and the delta specs. The saint kind (`openspec/changes/archive/2026-12-18-santos-mais-famosos`) is the template: a content directory, a loader in `backend/internal/contentruntime/saints.go`, a handler, two web pages, admin tables, Android domain/data/app files, and kinds enumerated by hand in `search.go`, `validate.go`, `contentstore` (`ItemType`, `IsPackagePath`), `seo.go`, `handler_admin_content.go` and `ContentKind` on Android.

`FrontEditor.tsx` already has the field kinds `lines` and `pairs`. The prayer `ato-de-contricao` exists. The Penance lesson is at `/trilhas/sacramentos/cursos/os-sete-sacramentos/modulos/cura/licoes/penitencia-e-reconciliacao`.

## Goals / Non-Goals

**Goals:** a capital sin behaves like the other kinds on web and Android; doctrine and suggestion are different fields; no migration, dependency or server state.

**Non-Goals:** virtue pages, self-tracking, favorites, reports, capital sins as a target of `relacionados`.

## Decisions

### 1. Kind `sin`, directory `content/sins/`, web route `/pecados-capitais`

Own kind (user's choice). Library articles would turn virtue, steps and questions into loose headings with no validation; a kind shared with issue 104 would make two parallel changes depend on each other. Code and API names are English and the page route Portuguese, as for saints.

### 2. File shape

```
---
id: inveja
title: Inveja
ordem: 3
resumo: ...
tentacao: ...            # temptation is not sin
virtude:
  nome: Caridade
  sobre: ...
cotidiano: [ ... ]       # suggestion
passos: [ ... ]          # suggestion
exame: [ ... ]           # suggestion
natureza: doutrinaria
referencias: [...]
relacionados: [prayer:ato-de-contricao]
...editorial keys...
---
<what the sin is, Markdown; ends with the link to the Penance lesson>
```

`ordem` exists because the traditional order (CIC §1866) is not alphabetical. `virtude`, `exame` and the other lists are fields, so the loader can demand them.

The Confession link is a Markdown link in the body and the prayer is a `relacionados` item: both already work on web and Android, and `lesson` is not a related kind. The repository check asserts both.

### 3. The "suggestion" label is client text

Clients render `cotidiano`, `passos` and `exame` under a fixed heading marked as practical suggestion. The data needs no extra flag: these three fields are suggestion by definition. `natureza` describes the teaching in the body.

### 4. Related items and search

`parseRelated`/`resolveRelated` handle what a sin points to; `pagePath` needs no new case for targets, only the search path. `search.go` adds `KindSin` with rank 6 and reads title, `resumo` and body.

### 5. Admin

`lines` for the three lists, two scalar fields `virtude.nome`/`virtude.sobre` (nested keys, as saints do for `oracao`), `number` for `ordem`.

### 6. Tone and sources

Content uses only the whitelist of `pesquisa-fontes`; Catechism and Bible by reference, never copied. CIC §1866 is checked at the source before writing, including the accepted names ("impureza" for luxúria, "acídia" for preguiça). Examination questions are in the first person and ask about acts and choices, not feelings. Sources and review notes go in `docs/pecados-capitais-fontes.md`.

## Risks / Trade-offs

- [Issues 104 and 105 edit the same enumerations, contract, navigation and the `search` spec] → merge `main` before apply and again before archive; whoever archives second rewrites the MODIFIED search requirements on top of the other.
- [Header grows to many entries] → check at 360 px and desktop; if it does not fit, group entries in a follow-up.
- [Text reads as judgement or feeds scrupulosity] → temptation field required, tone item in the editorial review.
- [Lesson path changes and the body link breaks] → the repository check compares the link with the catalog.

## Migration Plan

Additive: new directory and endpoints, no schema change. The production seed with `--add-missing` adds the new files. Rollback is reverting the commit; a package without `sins` is valid.
