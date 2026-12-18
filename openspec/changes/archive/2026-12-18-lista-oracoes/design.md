# Design

## Context

Motivation and scope are in `proposal.md`; the requirements are in the delta specs. This design covers how the prayer kind fits the code that already exists and which source of text was chosen.

Observed in the repository:
- Content kinds are separate loaders in `backend/internal/contentruntime` (`library.go`, `glossary`, `timeline.go`), validated by `parseDocument` in `validate.go`, and typed by path in `backend/internal/contentstore` (`ItemType` in `publish.go`, `IsPackagePath` in `store.go`). Directories are in English (`lessons`, `glossary`, `library`, `timeline`), front matter keys in Portuguese.
- `related.go` (`pagePath`, `parseRelated`, `resolveRelated`) and `search.go` (`Kind*`, `kindRank`, one `add(...)` loop per kind) enumerate the kinds by hand. `seo.go` repeats the web route table.
- The contract is `openapi/openapi.yaml`; `types.gen.go` and `web/src/api/schema.d.ts` are generated from it.
- The web renders package Markdown with `MarkdownBody` (`react-markdown` plus `rehype-sanitize`, no soft-break plugin), so a single newline collapses into a space.
- The admin keeps a per-type table in `web/src/admin/content/` (`documents.ts`, `FrontEditor.tsx`, `ContentListPage.tsx`, `NewContentPage.tsx`) and a type check in `handler_admin_content.go`.
- Favorites and problem reports store the content kind in tables guarded by `CHECK (kind IN (...))` (migrations 00003 and 00006).
- The repository package has `package_mvp_test.go` checks that every item is `published`, has an editorial responsible, and that `doutrinaria` items cite a primary source. Prayers fall under them through the `editorial-metadata` delta.

## Goals / Non-Goals

**Goals:**
- A prayer behaves like the other content kinds: same loader shape, same editorial rules, same publish flow, same search and related items.
- Text and origin are separate pieces of data, so issue 73 (Rosary) and issue 74 (favorites) can reuse a prayer without parsing prose.
- No database migration and no new dependency.

**Non-Goals:**
- Favorites and "Reportar um problema" on prayers: both need a migration of a `CHECK` constraint. Issue 74 owns favorites; the report button is a follow-up.
- The Rosary guide, the Angelus, reflections, categories, and Latin text without a verified source.
- Android code (see Decision 8).

## Decisions

### 1. A new kind `prayer`, not a library category

Prayers get their own directory `content/prayers/`, their own runtime type and route `/oracoes`.

Alternatives: (a) a `library` category `oracoes`: zero backend work, but a library entry has exactly one category, no Latin or origin field, and the issue asks for its own routes; favorites (issue 74) and the Rosary (issue 73) need a stable kind to point at. (b) Free-form `devotion` kind for prayers, saints and verses together: premature, issue 71 (saints) has a different shape.

### 2. File shape: body is the prayer text; `origem` and `latim` are optional front matter

```
---
id: ave-maria
title: Ave-Maria
resumo: ...
natureza: doutrinaria
referencias: [...]
latim: |
  Ave, Maria, gratia plena, ...
origem: |
  (optional Markdown)
relacionados: [...]
...editorial keys...
---
<prayer text, one verse per line>
```

Alternatives: sections inside the body (`## Origem`, `## Em latim`): fewer fields, but the text cannot be reused by issues 73 and 74 without parsing, and an empty section cannot be hidden reliably. A second file per language: overkill for seven prayers.

`resumo` stays required (as in the library): it feeds the list, the search snippet and the SEO description. It must not claim an origin the sources do not support.

### 3. No categories; alphabetical order

Seven prayers do not need categories, and the library's fixed category file would be dead weight. The list is ordered by title ignoring accents and case, reusing the existing folded comparison. If the list grows, an optional `ordem` or a category can be added later without breaking files.

### 4. Reuse the shape of `library.go`, enumerate the kind where kinds are enumerated

New `prayers.go` mirrors `library.go` without categories. The kind is added where kinds are listed by hand: `contentstore` (`TypePrayer`, path `prayers/*.md`), `parseDocument`, `packagePathRe` and the sentinel regexp in `validate.go`, `pagePath` and `resolveRelated` in `related.go`, and one `add(KindPrayer, ...)` plus `kindRank` in `search.go`. `kindRank` gives `prayer` the last rank (4) so the tie order of the existing kinds does not change.

### 5. Contract first, additive only

`openapi/openapi.yaml` gets `Prayer`, `PrayerSummary`, the list response and two paths, and `prayer` in `SearchResultKind`, `RelatedKind` and `ContentItemType`. Then regenerate Go and TypeScript types. The error code is `prayer_not_found`, as `library_entry_not_found` for the library. Adding an enum value is additive, but a strict client would reject it: see Risks.

### 6. Line breaks without a new dependency

