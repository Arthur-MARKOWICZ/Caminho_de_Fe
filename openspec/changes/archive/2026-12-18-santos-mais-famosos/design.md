# Design

## Context

Motivation and scope are in `proposal.md`; the requirements are in the delta specs. This design covers how the saint kind fits the code that already exists, how it differs from the prayer kind it is copied from, and where the content comes from.

Observed in the repository:
- The prayer kind (change `lista-oracoes`) is the template: `content/prayers/*.md`, `backend/internal/contentruntime/prayers.go`, `handler_prayers.go`, `PrayersPage.tsx`, `PrayerPage.tsx`, the admin tables in `web/src/admin/content/`, and on Android `Prayers.kt`, `ContentMappers.kt`, `AppRepository.kt`, `Navigation.kt` and `CaminhosApp.kt`. Kinds are enumerated by hand in `related.go`, `search.go` (`kindRank`), `validate.go`, `contentstore` (`ItemType`, `IsPackagePath`), `seo.go`, and `ContentKind` on Android.
- Directories are in English (`prayers`, `library`), front matter keys in Portuguese (`resumo`, `natureza`, `relacionados`), page routes in Portuguese (`/oracoes`).
- The library list is filtered on the client by title and summary; there is no server-side name search.
- The admin form (`FrontEditor.tsx`) knows scalar fields (`text`, `multiline`, `number`, `boolean`); the references list has its own editor. There is no field for a list of pairs.
- The web renders package Markdown with `MarkdownBody` (`react-markdown` plus `rehype-sanitize`), and the Android app with `MarkdownBody` in `app/ui`.
- Android already has prayer screens and the label "Oração"; the parity rule in `docs/paridade-web-android.md` keeps both clients in step.
- The approved sources are the whitelist in `.claude/skills/pesquisa-fontes/fontes-aprovadas.md`: `vatican.va` (level 1), `vaticannews.va`, `osservatoreromano.va`, `conferenciaepiscopal.pt` (level 2, facts only, paraphrase with link) and the Perspectiva Teológica journal (level 3). Wikipedia, blogs and prayer sites are blocked.

## Goals / Non-Goals

**Goals:**
- A saint behaves like the other content kinds: same loader shape, editorial rules, publish flow, search and related items, on web and Android.
- History and tradition are different data, so a page and a review can tell them apart.
- Works and the associated prayer are cited and described, never reproduced, so no text of a work or prayer enters the package.
- No database migration and no new dependency.

**Non-Goals:**
- A liturgical calendar, "saint of the day", feast dates, canonization data and images.
- Favorites and "Reportar um problema" on saints: both need a migration of a `CHECK` constraint.
- Server-side name search and ordering by century.
- Saints beyond the first twelve; later batches are content only.

## Decisions

### 1. A new kind `saint`, not a library category

Saints get their own directory `content/saints/`, their own runtime type and route `/santos`. A library entry has one category and a Markdown body; patronage, works and tradition would become loose text, and the routes `/santos/:id` and the related kind need a stable kind. Alternative: a library category `santos`, zero backend work, rejected for that reason (decided during the exploration).

### 2. File shape

```
---
id: santo-agostinho
title: Santo Agostinho
resumo: ...                      # short, history only
conhecidoPor: ...                # one or two sentences
epoca: séc. IV–V (354–430)       # optional, free text
patronato: [Teólogos, ...]       # optional
tradicao: |                      # optional Markdown, legends and pious traditions
  ...
obras:                           # optional
  - titulo: Confissões
    sobre: ...                   # own words, what the work is about
oracao:                          # optional
  nome: ...
  sobre: ...
natureza: historica
referencias: [...]
relacionados: [prayer:ave-maria, timeline:...]
...editorial keys...
---
<life of the saint, Markdown>
```

`id` is the file name and also the page address, as for prayers; the issue calls it `slug`, and the file name already plays that role, so there is one name for one thing. `resumo` and `conhecidoPor` are required (list, search snippet, SEO description, and the "known for" line of the page); `body` is the life. `epoca` is free text and optional: Nossa Senhora and São José have no exact dates, and no field is a date, so the calendar can return later as an optional field without touching these.

### 3. History and tradition apart; works and prayer only cited

`tradicao` is a separate optional Markdown field, shown in its own block. The runtime cannot tell a legend from a fact, so the guarantee is editorial: the `editorial` skill review checks that `resumo` and the body hold only what an approved source supports as history, and that anything told "segundo a tradição" is in `tradicao`. `obras` and `oracao` carry only a title or name and a `sobre` in the project's own words; the loader requires both parts and rejects an empty `sobre`, so the field cannot be filled with the work itself by omission. The text of a work or prayer is never in the package: the associated prayer links to `/oracoes/<id>` through `relacionados` when it exists there, and is otherwise only named and described.

### 4. List filtered on the client

`GET /api/v1/saints` returns all saints (twelve now, a few dozen later) and the page and the Android screen filter by name ignoring accents, reusing the existing folding helper of the library filter. A `q` parameter would add a query contract nobody needs yet; the global search already finds saints by name on the server.

### 5. Reuse the shape of `prayers.go`, enumerate the kind where kinds are enumerated

