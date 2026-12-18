# Proposal

## Why

Issue 71 asks for a section on the best-known saints: who they were, when they lived, what they are known for, their patronage, what they wrote and which prayer is tied to them. The learner meets these names in lessons and in the timeline and has nowhere to read about them. After the CNBB answer the liturgical calendar (issue 72) and the daily readings (issue 69) left the plan, so there is no "saint of the day": this is a catalog of well-known saints, not a calendar.

The product stays a study path, not a devotional app: each saint is shown as an object of study, with history kept apart from tradition and legend.

## What Changes

- New content kind `saint`: versioned Markdown files in `content/saints/`, one per saint, with the life as the body, plus `resumo`, optional `epoca`, `conhecidoPor`, `patronato`, optional `tradicao`, `obras`, an optional `oracao` and the same editorial metadata as every other content item (`natureza`, `referencias`, revision fields).
- Works and the associated prayer are only cited: each work has a title and a short "about" text in the project's own words, and the prayer has a name and what it is. No text of a work or of a prayer is copied. When the prayer exists in `/oracoes`, the saint points to it through `relacionados`.
- History and tradition are kept apart: `tradicao` holds legends and pious traditions, shown in its own block; the life and the summary hold only what the approved sources support as history.
- Runtime and HTTP API: `GET /api/v1/saints` (summaries, alphabetical) and `GET /api/v1/saints/{id}` (full saint). Contract first in `openapi/openapi.yaml`; additive only. The list is filtered by name on the client, like the library.
- Web: pages `/santos` (list with a name filter) and `/santos/:id`, a header entry "Santos", the editorial block and the "Para aprofundar" block on the saint page. Fields and blocks appear only when present.
- Android: the same two screens, reachable from Biblioteca next to Orações, the kind label "Santo" in the search and in "Para aprofundar", internal links to `/santos/...`. Parity rule in `docs/paridade-web-android.md`.
- Search finds saints (new result kind `saint`, listed after the existing kinds when ranking ties). Related items can point to a saint and a saint can declare related items.
- SEO: per-route metadata for `/santos` and `/santos/:id`, 404 for an unknown saint, saints in `sitemap.xml`.
- Admin (web only): saints appear in the content list, can be created and edited with a form, and follow the same draft, review and publish flow.
- Initial batch of 12 saints, all `published` and with a named editorial responsible: Nossa Senhora, São José, São Francisco de Assis, Santo Antônio, Santa Teresinha, Santo Agostinho, São Tomás de Aquino, Santa Teresa d'Ávila, São João Paulo II, Santa Rita, São Bento and Santa Clara. Researched with the `pesquisa-fontes` skill, written in three groups of four, reviewed with the `editorial` skill.
- `PRODUCT.md` and the route table of `docs/paridade-web-android.md` are updated.

Decisions taken in the exploration for this change (details in `design.md`):
- Own content kind, not a library category: works, patronage and tradition are structured data.
- `epoca` is free text and optional, so Nossa Senhora and São José, with no exact dates, need no invented date. No date field is required, so the calendar can return later as an optional field.
- Android is in scope, with no exception recorded.

Out of scope: any liturgical calendar or "saint of the day", the text of works or prayers, favorites of saints, "Reportar um problema" on saint pages (both need a migration of a `CHECK` constraint), server-side search by name (the global search and a client filter cover it), images, canonization data and saints beyond the first twelve.

Depends on: the `lista-oracoes` change. Both touch the same files and the same requirements; `lista-oracoes` must be archived before this one, so the specs below build on its wording.

## Capabilities

### New Capabilities
- `saints`: the saint content kind: file format and identity, optional epoch, patronage, tradition kept apart from history, works and associated prayer only cited, loading rules, runtime and HTTP exposure, ordering, and the twelve saints shipped in the repository package.

### Modified Capabilities
- `editorial-metadata`: saints declare nature, references and revision fields like every content item; the repository checks (published, editorial responsible) cover saints; the retrieved saint exposes its editorial object.
- `related-content`: `saint` becomes a valid kind of related item, a saint may declare related items, and the page path of a saint is `/santos/<id>`.
- `search`: saints are searched by title, summary and body, with result kind `saint` ranked last on ties.
- `seo`: saint routes carry their own metadata, unknown saints answer 404, and saints are listed in the sitemap.
- `local-web-app`: a saints page and a saint screen, a header link, and saints in the editorial block and in "Para aprofundar".
- `admin-cms-ui`: the admin edits saints with a form, like the other content types.
- `android-reference-content`: saints screens reachable from Biblioteca, the "Santo" label in search, and saints in "Para aprofundar".

## Impact

- Backend: `backend/internal/contentruntime` (new `saints.go`; `related.go`, `search.go`, `validate.go`, `runtime.go`), `backend/internal/contentstore` (`publish.go`, `store.go`: type `saint`, path `saints/*.md`), `backend/internal/httpapi` (new `handler_saints.go`, `handler.go`, `seo.go`, `handler_admin_content.go`), with tests.
- Contract: `openapi/openapi.yaml` (new schemas and paths, `saint` added to `SearchResultKind`, `RelatedKind` and `ContentItemType`), regenerated `backend/internal/httpapi/types.gen.go`, `web/src/api/schema.d.ts` and the Android generated client.
- Web: `web/src/App.tsx`, `web/src/lib/navigation.ts`, `web/src/lib/api.ts`, new `SaintsPage.tsx` and `SaintPage.tsx`, `SearchPage.tsx`, `RelatedBlock.tsx`, admin files under `web/src/admin/content/`, with tests.
- Android: `domain` (`Content.kt`, `Navigation.kt`), `data` (`ContentMappers.kt`, `AppRepository.kt`), `app` (new `Saints.kt`, `CaminhosApp.kt`, `Library.kt`, `strings.xml`), with tests.
- Content: new `content/saints/*.md` (twelve files) and `docs/santos-fontes.md`.
- Docs: `PRODUCT.md`, `docs/paridade-web-android.md`.
- No database migration: saints are content documents like the others. No new personal data, so the privacy policy does not change.
