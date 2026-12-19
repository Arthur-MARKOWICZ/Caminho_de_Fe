# Design

## Context

Motivation and scope are in `proposal.md`; requirements are in the delta specs. This design covers how the devotion kind fits the code the saints and prayers kinds already shaped.

Observed in the repository:
- The template is the saints change (`2026-12-18-santos-mais-famosos`): a content directory, a loader in `backend/internal/contentruntime/*.go`, a handler, two web pages, admin tables under `web/src/admin/content/`, Android domain/data/app files, and hand-enumerated kinds in `validate.go`, `contentstore` (`ItemType`, `IsPackagePath`), `seo.go` and `ContentKind` on Android. Directories are English, front matter keys Portuguese, routes Portuguese.
- Prayers (`content/prayers/*.md`) hold their text as Markdown body and expose `ListPrayers`/`GetPrayer`. Seven exist; there is no Sinal da Cruz.
- The admin front editor has scalar kinds, `lines` and `pairs`; nested structure editors exist for quizzes (`QuizEditor.tsx`, `StructureEditors.tsx`).
- `web/public/favicon.svg` is already the Android launcher drawing (commit `606f0de`); `index.html` declares only the SVG.
- Source rules: `pesquisa-fontes` whitelist (`vatican.va` level 1, Vatican News and others level 2). Bible text is never copied, only references. The report `.scratch/oracoes-fontes/RELATORIO.md` says the Portuguese final collect has no open source and "Ó meu Jesus" is protected.

## Goals / Non-Goals

**Goals:**
- The form of a devotion (which prayer, how many times, in what order) is versioned data reviewed with the editorial process, identical on web and Android.
- Prayer texts exist once, in the prayers kind.
- No migration, no new dependency, no server state.

**Non-Goals:**
- Saving the position, XP, reminders, streaks, favorites, reports on devotions.
- Search and related items for devotions.
- Other devotions (Rosary of Mercy, Via Sacra, Angelus): only the data shape allows them.
- Liturgical-season variation of the day's mysteries.

## Decisions

### 1. A new kind `devotion`, not a library article and not extra fields on prayers

Chosen by the user during exploration (option 1). A prayer is a text; a devotion is a sequence that points to texts and repeats a block per mystery. Putting that in the prayers kind would stretch a deliberately simple type. Alternatives rejected: fixed Rosary structure in each client (duplicated, drifts), prose in `library` (not usable as steps).

### 2. File shape

```
---
id: terco
title: Como rezar o Terço
resumo: ...
abertura:
  - oracao: sinal-da-cruz
  - oracao: credo
  - oracao: pai-nosso
  - oracao: ave-maria
    vezes: 3
  - oracao: gloria
dezena:
  - instrucao: Anuncie o mistério e faça um instante de silêncio.   # mystery shown here
  - oracao: pai-nosso
  - oracao: ave-maria
    vezes: 10
  - oracao: gloria
encerramento:
  - oracao: salve-rainha
  - oracao: sinal-da-cruz
grupos:
  - id: gozosos
    nome: Mistérios Gozosos
    dias:
      - 1
      - 6
    misterios:
      - titulo: A Anunciação
        referencia: Lc 1,26-38
natureza: doutrinaria
referencias: [...]
...editorial keys...
---
<explanation of the devotion, Markdown>
```

The `dezena` block is repeated once per mystery of the chosen group, so the Rosary is stored once, not 5 times. A step has `oracao` (+ `vezes`) or `instrucao`; both set or neither is an error. Weekday numbers follow JavaScript and Kotlin (`0` Sunday), so no client conversion is needed.

### 3. Prayers resolved by the server

`GET /devotions/{id}` returns each prayer step with `{id, title, bodyMarkdown}` taken from the prayers kind, so a client needs one request and no name lookup. The runtime resolves at load time (like related items) and fails the load on an unknown prayer, so a reload keeps the previous content. A prayer step does not expose the prayer's origin or Latin text; the learner can open `/oracoes/<id>` from a link on the step.

### 4. The weekday rule lives in data, the choice of day in the client

The service is stateless and has no time zone for the learner. Each group lists its weekdays; the client picks the group of the day from the local date and lets the learner change it. Checking that all seven weekdays map to exactly one group is a repository package check, not a loader rule (a devotion with partial groups is valid).

### 5. Guided screen is a pure function of (devotion, group, index)

The client flattens `abertura`, then for each mystery of the group the `dezena` steps (expanding `vezes` into one position per repetition, so "Ave-Maria 4 de 10" is a position), then `encerramento`, into one list; the screen shows `list[index]`. Back/forward change the index; changing the group rebuilds the list and resets to 0. Web and Android implement the same flatten with the same tests on the same example, so behavior can be compared. No persistence: it avoids a storage decision (a localStorage/DataStore key with privacy implications) for a use that is minutes long. Accessibility: a live region announces position and step; controls are real buttons with a visible focus.

### 6. A new prayer instead of free text in the devotion

`sinal-da-cruz` becomes a prayer, so it also appears in `/oracoes`, and the devotion stays "references only". Its text is only the short Trinitarian formula (CIC §2157). The closing collect of the Rosary is left out by decision of the author: no open Portuguese wording exists and the project does not translate it, so the closing is the Salve Rainha and the Sinal da Cruz. If the Sinal da Cruz text could not be cleared, the step would fall back to an `instrucao`.

### 7. Admin

Reuse the existing nested editors if they fit; the `terco` file is edited rarely, so the admin may show the three step lists and the groups through a structured list editor reusing `StructureEditors`. If that proves large, fall back to editing the structure as YAML in a validated text area (the server already validates on publish). Decided at task 5.1 after reading `StructureEditors.tsx`; either satisfies the spec because both let an admin add a step and be told about an unknown prayer.

### 8. Tab icon

Keep the Android drawing as the only source. Generate `favicon-32.png` and `apple-touch-icon.png` (180) from `favicon.svg` once (rasterize with a local tool, commit the PNGs), declare them in `index.html`. No runtime build step. Browsers that support SVG keep using it.

### 9. Not searched, not related

Adding `devotion` to search and related kinds touches many switch statements for little gain with one devotion. It is a follow-up when a second devotion exists.

## Risks / Trade-offs

- [Prayer wording for Sinal da Cruz cannot be cleared] → step falls back to an instruction, prayer dropped, noted in the sources doc; the structure and the guide still work.
- [Titles and Bible references of 20 mysteries may be wrong] → `editorial` review and a check of each locator against the Bible; no meditation text is written, so nothing can drift into doctrine claims; `natureza` stays `doutrinaria` only with a primary reference.
- [Web and Android flatten differently] → shared example in both test suites and a row in `docs/paridade-web-android.md`.
- [Big change across all layers] → tasks ordered so that each layer ends green; content last.
- [Weekday of the day is wrong near midnight or across time zones] → uses the device date; accepted.

## Migration Plan

Additive: new directory, new endpoints, no schema change. Deploy runs the content seed with `--add-missing` already in the production deploy, so the new files appear without removing edits. Rollback is deleting the new files; clients tolerate absence (empty list, 404).

## Open Questions

- The choice of Bible references per mystery is content work in task group 7, reviewed per group.