New `saints.go` mirrors `prayers.go` with the extra fields. The kind is added where kinds are listed by hand: `contentstore` (`TypeSaint`, path `saints/*.md`), `parseDocument`, `packagePathRe` and the sentinel regexp in `validate.go`, `pagePath` and `resolveRelated` in `related.go`, and one `add(KindSaint, ...)` plus `kindRank` in `search.go`. `saint` gets the last rank (5) so the tie order of the existing kinds does not change. Search reads title, `resumo` and body; the other fields are not searched, to keep the snippet meaningful.

### 6. Contract first, additive only

`openapi/openapi.yaml` gets `Saint`, `SaintSummary`, `SaintWork`, `SaintPrayer`, the list response and two paths, and `saint` in `SearchResultKind`, `RelatedKind` and `ContentItemType`. Error code `saint_not_found`. Then regenerate the Go types, `web/src/api/schema.d.ts` and the Android client (generated at build). An absent optional field is omitted from the response; `patronage` and `works` are always arrays.

### 7. Admin edits works and prayer with a new field kind

The form needs a list of title and "about" pairs. A new `pairs` field kind in `FrontEditor.tsx` renders rows with two inputs and add and remove buttons, used for `obras`; `oracao` is two ordinary optional fields (`oracaoNome`, `oracaoSobre`) mapped to the nested key by `documents.ts`. `patronato` is a multiline field with one item per line. Alternative: leave `obras` out of the form and edit it as raw front matter; rejected because every other kind is fully editable in the form and the editor must show what is missing before publishing.

### 8. Android mirrors the web

`ContentKind.Saint("Santo")`, models `SaintItem` and `Saint` in `domain`, mappers and two repository calls in `data`, `Saints.kt` with the list and the screen, a Santos row in `Library.kt` next to Orações, the routes in `CaminhosApp.kt`, the internal link patterns in `Navigation.kt`, strings in `strings.xml`. The tradition block and the optional parts follow the web. No Android exception is recorded in this change.

### 9. Where the content comes from

Each saint is researched with the `pesquisa-fontes` skill (approved sources only, an independent check of each claim) and reviewed with the `editorial` skill, which also sets `natureza` and the references. The audit trail is `docs/santos-fontes.md`: for each saint, the sources used, which claims each supports, what was left out and why. Dates and facts confirmed at `vatican.va` when possible; `vaticannews.va` supports context and is paraphrased with a link. Scripture and the Catechism are cited as references only (for example Lc 1-2 for Nossa Senhora, Mt 1-2 for São José, CIC §§ on Mary). The writings of São João Paulo II and other saints are described and never quoted. A saint whose claims the approved sources cannot sustain waits, or the author supplies a source, as the skill rules say; no claim from general knowledge enters.

Groups of four: (A) Nossa Senhora, São José, São Francisco de Assis, Santo Antônio; (B) Santa Teresinha, Santo Agostinho, São Tomás de Aquino, Santa Teresa d'Ávila; (C) São João Paulo II, Santa Rita, São Bento, Santa Clara. A is first because it holds the hard modeling cases (no exact dates, much tradition, a disputed authorship of a prayer).

### 10. Sequence with `lista-oracoes`

Both changes touch the same files and the same requirements. The deltas here are written on top of the wording `lista-oracoes` introduces (prayers in search, related, SEO, editorial and web requirements). Implementation starts after `lista-oracoes` is merged, and this change is archived after it, so that syncing its specs does not drop the prayer text. If the order is reversed, the saint deltas would have to be rewritten.

## Risks / Trade-offs

- [The approved sources may not sustain all twelve lives] → The skill refuses claims without an approved source; a saint without enough support is postponed, and the package check requires only the saints that are published. The author may add sources to the whitelist.
- [Legend leaks into the summary or the life] → Review with the `editorial` skill per saint; the `tradicao` field makes the right place explicit and the web page shows it as "Segundo a tradição".
- [A work's `sobre` or a description drifts into quoting the work] → Own-words rule in the task, checked in the editorial review; texts of works are not in the repository to copy from.
- [Nossa Senhora and São José do not fit "saint with dates"] → `epoca` is optional free text; `natureza` and references come from Scripture and the Catechism; nothing in the model requires a canonization or death date.
- [The header gets crowded with a new link] → The header already has several entries; checked in the visual task, with a fallback of moving "Orações" and "Santos" under a shared entry if it does not fit on mobile.
- [A generated Android client may reject the new enum value] → The Android app is updated in the same change; the `android` CI job runs on `openapi/` changes and must stay green.
- [Saints have no favorite and no report button, unlike other detail pages] → Recorded as non-goals, as for prayers.
- [Rebase conflicts with `lista-oracoes`] → See Decision 10: start after it merges.

## Migration Plan

No database migration. Deploy order: contract and backend first, then web, Android and content together (the pages tolerate an empty list, and the API serves the new routes before any saint exists). Rollback: revert the commit; with the content files removed the package loads as before, because a missing `saints` directory is valid.

## Open Questions

- Whether `tradicao` should also be searchable (kept out for now so snippets show history).
- Whether the list should later be ordered or grouped (by century, by patronage) once there are more than a few dozen saints.