The prayer text is one verse per line. Instead of adding a soft-break plugin to `MarkdownBody` (which would change every lesson), the prayer screen applies `white-space: pre-line` to its body. The admin preview of a prayer uses the same class so it matches the public page.

### 7. SEO and admin follow the existing tables

`seo.go` gets `/oracoes` (default metadata) and `/oracoes/<id>` (title, summary, `og:type=article`, 404 when unknown); `sitemapXML` lists both. The admin gets the type in `documents.ts`, a form in `FrontEditor.tsx` (title, summary, `origem` and `latim` as text areas, text as the body), a tab in the content list and in the creation page, and the type check in `handler_admin_content.go`.

### 8. Parity with Android

`docs/paridade-web-android.md` requires the same learner features on both clients, or an explicit record of which change covers the other. The Android app has no library, glossary or timeline screens yet; they come with change 3 of issue 76. Prayers go into that change, and the issue gets a comment saying so. This change touches only `openapi/` for Android and does not change `android/`.

### 9. Where the text comes from, and what stays out

Source of the Portuguese text: the traditional formulations in the *Manual de Orações e da Vida Cristã*, Arquidiocese de São Paulo, first published by ACN in 2019 (page numbers: Pai Nosso 12, Ave Maria 13, Glória 13, Símbolo dos Apóstolos 14, Ato de Contrição 18, Oração ao Anjo da Guarda 23, Salve Rainha 68). The credits page says "Copyright Arquidiocese de São Paulo" and the booklet is marked "venda proibida", distributed free.

Rights basis: written answer from Edições CNBB to the author, saying that traditional prayers in their public-domain formulations may be reproduced without its authorization, that this does not extend to texts taken from official liturgical books, that it does not license the Missal Romano, and that it does not license the CNBB Bible translation for third-party sites. This is a statement by the publisher, not a legal opinion, and it does not speak for the Arquidiocese de São Paulo, which holds the manual's copyright.

Kept out because they come from liturgical books or the CNBB Bible: the Nicene-Constantinopolitan Creed, "Glória a Deus nas alturas", the Magnificat, any Scripture text, and the Angelus. The Angelus was removed from scope after checking that its closing collect differs between the manual and the Compêndio at `vatican.va` (European Portuguese, © Libreria Editrice Vaticana) and could not be traced to a non-liturgical source.

Not used: `vatican.va` (texts in European Portuguese and the site's terms limit use to personal and non-profit), Vatican News, Opus Dei, the Bible Ave-Maria edition (reproduction reserved), the A12 portal (no readable copyright page).

Audit trail: `docs/oracoes-fontes.md` records the book, edition, page of each prayer, and the CNBB answer. The PDF is not committed. The public page does not show the book.

Latin, when present, comes from the Latin Catechism at `vatican.va` (Pater noster, Symbolum Apostolorum). The Latin of the other prayers has no verified source yet and is left out.

Editorial classification (to be settled with the `editorial` skill): each prayer needs a `natureza` and at least one reference; scripture and the Catechism are cited as references only (for example Mt 6,9-13 and CIC §2759 for the Pai-Nosso, Lc 1 and CIC §2676 for the Ave-Maria). `doutrinaria` requires a primary source, so a prayer without one is `historica` or `interpretativa`.

## Risks / Trade-offs

- [The Portuguese formulation may still be protected as a translation] → The text is limited to the traditional short formulas; the CNBB answer covers them; the page does not copy the manual's footnotes or introduction; `docs/oracoes-fontes.md` keeps the audit trail; the author may still ask the Arquidiocese/ACN for a courtesy confirmation. Not legal advice.
- [A formula in the manual may actually come from a liturgical book (for example the Credo wording)] → Each of the seven is checked against the exclusion list above before publishing; any doubt means the prayer waits, not the text altered.
- [Transcription from page images may contain errors] → The author reviews each prayer word by word against the PDF before the editorial responsible is set.
- [A strict generated client rejects the new enum value `prayer`] → The only client is the unreleased Android skeleton, which does not read those fields yet; the `android` CI job runs on `openapi/` changes and must stay green.
- [Prayers have no favorite and no report button, unlike other detail pages] → Recorded as non-goals; issue 74 adds favorites, the report button needs its own migration.
- [The pre-existing untracked folder `.scratch/oracoes-fontes/` holds a different approach (public-domain adaptations)] → Not used by this change; the author decides whether to keep or delete it.

## Migration Plan

No database migration. Deploy order: contract and backend first, then web and content together (the web tolerates an empty prayer list, the API serves the new routes before any prayer exists). Rollback: revert the commit; with the content files removed the package loads as before, because a missing `prayers` directory is valid.

## Open Questions

- Whether the Arquidiocese de São Paulo or ACN should be asked for a courtesy confirmation after publishing (does not block the change).
- Whether the list should later follow the traditional order of prayers instead of alphabetical order (decided when the Rosary guide of issue 73 is designed).
