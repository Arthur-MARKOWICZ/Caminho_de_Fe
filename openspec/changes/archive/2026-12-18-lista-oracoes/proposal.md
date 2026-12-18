# Proposal

## Why

Issue 68 asks for a section with the traditional prayers of the Church. The learner meets these prayers in lessons (Credo, Pai-Nosso, Ave-Maria) and has nowhere to read their text or see where they come from. They are also the base for issue 73 (how to pray the Rosary) and issue 74 (favorites of prayers), both blocked by this one.

The product stays a study path, not a devotional app: each prayer is shown as an object of study, with its text and, only when an approved source supports it, its origin. This change adds the prayer as a content kind.

## What Changes

- New content kind `prayer`: versioned Markdown files in `content/prayers/`, one per prayer, with the prayer text as the body, optional `origem` and optional `latim` fields, and the same editorial metadata as every other content item (`natureza`, `referencias`, revision fields).
- Runtime and HTTP API: `GET /api/v1/prayers` (summaries, alphabetical) and `GET /api/v1/prayers/{id}` (full prayer). Contract first in `openapi/openapi.yaml`; additive only.
- Web: pages `/oracoes` and `/oracoes/:id`, a header entry "Orações", the editorial block and the "Para aprofundar" block on the prayer page, the Latin text and the origin shown only when present.
- Search finds prayers (new result kind `prayer`, listed after the existing kinds when ranking ties). Related items can point to a prayer and a prayer can declare related items.
- SEO: per-route metadata for `/oracoes` and `/oracoes/:id`, 404 for an unknown prayer, prayers in `sitemap.xml`.
- Admin: prayers appear in the content list, can be created and edited with a form, and follow the same draft, review and publish flow as other content.
- Seven prayers shipped in the repository package, all `published` and with a named editorial responsible: Pai-Nosso, Ave-Maria, Glória (Glória ao Pai), Símbolo dos Apóstolos (Credo), Salve Rainha, Ato de Contrição and Oração ao Anjo da Guarda.
- `PRODUCT.md` is updated: traditional prayers enter the product as study material.

Text source and rights decisions recorded here (details in `design.md`):
- The Portuguese text comes from the traditional formulations in the *Manual de Orações e da Vida Cristã* (Arquidiocese de São Paulo / ACN, 2019). The Edições CNBB answered in writing that traditional prayers in their public-domain formulations can be reproduced without its authorization, and that this does not extend to texts taken from official liturgical books or to the CNBB Bible translation.
- Left out on purpose: the Nicene-Constantinopolitan Creed, "Glória a Deus nas alturas", the Angelus (including its closing collect), the Magnificat and any Bible text. Scripture appears only as references (`referencias`), never as copied text.
- The source book is recorded in the repository for audit, not on the public page; the PDF itself is not committed.

Parity decision (rule in `docs/paridade-web-android.md`): this change delivers the API and the web. The Android app does not have library, glossary or timeline screens yet (change 3 of issue 76), so prayers join that change; this change only adds to the contract and does not touch `android/`. The coverage is recorded in the Android issue.

Out of scope: favorites of prayers (issue 74), "Reportar um problema" on prayer pages (needs a migration of the reports table, follow-up), the Rosary guide (issue 73), the Angelus, the Latin text of the prayers without a verified source, reflections or meditations.

## Capabilities

### New Capabilities
- `prayers`: the prayer content kind: file format and identity, optional origin and Latin text, loading rules, runtime and HTTP exposure, ordering, and the seven prayers shipped in the repository package.

### Modified Capabilities
- `editorial-metadata`: prayers declare nature, references and revision fields like every content item; the repository checks (published, editorial responsible) cover prayers; the retrieved prayer exposes its editorial object.
- `related-content`: `prayer` becomes a valid kind of related item, a prayer may declare related items, and the page path of a prayer is `/oracoes/<id>`.
- `search`: prayers are searched by title, summary and body, with result kind `prayer` ranked last on ties.
- `seo`: prayer routes carry their own metadata, unknown prayers answer 404, and prayers are listed in the sitemap.
- `local-web-app`: a prayers page and a prayer screen, a header link, and prayers in the editorial block and in "Para aprofundar".
- `admin-cms-ui`: the admin edits prayers with a form, like the other content types.

## Impact

- Backend: `backend/internal/contentruntime` (new `prayers.go`; `related.go`, `search.go`, `validate.go`, `runtime.go`), `backend/internal/contentstore` (`publish.go`, `store.go`: type `prayer`, path `prayers/*.md`), `backend/internal/httpapi` (new `handler_prayers.go`, `handler.go`, `seo.go`, `handler_admin_content.go`), with tests.
- Contract: `openapi/openapi.yaml` (new schemas and paths, `prayer` added to `SearchResultKind`, `RelatedKind` and `ContentItemType`), regenerated `backend/internal/httpapi/types.gen.go` and `web/src/api/schema.d.ts`. The Android client is generated from the same file; it tolerates the new values and no Android code changes.
- Web: `web/src/App.tsx`, `web/src/lib/navigation.ts`, `web/src/lib/api.ts`, new `PrayersPage.tsx` and `PrayerPage.tsx`, `SearchPage.tsx`, `RelatedBlock.tsx`, admin files under `web/src/admin/content/`, with tests.
- Content: new `content/prayers/*.md` (seven files).
- Docs: `PRODUCT.md`.
- No database migration: prayers are content documents like the others. No new personal data, so the privacy policy does not change.
